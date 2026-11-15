package branding

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image/png"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	svgart "github.com/manovaspace/falak/apps/api/internal/platform/svg"
)

const (
	// MaxLogoBytes is the largest logo image accepted.
	MaxLogoBytes = 512 << 10
	// MaxIconBytes is the largest icon image accepted.
	MaxIconBytes = 128 << 10
)

// AssetKind names one of the two tenant images.
type AssetKind string

const (
	// AssetLogo is the wide brand mark.
	AssetLogo AssetKind = "logo"
	// AssetIcon is the square app icon.
	AssetIcon AssetKind = "icon"
)

// Valid reports whether kind is one this module serves.
func (k AssetKind) Valid() bool {
	return k == AssetLogo || k == AssetIcon
}

// MaxBytes is the size limit for this asset kind.
func (k AssetKind) MaxBytes() int64 {
	if k == AssetIcon {
		return MaxIconBytes
	}
	return MaxLogoBytes
}

// AssetError is an upload validation failure the HTTP handler maps to a status.
type AssetError struct {
	Status  int
	Code    apierr.Code
	Message string
}

// Error implements error.
func (e *AssetError) Error() string {
	return e.Message
}

func assetError(status int, code apierr.Code, message string) *AssetError {
	return &AssetError{Status: status, Code: code, Message: message}
}

// Asset is one validated image and its strong entity tag.
type Asset struct {
	Data        []byte
	ContentType string
	ETag        string
}

// ValidateAsset checks the bytes, not the request header: PNG and WebP must
// carry their real signature and structure, and SVG must pass the same
// sanitizer item logos use. An icon supplied as a raster image must be square.
func ValidateAsset(kind AssetKind, data []byte) (Asset, error) {
	if !kind.Valid() {
		return Asset{}, assetError(400, apierr.InvalidAssetKind, "asset kind must be logo or icon")
	}
	if len(data) == 0 {
		return Asset{}, assetError(400, apierr.AssetRequired, "asset body is required")
	}
	if int64(len(data)) > kind.MaxBytes() {
		return Asset{}, assetError(413, apierr.AssetTooLarge, fmt.Sprintf("%s image exceeds the size limit", kind))
	}

	contentType, width, height, err := inspectImage(data)
	if err != nil {
		return Asset{}, err
	}
	if kind == AssetIcon && contentType != "image/svg+xml" && width != height {
		return Asset{}, assetError(400, apierr.IconNotSquare, "icon images must be square")
	}
	sum := sha256.Sum256(data)
	return Asset{
		Data:        data,
		ContentType: contentType,
		ETag:        `"` + hex.EncodeToString(sum[:]) + `"`,
	}, nil
}

func inspectImage(data []byte) (string, int, int, error) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		width, height, err := pngDimensions(data)
		if err != nil {
			return "", 0, 0, err
		}
		return "image/png", width, height, nil
	case len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		width, height, err := webpDimensions(data)
		if err != nil {
			return "", 0, 0, err
		}
		return "image/webp", width, height, nil
	default:
		trimmed := bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}))
		if len(trimmed) > 0 && trimmed[0] == '<' {
			if err := svgart.Validate(trimmed, svgart.Rules{}); err != nil {
				return "", 0, 0, assetError(400, apierr.InvalidSvg, err.Error())
			}
			return "image/svg+xml", 0, 0, nil
		}
		return "", 0, 0, assetError(415, apierr.UnsupportedAssetType, "asset must be PNG, WebP or SVG")
	}
}

func pngDimensions(data []byte) (int, int, error) {
	if len(data) < 24 || string(data[12:16]) != "IHDR" || binary.BigEndian.Uint32(data[8:12]) != 13 {
		return 0, 0, assetError(400, apierr.InvalidImage, "PNG header is incomplete")
	}
	width := binary.BigEndian.Uint32(data[16:20])
	height := binary.BigEndian.Uint32(data[20:24])
	if width == 0 || height == 0 {
		return 0, 0, assetError(400, apierr.InvalidImage, "PNG dimensions are invalid")
	}
	// DecodeConfig also verifies the header chunks beyond the first signature,
	// so a file with valid magic bytes but a broken IHDR is not stored.
	config, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return 0, 0, assetError(400, apierr.InvalidImage, "PNG image is not decodable")
	}
	return config.Width, config.Height, nil
}

// webpDimensions reads the canvas size from the VP8X, VP8 or VP8L chunk. The
// chunk walk is deliberately strict so a truncated file never reports a
// plausible size.
func webpDimensions(data []byte) (int, int, error) {
	if len(data) < 20 {
		return 0, 0, assetError(400, apierr.InvalidImage, "WebP header is incomplete")
	}
	riffSize := int(binary.LittleEndian.Uint32(data[4:8]))
	if riffSize+8 > len(data) {
		return 0, 0, assetError(400, apierr.InvalidImage, "WebP file is truncated")
	}
	for offset := 12; offset+8 <= len(data); {
		fourCC := string(data[offset : offset+4])
		size := int(binary.LittleEndian.Uint32(data[offset+4 : offset+8]))
		payload := offset + 8
		if size < 0 || payload+size > len(data) {
			return 0, 0, assetError(400, apierr.InvalidImage, "WebP chunk is truncated")
		}
		switch fourCC {
		case "VP8X":
			if size < 10 {
				return 0, 0, assetError(400, apierr.InvalidImage, "WebP VP8X chunk is incomplete")
			}
			width := int(data[payload+4]) | int(data[payload+5])<<8 | int(data[payload+6])<<16
			height := int(data[payload+7]) | int(data[payload+8])<<8 | int(data[payload+9])<<16
			return width + 1, height + 1, nil
		case "VP8 ":
			if size < 10 || data[payload+3] != 0x9d || data[payload+4] != 0x01 || data[payload+5] != 0x2a {
				return 0, 0, assetError(400, apierr.InvalidImage, "WebP VP8 frame header is invalid")
			}
			width := int(binary.LittleEndian.Uint16(data[payload+6:payload+8]) & 0x3fff)
			height := int(binary.LittleEndian.Uint16(data[payload+8:payload+10]) & 0x3fff)
			return width, height, nil
		case "VP8L":
			if size < 5 || data[payload] != 0x2f {
				return 0, 0, assetError(400, apierr.InvalidImage, "WebP VP8L header is invalid")
			}
			bits := binary.LittleEndian.Uint32(data[payload+1 : payload+5])
			width := int(bits&0x3fff) + 1
			height := int((bits>>14)&0x3fff) + 1
			return width, height, nil
		}
		next := payload + size
		if size%2 == 1 {
			next++
		}
		offset = next
	}
	return 0, 0, assetError(400, apierr.InvalidImage, "WebP has no supported image chunk")
}

// AssetKey is the object key for one organization's image. The organization
// prefix keeps tenants apart even though the object store is shared.
func AssetKey(orgID string, kind AssetKind) string {
	return orgID + "/branding/" + string(kind)
}

// ContentType returns the stored media type without trusting stored metadata.
// It is used when serving an object written by an older version.
func ContentType(data []byte) (string, bool) {
	contentType, _, _, err := inspectImage(data)
	if err != nil {
		return "", false
	}
	return contentType, true
}

// IsSVG reports whether the content type is SVG, which needs the script-blocking
// response headers.
func IsSVG(contentType string) bool {
	return strings.HasPrefix(contentType, "image/svg+xml")
}
