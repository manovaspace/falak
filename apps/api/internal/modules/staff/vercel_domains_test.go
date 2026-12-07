package staff

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type recordingDomainProvisioner struct {
	hosts []string
	err   error
}

func (r *recordingDomainProvisioner) EnsureTenantDomain(_ context.Context, host string) error {
	r.hosts = append(r.hosts, host)
	return r.err
}

func TestVercelDomainClient_SuccessAndConflict(t *testing.T) {
	t.Parallel()
	for _, status := range []int{http.StatusOK, http.StatusCreated, http.StatusConflict} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				t.Fatalf("unexpected method %s", r.Method)
			}
			if r.URL.Path != "/v10/projects/prj_123/domains" {
				t.Fatalf("unexpected path %s", r.URL.Path)
			}
			if r.URL.Query().Get("teamId") != "team_abc" {
				t.Fatalf("unexpected teamId %q", r.URL.Query().Get("teamId"))
			}
			if r.Header.Get("Authorization") != "Bearer tok_secret" {
				t.Fatalf("unexpected auth header %q", r.Header.Get("Authorization"))
			}
			var body struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Name != "acme.falak.demo.manova.space" {
				t.Fatalf("unexpected domain name %q", body.Name)
			}
			w.WriteHeader(status)
		}))
		client := VercelDomainClient{
			Token:     "tok_secret",
			ProjectID: "prj_123",
			TeamID:    "team_abc",
			BaseURL:   srv.URL,
			Client:    srv.Client(),
		}
		err := client.EnsureTenantDomain(context.Background(), "acme.falak.demo.manova.space")
		srv.Close()
		if err != nil {
			t.Fatalf("status %d returned unexpected error: %v", status, err)
		}
	}
}

func TestVercelDomainClient_ErrorStatus(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"bad domain"}`))
	}))
	defer srv.Close()

	client := VercelDomainClient{
		Token:     "tok_secret",
		ProjectID: "prj_123",
		BaseURL:   srv.URL,
		Client:    srv.Client(),
	}
	err := client.EnsureTenantDomain(context.Background(), "bad.falak.demo.manova.space")
	if err == nil || !strings.Contains(err.Error(), "status 400") {
		t.Fatalf("expected status 400 error, got %v", err)
	}
}

func TestEnsureTenantDomain_ResolvesHostAndIgnoresFailure(t *testing.T) {
	t.Parallel()
	rec := &recordingDomainProvisioner{err: errors.New("vercel unavailable")}
	h := Handler{
		TenantURLTemplate: "https://{slug}.falak.demo.manova.space",
		Domains:           rec,
	}
	h.ensureTenantDomain(context.Background(), uuid.New(), "acme")
	want := []string{"acme.falak.demo.manova.space"}
	if !reflect.DeepEqual(rec.hosts, want) {
		t.Fatalf("got hosts %v, want %v", rec.hosts, want)
	}
}

func TestEnsureTenantDomain_SkipsLocalhost(t *testing.T) {
	t.Parallel()
	rec := &recordingDomainProvisioner{}
	h := Handler{
		TenantURLTemplate: "http://localhost:10102/{slug}",
		Domains:           rec,
	}
	h.ensureTenantDomain(context.Background(), uuid.New(), "acme")
	if len(rec.hosts) != 0 {
		t.Fatalf("expected no hosts for localhost, got %v", rec.hosts)
	}
}
