// Package branding owns the display name, logo, icon and color palette an
// organization uses for its app shell. Branding is tenant data, not a
// subscribable module: any authenticated member may read it and the
// settings.branding.manage permission may change it.
package branding

import (
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	// NearBlack is the dark foreground candidate. It matches the brand's
	// structure color so a derived foreground stays in the product palette.
	NearBlack = "#1A1A1A"
	// White is the light foreground candidate.
	White = "#FFFFFF"
	// MinPrimaryContrast is the WCAG AA threshold for normal text on the
	// primary color.
	MinPrimaryContrast = 4.5
	// MinAccentContrast is the WCAG threshold for non-text UI accents.
	MinAccentContrast = 3.0
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// PaletteError is a validation failure the HTTP handler maps to a 400 with a
// stable machine-readable code.
type PaletteError struct {
	Code    apierr.Code
	Message string
}

// Error implements error.
func (e *PaletteError) Error() string {
	return e.Message
}

func invalidColor(message string) *PaletteError {
	return &PaletteError{Code: apierr.InvalidColor, Message: message}
}

// Palette is the normalized input colors plus the derived primary foreground.
type Palette struct {
	Primary           string
	Accent            *string
	PrimaryForeground string
}

// NormalizeColor trims and upper-cases one #RRGGBB color. Alpha, named colors
// and shorthand are rejected: the API stores exactly one representation.
func NormalizeColor(raw string) (string, error) {
	value := strings.ToUpper(strings.TrimSpace(raw))
	if !hexColor.MatchString(value) {
		return "", invalidColor("color must be #RRGGBB")
	}
	return value, nil
}

// BuildPalette validates the inputs and derives the primary foreground. The
// foreground is white or near-black, whichever contrasts more with the primary;
// the winning ratio must still reach MinPrimaryContrast. An accent, when
// supplied, must reach MinAccentContrast against white or near-black.
func BuildPalette(primary string, accent *string) (Palette, error) {
	normalizedPrimary, err := NormalizeColor(primary)
	if err != nil {
		return Palette{}, err
	}
	primaryLuminance := relativeLuminance(normalizedPrimary)
	whiteContrast := contrastRatio(primaryLuminance, relativeLuminance(White))
	blackContrast := contrastRatio(primaryLuminance, relativeLuminance(NearBlack))
	foreground := White
	foregroundContrast := whiteContrast
	if blackContrast > whiteContrast {
		foreground = NearBlack
		foregroundContrast = blackContrast
	}
	if foregroundContrast < MinPrimaryContrast {
		return Palette{}, &PaletteError{
			Code:    apierr.ColorLowContrast,
			Message: fmt.Sprintf("primary color must have at least %.1f:1 contrast against white or %s", MinPrimaryContrast, NearBlack),
		}
	}

	result := Palette{Primary: normalizedPrimary, PrimaryForeground: foreground}
	if accent == nil {
		return result, nil
	}
	rawAccent := strings.TrimSpace(*accent)
	if rawAccent == "" {
		return result, nil
	}
	normalizedAccent, err := NormalizeColor(rawAccent)
	if err != nil {
		return Palette{}, err
	}
	accentLuminance := relativeLuminance(normalizedAccent)
	if contrastRatio(accentLuminance, relativeLuminance(White)) < MinAccentContrast &&
		contrastRatio(accentLuminance, relativeLuminance(NearBlack)) < MinAccentContrast {
		return Palette{}, &PaletteError{
			Code:    apierr.ColorLowContrast,
			Message: fmt.Sprintf("accent color must have at least %.1f:1 contrast against white or %s", MinAccentContrast, NearBlack),
		}
	}
	result.Accent = &normalizedAccent
	return result, nil
}

// NormalizeDisplayName trims a display name, keeps one space between words and
// enforces the 60-character limit. An empty value clears the stored name.
func NormalizeDisplayName(raw string) (*string, error) {
	name := strings.Join(strings.Fields(raw), " ")
	if name == "" {
		return nil, nil
	}
	if len([]rune(name)) > 60 {
		return nil, fmt.Errorf("display_name must be at most 60 characters")
	}
	return &name, nil
}

// relativeLuminance is the WCAG 2.x relative luminance of a #RRGGBB color.
func relativeLuminance(hex string) float64 {
	red := linearChannel(hex[1:3])
	green := linearChannel(hex[3:5])
	blue := linearChannel(hex[5:7])
	return 0.2126*red + 0.7152*green + 0.0722*blue
}

func linearChannel(pair string) float64 {
	value := float64(hexPair(pair)) / 255
	if value <= 0.04045 {
		return value / 12.92
	}
	return math.Pow((value+0.055)/1.055, 2.4)
}

func hexPair(pair string) int {
	value := 0
	for _, digit := range pair {
		value *= 16
		switch {
		case digit >= '0' && digit <= '9':
			value += int(digit - '0')
		case digit >= 'A' && digit <= 'F':
			value += int(digit-'A') + 10
		case digit >= 'a' && digit <= 'f':
			value += int(digit-'a') + 10
		}
	}
	return value
}

func contrastRatio(first, second float64) float64 {
	lighter, darker := first, second
	if darker > lighter {
		lighter, darker = darker, lighter
	}
	return (lighter + 0.05) / (darker + 0.05)
}
