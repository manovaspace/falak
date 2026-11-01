package testutil

import "testing"

func TestResolveTestDatabase(t *testing.T) {
	const (
		primary  = "postgres://postgres:postgres@localhost:5432/fryto_test?sslmode=disable"
		fallback = "postgres://postgres:postgres@localhost:5432/test?sslmode=disable"
		other    = "postgres://postgres:postgres@localhost:5432/fryto_test?sslmode=disable"
	)
	for _, test := range []struct {
		name          string
		primary       string
		fallback      string
		reset         string
		wantURL       string
		wantReset     bool
		wantSuffixReq bool
	}{
		{
			name:          "both set uses the explicit variable",
			primary:       primary,
			fallback:      fallback,
			reset:         "true",
			wantURL:       primary,
			wantReset:     true,
			wantSuffixReq: true,
		},
		{
			name:      "fallback named test is allowed",
			fallback:  fallback,
			wantURL:   fallback,
			wantReset: true,
		},
		{
			name:     "fallback with another name is refused",
			fallback: other,
		},
		{
			name: "none set skips",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			got := resolveTestDatabase(test.primary, test.fallback, test.reset)
			if got.URL != test.wantURL {
				t.Fatalf("URL = %q, want %q", got.URL, test.wantURL)
			}
			if got.AllowReset != test.wantReset {
				t.Fatalf("AllowReset = %t, want %t", got.AllowReset, test.wantReset)
			}
			if got.RequireSuffix != test.wantSuffixReq {
				t.Fatalf("RequireSuffix = %t, want %t", got.RequireSuffix, test.wantSuffixReq)
			}
		})
	}
}

func TestResolveTestDatabaseExplicitVariableNeedsResetGate(t *testing.T) {
	const primary = "postgres://postgres:postgres@localhost:5432/fryto_test?sslmode=disable"
	got := resolveTestDatabase(primary, "", "")
	if got.URL != primary || got.AllowReset {
		t.Fatalf("resolveTestDatabase() = %+v, want the URL with the reset gate closed", got)
	}
}
