package apierr

import (
	"errors"
	"regexp"
	"slices"
	"testing"
)

var codePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*[a-z0-9]$`)

func TestAllIsSortedUniqueAndValid(t *testing.T) {
	codes := All()
	if !slices.IsSorted(codes) {
		t.Fatalf("All() is not sorted: %v", codes)
	}
	seen := make(map[Code]bool, len(codes))
	for _, code := range codes {
		if seen[code] {
			t.Fatalf("All() has duplicate %q", code)
		}
		seen[code] = true
		if !codePattern.MatchString(string(code)) {
			t.Fatalf("code %q does not match %s", code, codePattern)
		}
		if code == "API_ERROR" {
			t.Fatalf("All() contains the retired code API_ERROR")
		}
	}
}

func TestAllReturnsNewSlice(t *testing.T) {
	codes := All()
	if len(codes) == 0 {
		t.Fatal("All() is empty")
	}
	codes[0] = "mutated"
	if All()[0] == "mutated" {
		t.Fatal("All() shares its backing array with the catalog")
	}
}

func TestFromStatus(t *testing.T) {
	tests := []struct {
		status int
		want   Code
	}{
		{400, InvalidRequest},
		{401, AuthenticationRequired},
		{403, Forbidden},
		{404, NotFound},
		{405, MethodNotAllowed},
		{409, Conflict},
		{410, Gone},
		{413, PayloadTooLarge},
		{415, UnsupportedMediaType},
		{422, InvalidRequest},
		{429, RateLimited},
		{500, InternalError},
		{502, UpstreamUnavailable},
		{503, ServiceUnavailable},
		{504, UpstreamUnavailable},
		{418, RequestFailed},
	}
	for _, tt := range tests {
		if got := FromStatus(tt.status); got != tt.want {
			t.Fatalf("FromStatus(%d) = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestNewReturnsFailure(t *testing.T) {
	err := New(409, Conflict, "x")
	var failure *Failure
	if !errors.As(err, &failure) {
		t.Fatalf("New returned %T, want *Failure", err)
	}
	if failure.Status != 409 || failure.Code != Conflict || failure.Message != "x" {
		t.Fatalf("failure = %+v", failure)
	}
	if err.Error() != "x" {
		t.Fatalf("Error() = %q, want x", err.Error())
	}
}
