// Package receiptimage normalizes new receipt images before object storage.
package receiptimage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net/http"
	"path"
	"strings"
	"unicode/utf8"

	"golang.org/x/image/draw"
)

const (
	// Version identifies this normalization policy in stored object metadata.
	Version = "receipt-v1"
	// MaxEdge is the longest edge of a normalized image.
	MaxEdge = 1920
	// DefaultMaxBytes limits both input and encoded output when no limit is supplied.
	DefaultMaxBytes int64 = 10 << 20
	maxInputEdge          = 16384
	maxPixels       int64 = 24_000_000
	// Leave at least 64MiB for the runtime and other API work in a 192MiB service.
	maxWorkingBytes int64 = 128 << 20
	codecAllowance  int64 = 16 << 20
)

var (
	// ErrInvalidImage identifies malformed image data or orientation metadata.
	ErrInvalidImage = errors.New("invalid receipt image")
	// ErrUnsupportedType identifies a signature other than PDF, JPEG, or PNG.
	ErrUnsupportedType = errors.New("unsupported receipt file type")
	// ErrTooLarge identifies a byte, dimension, pixel, or memory limit.
	ErrTooLarge = errors.New("receipt image exceeds processing limits")
	// ErrBusy identifies an occupied process-wide decoding slot.
	ErrBusy    = errors.New("receipt image processor is busy")
	decodeSlot = make(chan struct{}, 1)
)

// Result describes the exact bytes that the caller can store.
type Result struct {
	Filename  string
	MediaType string
	SHA256    string
	Contents  []byte
}

// Normalize decodes and re-encodes JPEG and PNG images. PDF bytes remain unchanged.
// The caller must check any submitted checksum against contents before this call.
func Normalize(ctx context.Context, filename string, contents []byte, maxBytes int64) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBytes
	}
	if int64(len(contents)) > maxBytes {
		return Result{}, ErrTooLarge
	}
	mediaType := http.DetectContentType(contents[:min(512, len(contents))])
	if mediaType == "application/pdf" {
		return result(filename, mediaType, contents), nil
	}
	if mediaType != "image/jpeg" && mediaType != "image/png" {
		return Result{}, ErrUnsupportedType
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(contents))
	if err != nil || (format != "jpeg" && format != "png") {
		return Result{}, fmt.Errorf("%w: image header", ErrInvalidImage)
	}
	if !validDimensions(config.Width, config.Height) {
		return Result{}, ErrTooLarge
	}
	orientation, progressive, err := inspectMetadata(contents, format)
	if err != nil {
		return Result{}, err
	}
	width, height := config.Width, config.Height
	if orientation >= 5 {
		width, height = height, width
	}
	outWidth, outHeight := outputDimensions(width, height)
	interlaced := format == "png" && len(contents) > 28 && contents[28] == 1
	if !withinMemory(config.Width, config.Height, outWidth, outHeight, int64(len(contents)), maxBytes, progressive, interlaced) {
		return Result{}, ErrTooLarge
	}
	select {
	case decodeSlot <- struct{}{}:
		defer func() { <-decodeSlot }()
	default:
		return Result{}, ErrBusy
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	source, decodedFormat, err := image.Decode(bytes.NewReader(contents))
	if err != nil || decodedFormat != format || source.Bounds().Dx() != config.Width || source.Bounds().Dy() != config.Height {
		return Result{}, fmt.Errorf("%w: image data", ErrInvalidImage)
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	view := orientedImage{source: source, orientation: orientation}
	destination := image.NewNRGBA(image.Rect(0, 0, outWidth, outHeight))
	draw.ApproxBiLinear.Scale(destination, destination.Bounds(), view, view.Bounds(), draw.Src, nil)
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	writer := limitedWriter{ctx: ctx, limit: maxBytes}
	extension := ".jpg"
	mediaType = "image/jpeg"
	if destination.Opaque() {
		err = jpeg.Encode(&writer, destination, &jpeg.Options{Quality: 80})
	} else {
		extension = ".png"
		mediaType = "image/png"
		err = png.Encode(&writer, destination)
	}
	if err != nil {
		return Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return result(outputFilename(filename, extension), mediaType, writer.buffer.Bytes()), nil
}

func result(filename, mediaType string, contents []byte) Result {
	sum := sha256.Sum256(contents)
	return Result{Filename: filename, MediaType: mediaType, SHA256: hex.EncodeToString(sum[:]), Contents: contents}
}

func validDimensions(width, height int) bool {
	return width > 0 && height > 0 && width <= maxInputEdge && height <= maxInputEdge && int64(width)*int64(height) <= maxPixels
}

func outputDimensions(width, height int) (int, int) {
	if width <= MaxEdge && height <= MaxEdge {
		return width, height
	}
	if width >= height {
		return MaxEdge, max(1, (height*MaxEdge+width/2)/width)
	}
	return max(1, (width*MaxEdge+height/2)/height), MaxEdge
}

func withinMemory(width, height, outWidth, outHeight int, inputBytes, maxBytes int64, progressive, interlaced bool) bool {
	if maxBytes > maxWorkingBytes/2 {
		return false
	}
	paddedPixels := int64((width+15)/16*16) * int64((height+15)/16*16)
	bytesPerPixel := int64(8)
	if progressive {
		bytesPerPixel += 16
	}
	if interlaced {
		// Adam7 decoding allocates intermediate pass buffers as well as the image.
		bytesPerPixel += 8
	}
	estimate := paddedPixels*bytesPerPixel + int64(outWidth)*int64(outHeight)*4 + inputBytes + maxBytes*2 + codecAllowance
	return estimate <= maxWorkingBytes
}

func outputFilename(filename, extension string) string {
	// Remove both path separator forms before changing the output extension.
	filename = path.Base(strings.ReplaceAll(strings.ToValidUTF8(filename, ""), "\\", "/"))
	base := strings.TrimSuffix(filename, path.Ext(filename))
	if base == "" || base == "." || base == ".." {
		base = "receipt"
	}
	// Reserve extension bytes so callers can store the result in varchar(255).
	// A byte bound also satisfies the database's character bound for UTF-8.
	limit := 255 - len(extension)
	if len(base) > limit {
		for limit > 0 && !utf8.RuneStart(base[limit]) {
			limit--
		}
		base = base[:limit]
	}
	return base + extension
}

type limitedWriter struct {
	ctx    context.Context
	buffer bytes.Buffer
	limit  int64
}

func (w *limitedWriter) Write(data []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	if int64(len(data)) > w.limit-int64(w.buffer.Len()) {
		return 0, ErrTooLarge
	}
	return w.buffer.Write(data)
}

// orientedImage maps destination coordinates without copying source pixels.
type orientedImage struct {
	source      image.Image
	orientation int
}

func (m orientedImage) ColorModel() color.Model { return m.source.ColorModel() }

func (m orientedImage) Bounds() image.Rectangle {
	width, height := m.source.Bounds().Dx(), m.source.Bounds().Dy()
	if m.orientation >= 5 {
		width, height = height, width
	}
	return image.Rect(0, 0, width, height)
}

func (m orientedImage) At(x, y int) color.Color {
	bounds := m.source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	switch m.orientation {
	case 2:
		x = width - 1 - x
	case 3:
		x, y = width-1-x, height-1-y
	case 4:
		y = height - 1 - y
	case 5:
		x, y = y, x
	case 6:
		x, y = y, height-1-x
	case 7:
		x, y = width-1-y, height-1-x
	case 8:
		x, y = width-1-y, x
	}
	return m.source.At(bounds.Min.X+x, bounds.Min.Y+y)
}
