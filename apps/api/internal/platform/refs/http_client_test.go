package refs

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func testOrgContext(orgID uuid.UUID, subject string) context.Context {
	ctx := tenancy.WithOrg(context.Background(), orgID)
	if subject != "" {
		ctx = middleware.WithSubject(ctx, subject)
	}
	return ctx
}

func TestHTTPClientDescribeManyForwardsPrincipalAndSanitizes(t *testing.T) {
	orgID := uuid.New()
	refAllowed := Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 1}
	refDenied := Ref{Module: "finance", Type: "document", ID: uuid.New(), Version: 2}

	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if r.Method != http.MethodPost || r.URL.Path != InternalDescribePath {
			t.Errorf("request = %s %s, want POST %s", r.Method, r.URL.Path, InternalDescribePath)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get(OrgIDHeader); got != orgID.String() {
			t.Errorf("%s = %q, want %q", OrgIDHeader, got, orgID.String())
		}
		if got := r.Header.Get(CallerSubjectHeader); got != "user-1" {
			t.Errorf("%s = %q, want user-1", CallerSubjectHeader, got)
		}
		var req struct {
			Refs []Ref `json:"refs"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if len(req.Refs) != 2 {
			t.Fatalf("len(refs) = %d, want 2", len(req.Refs))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"summaries": []Summary{
				{
					Ref:        req.Refs[0],
					Accessible: true,
					Label:      "Bill 123 · Amin Poultry",
					Status:     "posted",
					Path:       "/finance/expenses/" + req.Refs[0].ID.String(),
					Amount:     &Money{AmountMinorUnits: "250000", Currency: "IRR"},
				},
				{
					Ref:        req.Refs[1],
					Accessible: false,
					Label:      "",
					Status:     "posted",
					Path:       "/leaked",
					Amount:     &Money{AmountMinorUnits: "999", Currency: "IRR"},
				},
			},
		})
	}))
	defer server.Close()

	client := NewHTTPClient(server.URL, "test-token", server.Client())
	got, err := client.DescribeMany(testOrgContext(orgID, "user-1"), []Ref{refAllowed, refDenied})
	if err != nil {
		t.Fatalf("DescribeMany: %v", err)
	}
	if atomic.LoadInt32(&calls) != 1 {
		t.Fatalf("HTTP calls = %d, want 1", calls)
	}
	if len(got) != 2 {
		t.Fatalf("len(summaries) = %d, want 2", len(got))
	}
	if !got[0].Accessible || got[0].Label != "Bill 123 · Amin Poultry" || got[0].Amount == nil || got[0].Amount.AmountMinorUnits != "250000" {
		t.Fatalf("got[0] = %+v", got[0])
	}
	if got[1].Accessible || got[1].Amount != nil || got[1].Path != "" || got[1].Status != "" || got[1].Label != GenericRestrictedLabel {
		t.Fatalf("got[1] not sanitized = %+v", got[1])
	}
}

func TestHTTPClientEmptyAndValidationShortCircuit(t *testing.T) {
	var calls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewHTTPClient(server.URL, "test-token", server.Client())
	got, err := client.DescribeMany(context.Background(), nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("empty DescribeMany = (%+v, %v)", got, err)
	}
	if _, err := client.DescribeMany(context.Background(), []Ref{{Module: "", Type: "doc", ID: uuid.New()}}); !errors.Is(err, ErrInvalidRef) {
		t.Fatalf("invalid ref err = %v, want ErrInvalidRef", err)
	}
	if _, err := client.DescribeMany(context.Background(), []Ref{{Module: "finance", Type: "doc", ID: uuid.New()}}); !errors.Is(err, tenancy.ErrOrgRequired) {
		t.Fatalf("missing org err = %v, want ErrOrgRequired", err)
	}
	if atomic.LoadInt32(&calls) != 0 {
		t.Fatalf("HTTP calls = %d, want 0", calls)
	}
}

func TestHTTPClientRetriesAndMapsErrors(t *testing.T) {
	orgID := uuid.New()
	ref := Ref{Module: "inventory", Type: "receive_batch", ID: uuid.New(), Version: 0}

	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&attempts, 1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"summaries": []Summary{RestrictedSummary(ref)},
		})
	}))
	defer server.Close()

	client := NewHTTPClient(server.URL, "test-token", server.Client())
	client.RetryDelay = time.Millisecond
	got, err := client.DescribeMany(testOrgContext(orgID, "user-1"), []Ref{ref})
	if err != nil || len(got) != 1 || got[0].Accessible {
		t.Fatalf("retried DescribeMany = (%+v, %v)", got, err)
	}
	if atomic.LoadInt32(&attempts) != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}

	for _, tc := range []struct {
		status int
		want   error
	}{
		{http.StatusUnauthorized, ErrUnauthorized},
		{http.StatusForbidden, ErrUnauthorized},
		{http.StatusNotFound, ErrNotFound},
		{http.StatusBadRequest, ErrRejected},
		{http.StatusInternalServerError, ErrUnavailable},
	} {
		errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(tc.status)
		}))
		c := NewHTTPClient(errServer.URL, "test-token", errServer.Client())
		c.Retries = 0
		_, err := c.DescribeMany(testOrgContext(orgID, "user-1"), []Ref{ref})
		errServer.Close()
		if !errors.Is(err, tc.want) {
			t.Fatalf("status %d -> err %v, want %v", tc.status, err, tc.want)
		}
	}
}
