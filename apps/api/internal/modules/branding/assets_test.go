package branding

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

func testPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	source := image.NewRGBA(image.Rect(0, 0, width, height))
	source.Set(0, 0, color.RGBA{R: 0xB8, G: 0x21, B: 0x32, A: 0xFF})
	var output bytes.Buffer
	if err := png.Encode(&output, source); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

func testWebP(width, height int) []byte {
	data := make([]byte, 30)
	copy(data[0:4], "RIFF")
	binary.LittleEndian.PutUint32(data[4:8], uint32(len(data)-8))
	copy(data[8:12], "WEBP")
	copy(data[12:16], "VP8X")
	binary.LittleEndian.PutUint32(data[16:20], 10)
	data[24] = byte(width - 1)
	data[25] = byte((width - 1) >> 8)
	data[26] = byte((width - 1) >> 16)
	data[27] = byte(height - 1)
	data[28] = byte((height - 1) >> 8)
	data[29] = byte((height - 1) >> 16)
	return data
}

func TestValidateAssetAcceptsPNGWebPAndSVG(t *testing.T) {
	pngAsset, err := ValidateAsset(AssetLogo, testPNG(t, 161, 186))
	if err != nil {
		t.Fatalf("ValidateAsset(PNG) error = %v", err)
	}
	if pngAsset.ContentType != "image/png" || pngAsset.ETag == "" {
		t.Fatalf("PNG asset = %+v", pngAsset)
	}
	webpAsset, err := ValidateAsset(AssetLogo, testWebP(32, 32))
	if err != nil {
		t.Fatalf("ValidateAsset(WebP) error = %v", err)
	}
	if webpAsset.ContentType != "image/webp" {
		t.Fatalf("WebP content type = %q", webpAsset.ContentType)
	}
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 161 186"><path fill="#8E2C2B" d="M0 0H161V65H118V124H70V186H0Z"/></svg>`)
	svgAsset, err := ValidateAsset(AssetLogo, svg)
	if err != nil {
		t.Fatalf("ValidateAsset(SVG) error = %v", err)
	}
	if svgAsset.ContentType != "image/svg+xml" {
		t.Fatalf("SVG content type = %q", svgAsset.ContentType)
	}
}

func TestValidateAssetRejectsWrongMagicAndOversize(t *testing.T) {
	if _, err := ValidateAsset(AssetLogo, []byte("not an image")); !assetCode(err, "unsupported_asset_type") {
		t.Fatalf("wrong magic error = %v", err)
	}
	oversize := append(testPNG(t, 1, 1), make([]byte, MaxLogoBytes)...)
	if _, err := ValidateAsset(AssetLogo, oversize); !assetCode(err, "asset_too_large") {
		t.Fatalf("oversize error = %v", err)
	}
	if _, err := ValidateAsset(AssetIcon, append(testPNG(t, 1, 1), make([]byte, MaxIconBytes)...)); !assetCode(err, "asset_too_large") {
		t.Fatalf("oversize icon error = %v", err)
	}
	// Correct magic bytes with a broken PNG body are not a valid image.
	broken := append([]byte("\x89PNG\r\n\x1a\n"), []byte("not really a png")...)
	if _, err := ValidateAsset(AssetLogo, broken); !assetCode(err, "invalid_image") {
		t.Fatalf("broken PNG error = %v", err)
	}
}

func TestValidateAssetRequiresSquareRasterIcon(t *testing.T) {
	if _, err := ValidateAsset(AssetIcon, testPNG(t, 64, 32)); !assetCode(err, "icon_not_square") {
		t.Fatalf("non-square PNG error = %v", err)
	}
	if _, err := ValidateAsset(AssetIcon, testWebP(64, 32)); !assetCode(err, "icon_not_square") {
		t.Fatalf("non-square WebP error = %v", err)
	}
	if _, err := ValidateAsset(AssetIcon, testPNG(t, 64, 64)); err != nil {
		t.Fatalf("square PNG error = %v", err)
	}
	if _, err := ValidateAsset(AssetIcon, testWebP(64, 64)); err != nil {
		t.Fatalf("square WebP error = %v", err)
	}
}

func TestValidateAssetRejectsHostileSVG(t *testing.T) {
	cases := map[string]string{
		"script":        `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"foreignObject": `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><body xmlns="http://www.w3.org/1999/xhtml">x</body></foreignObject></svg>`,
		"onload":        `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><path d="M0 0"/></svg>`,
		"href":          `<svg xmlns="http://www.w3.org/2000/svg"><a href="https://example.com"><path d="M0 0"/></a></svg>`,
		"image":         `<svg xmlns="http://www.w3.org/2000/svg"><image href="x.png"/></svg>`,
		"not svg":       `<html><body>hi</body></html>`,
		"not xml":       `<svg><path></svg>`,
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ValidateAsset(AssetLogo, []byte(input)); !assetCode(err, "invalid_svg") {
				t.Fatalf("ValidateAsset() error = %v, want invalid_svg", err)
			}
		})
	}
}

func TestAssetKeyPrefix(t *testing.T) {
	org := "6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10"
	if got := AssetKey(org, AssetLogo); got != org+"/branding/logo" {
		t.Fatalf("logo key = %q", got)
	}
	if got := AssetKey(org, AssetIcon); got != org+"/branding/icon" {
		t.Fatalf("icon key = %q", got)
	}
	if !strings.HasPrefix(AssetKey(org, AssetLogo), org+"/branding/") {
		t.Fatal("asset key is not under the organization prefix")
	}
}

func TestAssetETagIsStableAndContentBased(t *testing.T) {
	first, err := ValidateAsset(AssetLogo, testPNG(t, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	second, err := ValidateAsset(AssetLogo, testPNG(t, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	if first.ETag != second.ETag {
		t.Fatalf("same bytes produced different ETags: %q != %q", first.ETag, second.ETag)
	}
	other, err := ValidateAsset(AssetLogo, testPNG(t, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	if first.ETag == other.ETag {
		t.Fatal("different bytes produced the same ETag")
	}
	if !strings.HasPrefix(first.ETag, `"`) || !strings.HasSuffix(first.ETag, `"`) {
		t.Fatalf("ETag %q is not a strong quoted tag", first.ETag)
	}
}

func assetCode(err error, code apierr.Code) bool {
	var target *AssetError
	return errors.As(err, &target) && target.Code == code
}
