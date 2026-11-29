package branding

import (
	"errors"
	"testing"
)

func pointer(value string) *string { return &value }

func TestBuildPaletteNormalizesAndDerivesForeground(t *testing.T) {
	palette, err := BuildPalette("  #b82132 ", pointer("#8d1523"))
	if err != nil {
		t.Fatalf("BuildPalette() error = %v", err)
	}
	if palette.Primary != "#B82132" {
		t.Fatalf("primary = %q, want #B82132", palette.Primary)
	}
	if palette.PrimaryForeground != White {
		t.Fatalf("primary foreground = %q, want white", palette.PrimaryForeground)
	}
	if palette.Accent == nil || *palette.Accent != "#8D1523" {
		t.Fatalf("accent = %v, want #8D1523", palette.Accent)
	}
}

func TestBuildPaletteChoosesNearBlackOnLightPrimary(t *testing.T) {
	palette, err := BuildPalette("#FFFFFF", nil)
	if err != nil {
		t.Fatalf("BuildPalette() error = %v", err)
	}
	if palette.PrimaryForeground != NearBlack {
		t.Fatalf("primary foreground = %q, want %s", palette.PrimaryForeground, NearBlack)
	}
	if palette.Accent != nil {
		t.Fatalf("accent = %v, want nil", palette.Accent)
	}
}

func TestBuildPaletteRejectsLowContrastPrimary(t *testing.T) {
	for _, primary := range []string{"#777777", "#777778", "#808080"} {
		_, err := BuildPalette(primary, nil)
		var paletteErr *PaletteError
		if !errors.As(err, &paletteErr) || paletteErr.Code != "color_low_contrast" {
			t.Fatalf("BuildPalette(%q) error = %v, want color_low_contrast", primary, err)
		}
	}
}

func TestBuildPaletteRejectsInvalidPrimary(t *testing.T) {
	for _, primary := range []string{"", "red", "#fff", "#GGGGGG", "B82132", "#B82132FF", "transparent", "#12 3456"} {
		_, err := BuildPalette(primary, nil)
		var paletteErr *PaletteError
		if !errors.As(err, &paletteErr) || paletteErr.Code != "invalid_color" {
			t.Fatalf("BuildPalette(%q) error = %v, want invalid_color", primary, err)
		}
	}
}

func TestBuildPaletteAccentRules(t *testing.T) {
	// The accent must contrast with white or near-black. A mid-tone passes
	// through the near-black side and is normalized like the primary.
	palette, err := BuildPalette("#B82132", pointer("#777777"))
	if err != nil {
		t.Fatalf("BuildPalette() error = %v", err)
	}
	if palette.Accent == nil || *palette.Accent != "#777777" {
		t.Fatalf("accent = %v, want #777777", palette.Accent)
	}

	if palette, err := BuildPalette("#B82132", pointer("  ")); err != nil || palette.Accent != nil {
		t.Fatalf("blank accent = %v, err %v; want nil accent", palette.Accent, err)
	}

	for _, accent := range []string{"#GGGGGG", "#12345", "blue", "#12345678"} {
		_, err := BuildPalette("#B82132", pointer(accent))
		var paletteErr *PaletteError
		if !errors.As(err, &paletteErr) || paletteErr.Code != "invalid_color" {
			t.Fatalf("BuildPalette(accent %q) error = %v, want invalid_color", accent, err)
		}
	}
}

func TestNormalizeDisplayName(t *testing.T) {
	name, err := NormalizeDisplayName("  Fryto   Ops  ")
	if err != nil {
		t.Fatalf("NormalizeDisplayName() error = %v", err)
	}
	if name == nil || *name != "Fryto Ops" {
		t.Fatalf("display name = %v, want Fryto Ops", name)
	}
	if name, err := NormalizeDisplayName("   "); err != nil || name != nil {
		t.Fatalf("blank name = %v, err %v; want nil", name, err)
	}
	tooLong := ""
	for range 61 {
		tooLong += "x"
	}
	if _, err := NormalizeDisplayName(tooLong); err == nil {
		t.Fatal("NormalizeDisplayName() accepted 61 characters")
	}
	// The limit counts runes, not bytes.
	sixtyRunes := ""
	for range 60 {
		sixtyRunes += "ف"
	}
	if _, err := NormalizeDisplayName(sixtyRunes); err != nil {
		t.Fatalf("NormalizeDisplayName(60 Persian runes) error = %v", err)
	}
}

func TestBuildPaletteContrastParityAcrossSeeds(t *testing.T) {
	// Seeds accepted by save-time validation must always maintain >= 4.5:1
	// contrast with their derived primary foreground (White or NearBlack).
	for _, primary := range []string{"#2563EB", "#B82132", "#123456", "#0A0A0A", "#FFFFFF", "#0000FF"} {
		palette, err := BuildPalette(primary, nil)
		if err != nil {
			t.Fatalf("BuildPalette(%q) unexpected error = %v", primary, err)
		}
		ratio := contrastRatio(relativeLuminance(palette.Primary), relativeLuminance(palette.PrimaryForeground))
		if ratio < MinPrimaryContrast {
			t.Fatalf("BuildPalette(%q) foreground ratio = %.2f, want >= %.1f", primary, ratio, MinPrimaryContrast)
		}
		if palette.Accent != nil {
			t.Fatalf("BuildPalette(%q, nil) accent = %v, want nil", primary, palette.Accent)
		}
	}
}
