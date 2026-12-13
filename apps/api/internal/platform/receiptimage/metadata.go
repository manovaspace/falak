package receiptimage

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const maxExifBytes = 65536

func invalidMetadata() error {
	return fmt.Errorf("%w: image metadata", ErrInvalidImage)
}

func inspectMetadata(data []byte, format string) (orientation int, progressive bool, err error) {
	if format == "png" {
		orientation, err = pngOrientation(data)
		return orientation, false, err
	}
	orientation = 1
	foundExif := false
	// JPEG starts with SOI. Metadata segments precede the first scan.
	for offset := 2; offset < len(data); {
		if data[offset] != 0xff {
			return 0, false, invalidMetadata()
		}
		for offset < len(data) && data[offset] == 0xff {
			offset++
		}
		if offset >= len(data) {
			return 0, false, invalidMetadata()
		}
		marker := data[offset]
		offset++
		if marker == 0xda {
			return orientation, progressive, nil
		}
		if marker == 0xd9 {
			return 0, false, invalidMetadata()
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd7 {
			continue
		}
		if offset+2 > len(data) {
			return 0, false, invalidMetadata()
		}
		length := int(binary.BigEndian.Uint16(data[offset:]))
		if length < 2 || length > len(data)-offset {
			return 0, false, invalidMetadata()
		}
		payload := data[offset+2 : offset+length]
		if marker == 0xc2 {
			progressive = true
		}
		if marker == 0xe1 && bytes.HasPrefix(payload, []byte("Exif\x00\x00")) {
			if foundExif {
				return 0, false, invalidMetadata()
			}
			foundExif = true
			orientation, err = tiffOrientation(payload[6:])
			if err != nil {
				return 0, false, err
			}
		}
		offset += length
	}
	return 0, false, invalidMetadata()
}

func pngOrientation(data []byte) (int, error) {
	orientation := 1
	foundExif := false
	for offset := 8; offset < len(data); {
		if len(data)-offset < 12 {
			return 0, invalidMetadata()
		}
		length := uint64(binary.BigEndian.Uint32(data[offset:]))
		if length > uint64(len(data)-offset-12) {
			return 0, invalidMetadata()
		}
		end := offset + 8 + int(length)
		kind := string(data[offset+4 : offset+8])
		if kind == "eXIf" {
			if foundExif {
				return 0, invalidMetadata()
			}
			foundExif = true
			var err error
			orientation, err = tiffOrientation(data[offset+8 : end])
			if err != nil {
				return 0, err
			}
		}
		offset = end + 4
		if kind == "IEND" {
			return orientation, nil
		}
	}
	return 0, invalidMetadata()
}

// tiffOrientation reads only the first TIFF IFD. It never follows pointers.
func tiffOrientation(data []byte) (int, error) {
	if len(data) < 8 || len(data) > maxExifBytes {
		return 0, invalidMetadata()
	}
	var order binary.ByteOrder
	switch string(data[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, invalidMetadata()
	}
	if order.Uint16(data[2:4]) != 42 {
		return 0, invalidMetadata()
	}
	offset := uint64(order.Uint32(data[4:8]))
	if offset < 8 || offset+2 > uint64(len(data)) {
		return 0, invalidMetadata()
	}
	count := uint64(order.Uint16(data[offset : offset+2]))
	// Each entry occupies 12 bytes. The directory ends with a 4-byte pointer.
	if offset+2+12*count+4 > uint64(len(data)) {
		return 0, invalidMetadata()
	}
	orientation := 1
	found := false
	for i := uint64(0); i < count; i++ {
		entry := data[offset+2+12*i : offset+2+12*(i+1)]
		if order.Uint16(entry[:2]) != 0x0112 {
			continue
		}
		if found || order.Uint16(entry[2:4]) != 3 || order.Uint32(entry[4:8]) != 1 {
			return 0, invalidMetadata()
		}
		found = true
		orientation = int(order.Uint16(entry[8:10]))
		if orientation < 1 || orientation > 8 {
			return 0, invalidMetadata()
		}
	}
	return orientation, nil
}
