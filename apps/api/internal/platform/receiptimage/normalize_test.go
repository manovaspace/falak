package receiptimage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"
)

func pngBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func fixture() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i, v := range []uint8{20, 60, 100, 140, 180, 220} {
		img.SetNRGBA(i%3, i/3, color.NRGBA{R: v, G: v, B: v, A: 255})
	}
	return img
}

func tiff(order binary.ByteOrder, orientation int) []byte {
	data := make([]byte, 26)
	if order == binary.LittleEndian {
		copy(data, "II")
	} else {
		copy(data, "MM")
	}
	order.PutUint16(data[2:], 42)
	order.PutUint32(data[4:], 8)
	order.PutUint16(data[8:], 1)
	order.PutUint16(data[10:], 0x0112)
	order.PutUint16(data[12:], 3)
	order.PutUint32(data[14:], 1)
	order.PutUint16(data[18:], uint16(orientation))
	return data
}

func jpegExif(data, exif []byte) []byte {
	payload := append([]byte("Exif\x00\x00"), exif...)
	out := append([]byte{}, data[:2]...)
	out = append(out, 0xff, 0xe1, byte((len(payload)+2)>>8), byte(len(payload)+2))
	out = append(out, payload...)
	return append(out, data[2:]...)
}

func pngChunk(kind string, data []byte) []byte {
	out := make([]byte, 12+len(data))
	binary.BigEndian.PutUint32(out, uint32(len(data)))
	copy(out[4:8], kind)
	copy(out[8:], data)
	binary.BigEndian.PutUint32(out[8+len(data):], crc32.ChecksumIEEE(out[4:8+len(data)]))
	return out
}

func pngExif(data, exif []byte) []byte {
	out := append([]byte{}, data[:33]...)
	out = append(out, pngChunk("eXIf", exif)...)
	return append(out, data[33:]...)
}

func TestPDFPassthrough(t *testing.T) {
	input := []byte("%PDF-1.7\nunchanged bytes\n%%EOF")
	got, err := Normalize(context.Background(), "invoice.pdf", input, 0)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(input)
	if !bytes.Equal(got.Contents, input) || got.MediaType != "application/pdf" || got.Filename != "invoice.pdf" || got.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("unexpected PDF result: %+v", got)
	}
}

func TestOpaquePNGReencoded(t *testing.T) {
	input := pngExif(pngBytes(t, fixture()), tiff(binary.LittleEndian, 1))
	got, err := Normalize(context.Background(), `C:\upload\receipt.PNG`, input, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.MediaType != "image/jpeg" || got.Filename != "receipt.jpg" || bytes.Equal(got.Contents, input) {
		t.Fatalf("unexpected output: %+v", got)
	}
	if bytes.Contains(got.Contents, []byte("Exif")) || bytes.Contains(got.Contents, []byte("eXIf")) {
		t.Fatal("source metadata remains")
	}
	decoded, err := jpeg.Decode(bytes.NewReader(got.Contents))
	if err != nil {
		t.Fatal(err)
	}
	if decoded.Bounds() != image.Rect(0, 0, 3, 2) {
		t.Fatal(decoded.Bounds())
	}
	sum := sha256.Sum256(got.Contents)
	if got.SHA256 != hex.EncodeToString(sum[:]) {
		t.Fatal("digest does not describe output")
	}
	if len(got.Contents) <= len(input) {
		t.Fatal("fixture must prove larger output has no original fallback")
	}
}

func TestTransparentPNG(t *testing.T) {
	img := fixture()
	img.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 64})
	input := pngExif(pngBytes(t, img), tiff(binary.BigEndian, 1))
	got, err := Normalize(context.Background(), "transparent.jpeg", input, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.MediaType != "image/png" || got.Filename != "transparent.png" || bytes.Contains(got.Contents, []byte("eXIf")) {
		t.Fatalf("unexpected output: %+v", got)
	}
	decoded, err := png.Decode(bytes.NewReader(got.Contents))
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, alpha := decoded.At(0, 0).RGBA()
	if alpha != 64*257 {
		t.Fatalf("alpha = %d", alpha)
	}
}

