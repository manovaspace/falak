package receiptimage

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"runtime"
	"testing"
)

func TestCodecVariants(t *testing.T) {
	for _, tc := range []struct {
		filename    string
		format      string
		progressive bool
	}{
		{"video-001.cmyk.jpeg", "jpeg", false},
		{"video-001.progressive.jpeg", "jpeg", true},
		{"gray-gradient.interlaced.png", "png", false},
	} {
		t.Run(tc.filename, func(t *testing.T) {
			input, err := os.ReadFile("testdata/" + tc.filename)
			if err != nil {
				t.Fatal(err)
			}
			_, progressive, err := inspectMetadata(input, tc.format)
			if err != nil || progressive != tc.progressive {
				t.Fatalf("progressive=%t err=%v", progressive, err)
			}
			original, _, err := image.Decode(bytes.NewReader(input))
			if err != nil {
				t.Fatal(err)
			}
			if tc.filename == "video-001.cmyk.jpeg" {
				if _, ok := original.(*image.CMYK); !ok {
					t.Fatalf("fixture decoded as %T", original)
				}
			}
			if tc.format == "png" && input[28] != 1 {
				t.Fatal("fixture is not interlaced")
			}
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			got, err := Normalize(context.Background(), tc.filename, input, 0)
			runtime.ReadMemStats(&after)
			if err != nil {
				t.Fatal(err)
			}
			if got.MediaType != "image/jpeg" {
				t.Fatal(got.MediaType)
			}
			decoded, err := jpeg.Decode(bytes.NewReader(got.Contents))
			if err != nil {
				t.Fatal(err)
			}
			if decoded.Bounds() != original.Bounds() {
				t.Fatalf("bounds=%v want=%v", decoded.Bounds(), original.Bounds())
			}
			width, height := original.Bounds().Dx(), original.Bounds().Dy()
			interlaced := tc.format == "png"
			paddedPixels := int64((width+15)/16*16) * int64((height+15)/16*16)
			sourceBytes := int64(8)
			if progressive {
				sourceBytes += 16
			}
			if interlaced {
				sourceBytes += 8
			}
			estimate := paddedPixels*sourceBytes + int64(width*height*4) + int64(len(input)) + 2*DefaultMaxBytes + codecAllowance
			allocated := int64(after.TotalAlloc - before.TotalAlloc)
			if allocated > estimate {
				t.Fatalf("allocated=%d estimate=%d", allocated, estimate)
			}
			t.Logf("normalization allocated %d bytes, estimate %d bytes", allocated, estimate)
		})
	}
}

func TestProgressiveMemoryRejectedBeforeDecode(t *testing.T) {
	input, err := os.ReadFile("testdata/video-001.progressive.jpeg")
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Clone(input)
	patched := false
	for offset := 2; offset+4 < len(data); {
		if data[offset] != 0xff {
			t.Fatal("unexpected marker")
		}
		marker := data[offset+1]
		length := int(binary.BigEndian.Uint16(data[offset+2:]))
		if marker == 0xc2 {
			binary.BigEndian.PutUint16(data[offset+5:], 4000)
			binary.BigEndian.PutUint16(data[offset+7:], 6000)
			patched = true
			break
		}
		offset += 2 + length
	}
	if !patched {
		t.Fatal("progressive SOF not found")
	}
	if _, err := Normalize(context.Background(), "large.jpeg", data, 0); !errors.Is(err, ErrTooLarge) {
		t.Fatal(err)
	}
}

func TestInterlacedMemoryAdmission(t *testing.T) {
	if withinMemory(6000, 4000, 1920, 1280, 1<<20, DefaultMaxBytes, false, true) {
		t.Fatal("24MP interlaced input must exceed the memory budget")
	}
}
