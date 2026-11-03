// Package svg validates untrusted SVG artwork before it is stored or served.
// It is shared by item logos and tenant branding so both apply the same
// element and attribute rules.
package svg

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

// Rules are the caller-specific constraints on top of the shared safety rules.
// The zero value only requires a well-formed SVG root without scripts, embedded
// images, external references, event handlers or animation.
type Rules struct {
	// MaxBytes rejects an artwork larger than this many bytes. Zero means no
	// size rule here; the caller may enforce its own limit.
	MaxBytes int
	// ViewBox, when set, is the only viewBox the root may use.
	ViewBox string
	// RejectFixedSize rejects width and height on the root element.
	RejectFixedSize bool
}

// forbiddenElements keep artwork flat and self-contained: no text labels,
// embedded images, scripts, external references or animation.
var forbiddenElements = map[string]bool{
	"text": true, "tspan": true, "image": true, "script": true, "foreignObject": true,
	"style": true, "use": true, "a": true, "animate": true, "animateTransform": true, "set": true,
}

// Validate checks that data is well-formed XML with an SVG root and none of the
// forbidden elements or attributes in Rules.
func Validate(data []byte, rules Rules) error {
	if len(data) == 0 {
		return errors.New("SVG is empty")
	}
	if rules.MaxBytes > 0 && len(data) > rules.MaxBytes {
		return fmt.Errorf("SVG is %d bytes, limit is %d", len(data), rules.MaxBytes)
	}
	decoder := xml.NewDecoder(bytes.NewReader(data))
	rootSeen := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("not well-formed XML: %w", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !rootSeen {
			rootSeen = true
			if start.Name.Local != "svg" {
				return errors.New("root element must be svg")
			}
			if rules.ViewBox != "" && attrValue(start, "viewBox") != rules.ViewBox {
				return fmt.Errorf("viewBox must be %q", rules.ViewBox)
			}
			if rules.RejectFixedSize && (attrValue(start, "width") != "" || attrValue(start, "height") != "") {
				return errors.New("width and height must not be set")
			}
		}
		if forbiddenElements[start.Name.Local] {
			return fmt.Errorf("element <%s> is not allowed", start.Name.Local)
		}
		for _, attr := range start.Attr {
			name := attr.Name.Local
			if name == "href" {
				return errors.New("href is not allowed")
			}
			if strings.HasPrefix(name, "on") {
				return fmt.Errorf("event attribute %q is not allowed", name)
			}
		}
	}
	if !rootSeen {
		return errors.New("no svg element")
	}
	return nil
}

func attrValue(element xml.StartElement, local string) string {
	for _, attr := range element.Attr {
		if attr.Name.Local == local {
			return attr.Value
		}
	}
	return ""
}