func TestAllOrientations(t *testing.T) {
	want := [][]uint8{
		{20, 60, 100, 140, 180, 220}, {100, 60, 20, 220, 180, 140},
		{220, 180, 140, 100, 60, 20}, {140, 180, 220, 20, 60, 100},
		{20, 140, 60, 180, 100, 220}, {140, 20, 180, 60, 220, 100},
		{220, 100, 180, 60, 140, 20}, {100, 220, 60, 180, 20, 140},
	}
	for orientation := 1; orientation <= 8; orientation++ {
		for _, format := range []string{"jpeg", "png"} {
			t.Run(format+string(rune('0'+orientation)), func(t *testing.T) {
				var input []byte
				if format == "jpeg" {
					input = jpegExif(jpegBytes(t, fixture()), tiff(binary.LittleEndian, orientation))
				} else {
					input = pngExif(pngBytes(t, fixture()), tiff(binary.BigEndian, orientation))
				}
				got, err := Normalize(context.Background(), "receipt.any", input, 0)
				if err != nil {
					t.Fatal(err)
				}
				decoded, err := jpeg.Decode(bytes.NewReader(got.Contents))
				if err != nil {
					t.Fatal(err)
				}
				width, height := 3, 2
				if orientation >= 5 {
					width, height = height, width
				}
				if decoded.Bounds() != image.Rect(0, 0, width, height) {
					t.Fatal(decoded.Bounds())
				}
				for i, value := range want[orientation-1] {
					r, _, _, _ := decoded.At(i%width, i/width).RGBA()
					delta := int(r>>8) - int(value)
					if delta < -12 || delta > 12 {
						t.Fatalf("pixel %d = %d, want approximately %d", i, r>>8, value)
					}
				}
			})
		}
	}
}

func TestTIFFValidation(t *testing.T) {
	for _, order := range []binary.ByteOrder{binary.LittleEndian, binary.BigEndian} {
		for orientation := 1; orientation <= 8; orientation++ {
			got, err := tiffOrientation(tiff(order, orientation))
			if err != nil || got != orientation {
				t.Fatalf("orientation = %d, err = %v", got, err)
			}
		}
	}
	good := tiff(binary.LittleEndian, 6)
	for length := 0; length < len(good); length++ {
		if _, err := tiffOrientation(good[:length]); !errors.Is(err, ErrInvalidImage) {
			t.Fatalf("length %d: %v", length, err)
		}
	}
	for _, mutate := range []func([]byte){
		func(b []byte) { b[0] = 'x' }, func(b []byte) { b[2] = 43 },
		func(b []byte) { binary.LittleEndian.PutUint32(b[4:], 0xffffffff) },
		func(b []byte) { binary.LittleEndian.PutUint16(b[8:], 65535) },
		func(b []byte) { binary.LittleEndian.PutUint16(b[12:], 4) },
		func(b []byte) { binary.LittleEndian.PutUint32(b[14:], 2) },
		func(b []byte) { binary.LittleEndian.PutUint16(b[18:], 9) },
	} {
		bad := bytes.Clone(good)
		mutate(bad)
		if _, err := tiffOrientation(bad); !errors.Is(err, ErrInvalidImage) {
			t.Fatalf("malformed TIFF: %v", err)
		}
	}
	if _, err := tiffOrientation(make([]byte, maxExifBytes+1)); !errors.Is(err, ErrInvalidImage) {
		t.Fatal(err)
	}
}

func TestMalformedImages(t *testing.T) {
	jpg := jpegBytes(t, fixture())
	pngData := pngBytes(t, fixture())
	cases := [][]byte{
		jpg[:len(jpg)/2], jpg[:len(jpg)-2], pngData[:len(pngData)-12],
		jpegExif(jpg, []byte("IIbroken")), pngExif(pngData, []byte("MMbroken")),
		jpegExif(jpegExif(jpg, tiff(binary.LittleEndian, 1)), tiff(binary.LittleEndian, 1)),
		pngExif(pngExif(pngData, tiff(binary.LittleEndian, 1)), tiff(binary.LittleEndian, 1)),
	}
	for i, data := range cases {
		if _, err := Normalize(context.Background(), "bad", data, 0); !errors.Is(err, ErrInvalidImage) {
			t.Fatalf("case %d: %v", i, err)
		}
	}
	if _, err := Normalize(context.Background(), "fake.jpg", []byte("not an image"), 0); !errors.Is(err, ErrUnsupportedType) {
		t.Fatal(err)
	}
}

func TestDimensionLimitsBeforeDecode(t *testing.T) {
	for _, dimensions := range [][2]int{{16385, 1}, {6000, 6000}} {
		data := pngBytes(t, fixture())
		binary.BigEndian.PutUint32(data[16:], uint32(dimensions[0]))
		binary.BigEndian.PutUint32(data[20:], uint32(dimensions[1]))
		binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
		if _, err := Normalize(context.Background(), "large.png", data, 0); !errors.Is(err, ErrTooLarge) {
			t.Fatalf("%v: %v", dimensions, err)
		}
	}
}

