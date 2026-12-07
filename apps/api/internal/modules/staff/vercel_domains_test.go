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
)

type recordingDomainProvisioner struct {
	hosts       []string
	err         error
	attached    bool
	attachedErr error
}

func (r *recordingDomainProvisioner) EnsureTenantDomain(_ context.Context, host string) error {
	r.hosts = append(r.hosts, host)
	return r.err
}

func (r *recordingDomainProvisioner) TenantDomainAttached(_ context.Context, _ string) (bool, error) {
	return r.attached, r.attachedErr
}

func TestVercelDomainClient_AddSuccess(t *testing.T) {
	t.Parallel()
	for _, status := range []int{http.StatusOK, http.StatusCreated} {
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

// A 409 is success only when the domain is already on this project. The GET
// after it decides which of the two it is.
func TestVercelDomainClient_ConflictChecksAttachment(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		getStatus int
		wantCode  string
	}{
		{name: "already attached", getStatus: http.StatusOK},
		{name: "owned by another project", getStatus: http.StatusNotFound, wantCode: domainErrConflict},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				w.WriteHeader(http.StatusConflict)
				return
			}
			if r.Method != http.MethodGet || r.URL.Path != "/v9/projects/prj_123/domains/acme.falak.demo.manova.space" {
				t.Fatalf("unexpected %s %s", r.Method, r.URL.Path)
			}
			w.WriteHeader(tc.getStatus)
		}))
		client := VercelDomainClient{Token: "tok", ProjectID: "prj_123", BaseURL: srv.URL, Client: srv.Client()}
		err := client.EnsureTenantDomain(context.Background(), "acme.falak.demo.manova.space")
		srv.Close()
		if tc.wantCode == "" {
			if err != nil {
				t.Fatalf("%s: unexpected error %v", tc.name, err)
			}
			continue
		}
		var domainErr *DomainError
		if !errors.As(err, &domainErr) || domainErr.Code != tc.wantCode {
			t.Fatalf("%s: got %v, want code %s", tc.name, err, tc.wantCode)
		}
	}
}

func TestVercelDomainClient_ErrorStatusCode(t *testing.T) {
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
	var domainErr *DomainError
	if !errors.As(err, &domainErr) || domainErr.Code != domainErrRequestFailed {
		t.Fatalf("expected vercel_request_failed, got %v", err)
	}
	if !strings.Contains(domainErr.Detail, "status 400") {
		t.Fatalf("detail %q does not carry the status", domainErr.Detail)
	}
}

func TestVercelDomainClient_TenantDomainAttached(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		status  int
		want    bool
		wantErr bool
	}{
		{name: "attached", status: http.StatusOK, want: true},
		{name: "not attached", status: http.StatusNotFound, want: false},
		{name: "vercel fails", status: http.StatusInternalServerError, wantErr: true},
	}
	for _, tc := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				t.Fatalf("unexpected method %s", r.Method)
			}
			if r.URL.Path != "/v9/projects/prj_123/domains/acme.falak.demo.manova.space" {
				t.Fatalf("unexpected path %s", r.URL.Path)
			}
			if r.URL.Query().Get("teamId") != "team_abc" {
				t.Fatalf("unexpected teamId %q", r.URL.Query().Get("teamId"))
			}
			if r.Header.Get("Authorization") != "Bearer tok_secret" {
				t.Fatalf("unexpected auth header %q", r.Header.Get("Authorization"))
			}
			w.WriteHeader(tc.status)
		}))
		client := VercelDomainClient{Token: "tok_secret", ProjectID: "prj_123", TeamID: "team_abc", BaseURL: srv.URL, Client: srv.Client()}
		got, err := client.TenantDomainAttached(context.Background(), "acme.falak.demo.manova.space")
		srv.Close()
		if tc.wantErr {
			var domainErr *DomainError
			if !errors.As(err, &domainErr) || domainErr.Code != domainErrRequestFailed {
				t.Fatalf("%s: got %v, want vercel_request_failed", tc.name, err)
			}
			continue
		}
		if err != nil || got != tc.want {
			t.Fatalf("%s: got (%v, %v), want (%v, nil)", tc.name, got, err, tc.want)
		}
	}
}

func TestEnsureTenantDomain_ResolvesHostAndReturnsFailure(t *testing.T) {
	t.Parallel()
	rec := &recordingDomainProvisioner{err: &DomainError{Code: domainErrRequestFailed, Detail: "vercel unavailable"}}
	h := Handler{
		TenantURLTemplate: "https://{slug}.falak.demo.manova.space",
		Domains:           rec,
	}
	status, err := h.ensureTenantDomain(context.Background(), "acme")
	want := []string{"acme.falak.demo.manova.space"}
	if !reflect.DeepEqual(rec.hosts, want) {
		t.Fatalf("got hosts %v, want %v", rec.hosts, want)
	}
	if err == nil {
		t.Fatal("expected the registration error")
	}
	if status.Status != domainFailed || status.ErrorCode != domainErrRequestFailed || status.Host != want[0] {
		t.Fatalf("status = %+v", status)
	}
}

func TestEnsureTenantDomain_SkipsLocalhostAndUnconfigured(t *testing.T) {
	t.Parallel()
	rec := &recordingDomainProvisioner{}
	local := Handler{TenantURLTemplate: "http://localhost:10102/{slug}", Domains: rec}
	status, err := local.ensureTenantDomain(context.Background(), "acme")
	if err != nil || status.Status != domainSkipped || len(rec.hosts) != 0 {
		t.Fatalf("localhost: status %+v err %v hosts %v", status, err, rec.hosts)
	}
	unconfigured := Handler{TenantURLTemplate: "https://{slug}.falak.demo.manova.space"}
	status, err = unconfigured.ensureTenantDomain(context.Background(), "acme")
	if err != nil || status.Status != domainSkipped {
		t.Fatalf("unconfigured: status %+v err %v", status, err)
	}
}

func TestDomainErrorCodeDefaultsToRequestFailed(t *testing.T) {
	t.Parallel()
	if got := domainErrorCode(errors.New("boom")); got != domainErrRequestFailed {
		t.Fatalf("plain error mapped to %q", got)
	}
	if got := domainErrorCode(&DomainError{Code: domainErrConflict}); got != domainErrConflict {
		t.Fatalf("conflict mapped to %q", got)
	}
}
