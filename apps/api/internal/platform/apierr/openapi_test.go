package apierr

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

// openAPIErrorDoc is the slice of openapi.yaml that declares the envelope error enum.
type openAPIErrorDoc struct {
	Components struct {
		Schemas struct {
			ErrorEnvelope struct {
				Properties struct {
					Error struct {
						Enum []string `yaml:"enum"`
					} `yaml:"error"`
				} `yaml:"properties"`
			} `yaml:"ErrorEnvelope"`
		} `yaml:"schemas"`
	} `yaml:"components"`
}

func TestOpenAPIErrorEnumMatchesCatalog(t *testing.T) {
	path := filepath.Join("..", "..", "..", "openapi", "openapi.yaml")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc openAPIErrorDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	got := doc.Components.Schemas.ErrorEnvelope.Properties.Error.Enum

	want := make([]string, 0, len(All()))
	for _, code := range All() {
		want = append(want, string(code))
	}
	if len(got) == 0 {
		t.Fatalf("components.schemas.ErrorEnvelope.properties.error.enum is empty in %s", path)
	}
	if slices.Equal(got, want) {
		return
	}

	var missing, extra []string
	for _, code := range want {
		if !slices.Contains(got, code) {
			missing = append(missing, code)
		}
	}
	for _, code := range got {
		if !slices.Contains(want, code) {
			extra = append(extra, code)
		}
	}
	var detail []string
	if len(missing) > 0 {
		detail = append(detail, "missing from enum: "+strings.Join(missing, ", "))
	}
	if len(extra) > 0 {
		detail = append(detail, "extra in enum: "+strings.Join(extra, ", "))
	}
	if len(missing) == 0 && len(extra) == 0 {
		detail = append(detail, "same codes but order differs from sorted All()")
	}
	t.Fatalf("ErrorEnvelope error enum in %s does not equal apierr.All() (%d codes, enum has %d): %s",
		path, len(want), len(got), strings.Join(detail, "; "))
}