func TestByteLimits(t *testing.T) {
	data := pngBytes(t, fixture())
	if _, err := Normalize(context.Background(), "image.png", data, int64(len(data)-1)); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	// The tiny PNG fits, but JPEG output is larger than this limit.
	if _, err := Normalize(context.Background(), "image.png", data, int64(len(data))); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
	pdf := []byte("%PDF-1.7\nbytes")
	if _, err := Normalize(context.Background(), "file.pdf", pdf, int64(len(pdf)-1)); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestBusyAndCancellation(t *testing.T) {
	data := pngBytes(t, fixture())
	decodeSlot <- struct{}{}
	_, err := Normalize(context.Background(), "image.png", data, 0)
	<-decodeSlot
	if !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Normalize(ctx, "image.png", data, 0); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	writer := limitedWriter{ctx: ctx, limit: 1024}
	if _, err := writer.Write([]byte("data")); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestWorkingMemoryAdmission(t *testing.T) {
	if withinMemory(6000, 4000, 1920, 1280, 10<<20, 10<<20, false, false) {
		t.Fatal("24MP sequential image must exceed the memory limit")
	}
	if withinMemory(6000, 4000, 1920, 1280, 10<<20, 10<<20, true, false) {
		t.Fatal("24MP progressive image must exceed the memory limit")
	}
	if !withinMemory(1600, 1600, 1600, 1600, 1<<20, 10<<20, true, false) {
		t.Fatal("2.56MP progressive image must fit")
	}
	if !withinMemory(3200, 2500, 1920, 1500, 1<<20, 10<<20, false, false) {
		t.Fatal("8MP sequential image must fit")
	}
	if maxWorkingBytes > 128<<20 {
		t.Fatal("normalization must leave memory for the 192MiB API process")
	}
	if withinMemory(1, 1, 1, 1, 1, 1<<62, false, false) {
		t.Fatal("large configured limit must not overflow")
	}
	if validDimensions(0, 1) || validDimensions(16384, 16384) {
		t.Fatal("invalid dimensions admitted")
	}
}

func TestSixteenBitPNGMemoryRejectedBeforeDecode(t *testing.T) {
	// Use a real RGBA64 PNG header with dimensions that require a 183MiB source.
	// The occupied slot proves rejection happens before any decoder can run.
	data := pngBytes(t, image.NewNRGBA64(image.Rect(0, 0, 3, 2)))
	if data[24] != 16 || data[25] != 6 {
		t.Fatalf("fixture depth = %d, color type = %d", data[24], data[25])
	}
	binary.BigEndian.PutUint32(data[16:], 6000)
	binary.BigEndian.PutUint32(data[20:], 4000)
	binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
	if !validDimensions(6000, 4000) {
		t.Fatal("fixture must pass the dimension limit")
	}
	decodeSlot <- struct{}{}
	defer func() { <-decodeSlot }()
	if _, err := Normalize(context.Background(), "large-rgba64.png", data, 0); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("16-bit PNG memory admission = %v, want ErrTooLarge before decode", err)
	}
}

func TestResizeAllocationBound(t *testing.T) {
	if testing.Short() {
		t.Skip("allocation fixture")
	}
	for _, depth := range []int{8, 16} {
		t.Run(fmt.Sprintf("depth%d", depth), func(t *testing.T) {
			var img image.Image
			if depth == 16 {
				img = image.NewNRGBA64(image.Rect(0, 0, 3200, 2500))
			} else {
				img = image.NewNRGBA(image.Rect(0, 0, 3200, 2500))
			}
			// Transparent pixels exercise PNG encoding and the larger source buffers.
			input := pngBytes(t, img)
			img = nil
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			got, err := Normalize(context.Background(), "large.png", input, 0)
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			allocated := after.TotalAlloc - before.TotalAlloc
			if allocated > uint64(maxWorkingBytes) {
				t.Fatalf("allocated %d bytes, limit %d", allocated, maxWorkingBytes)
			}
			config, _, err := image.DecodeConfig(bytes.NewReader(got.Contents))
			if err != nil || config.Width != 1920 || config.Height != 1500 {
				t.Fatalf("config=%+v err=%v", config, err)
			}
			t.Logf("8MP %d-bit transparent normalization allocated %d bytes", depth, allocated)
		})
	}
}

func TestFilenameAndNoUpscaling(t *testing.T) {
	for _, name := range []string{strings.Repeat("a", 255), strings.Repeat("a", 253) + ".x", strings.Repeat("ی", 255), strings.Repeat("🙂", 255) + ".png", "bad\xffname"} {
		got := outputFilename(name, ".jpg")
		if len(got) > 255 || !utf8.ValidString(got) || !strings.HasSuffix(got, ".jpg") {
			t.Fatalf("invalid output filename: bytes=%d valid=%t", len(got), utf8.ValidString(got))
		}
	}
	for _, name := range []string{"", ".", "..", ".png"} {
		if got := outputFilename(name, ".jpg"); strings.Contains(got, "/") || !strings.HasSuffix(got, ".jpg") {
			t.Fatal(got)
		}
	}
	for _, tc := range []struct{ width, height, wantWidth, wantHeight int }{
		{3, 2, 3, 2}, {4000, 3000, 1920, 1440}, {3000, 4000, 1440, 1920}, {16384, 1, 1920, 1},
	} {
		w, h := outputDimensions(tc.width, tc.height)
		if w != tc.wantWidth || h != tc.wantHeight {
			t.Fatalf("%+v: %d,%d", tc, w, h)
		}
	}
}
