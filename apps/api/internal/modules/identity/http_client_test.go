package identity

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const clientTestToken = "test-internal-value"

var clientTestOrg = uuid.MustParse("6f1c2f60-34d7-4a4e-9b3d-5c4a3f2b1d10")

func clientOrgContext() context.Context {
	return tenancy.WithOrg(context.Background(), clientTestOrg)
}

func TestHTTPClientReadsAndWrites(t *testing.T) {
	var seenMu sync.Mutex
	var seen []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenMu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		seenMu.Unlock()
		if got := r.Header.Get("Authorization"); got != "Bearer "+clientTestToken {
			t.Errorf("Authorization = %q", got)
		}
		if got := r.Header.Get(OrgIDHeader); got != clientTestOrg.String() {
			t.Errorf("%s = %q, want %q", OrgIDHeader, got, clientTestOrg)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/internal/identity/v1/roles":
			_, _ = w.Write([]byte(`{"subject":"orbit-1","roles":["admin","staff"]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/internal/identity/v1/display-name":
			_, _ = w.Write([]byte(`{"subject":"orbit-1","display_name":"Sara"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/internal/identity/v1/display-names":
			var request struct {
				Subjects []string `json:"subjects"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Errorf("decode display-names body: %v", err)
			}
			names := make(map[string]string, len(request.Subjects))
			for _, subject := range request.Subjects {
				names[subject] = strings.ToUpper(subject)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"names": names})
		case r.Method == http.MethodGet && r.URL.Path == "/internal/identity/v1/subjects":
			_, _ = w.Write([]byte(`{"subjects":["orbit-1"]}`))
		case r.Method == http.MethodPut && r.URL.Path == "/internal/identity/v1/display-name":
			_, _ = w.Write([]byte(`{"subject":"orbit-2","display_name":"Reza"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	ctx := clientOrgContext()

	roles, err := client.Roles(ctx, "orbit-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 2 || string(roles[0]) != "admin" || string(roles[1]) != "staff" {
		t.Fatalf("roles = %v", roles)
	}

	name, err := client.DisplayName(ctx, "orbit-1")
	if err != nil || name != "Sara" {
		t.Fatalf("display name = %q, err = %v", name, err)
	}

	names, err := client.DisplayNames(ctx, []string{"orbit-1", "orbit-2", "orbit-1", ""})
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != 2 || names["orbit-1"] != "ORBIT-1" || names["orbit-2"] != "ORBIT-2" {
		t.Fatalf("display names = %v", names)
	}

	subjects, err := client.SubjectsMatching(ctx, "%Sa%")
	if err != nil {
		t.Fatal(err)
	}
	if len(subjects) != 1 || subjects[0] != "orbit-1" {
		t.Fatalf("subjects = %v", subjects)
	}

	if err := client.SetDisplayName(ctx, "orbit-2", "Reza"); err != nil {
		t.Fatal(err)
	}

	seenMu.Lock()
	defer seenMu.Unlock()
	if len(seen) != 5 {
		t.Fatalf("requests = %v", seen)
	}
	if !strings.Contains(seen[4], "subject=orbit-2") {
		t.Fatalf("rename request = %q", seen[4])
	}
}

func TestHTTPClientMapsStatusesToSentinels(t *testing.T) {
	cases := []struct {
		name   string
		status int
		want   error
	}{
		{name: "unauthorized", status: http.StatusUnauthorized, want: ErrUnauthorized},
		{name: "forbidden", status: http.StatusForbidden, want: ErrUnauthorized},
		{name: "not found", status: http.StatusNotFound, want: ErrNotFound},
		{name: "invalid", status: http.StatusBadRequest, want: ErrRejected},
		{name: "server", status: http.StatusInternalServerError, want: ErrUnavailable},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(`{"statusCode":500,"error":"API_ERROR","message":"nope"}`))
			}))
			defer server.Close()
			client := NewHTTPClient(server.URL, clientTestToken, server.Client())
			client.Retries = 0
			_, err := client.Roles(clientOrgContext(), "orbit-1")
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestHTTPClientRetriesIdempotentReads(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&attempts, 1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"subject":"orbit-1","roles":[]}`))
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	client.RetryDelay = time.Millisecond
	roles, err := client.Roles(clientOrgContext(), "orbit-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(roles) != 0 {
		t.Fatalf("roles = %v", roles)
	}
	if got := atomic.LoadInt32(&attempts); got != 2 {
		t.Fatalf("attempts = %d, want 2", got)
	}
}

func TestHTTPClientBoundsRetries(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	client.RetryDelay = time.Millisecond
	if _, err := client.Roles(clientOrgContext(), "orbit-1"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
	if got := atomic.LoadInt32(&attempts); got != 3 {
		t.Fatalf("attempts = %d, want 3", got)
	}
}

func TestHTTPClientDoesNotRetryWrites(t *testing.T) {
	var attempts int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&attempts, 1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	client.RetryDelay = time.Millisecond
	if err := client.SetDisplayName(clientOrgContext(), "orbit-1", "Sara"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
	if got := atomic.LoadInt32(&attempts); got != 1 {
		t.Fatalf("attempts = %d, want 1", got)
	}
}

func TestHTTPClientRequiresOrganization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("request sent without an organization")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	if _, err := client.Roles(context.Background(), "orbit-1"); !errors.Is(err, tenancy.ErrOrgRequired) {
		t.Fatalf("error = %v, want ErrOrgRequired", err)
	}
}

func TestHTTPClientHonoursContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"roles":[]}`))
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	ctx, cancel := context.WithCancel(clientOrgContext())
	cancel()
	if _, err := client.Roles(ctx, "orbit-1"); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want ErrUnavailable", err)
	}
}

func TestHTTPClientCheckUsesInternalEndpointAndOrgHeader(t *testing.T) {
	var seenMethod, seenPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenMethod, seenPath = r.Method, r.URL.Path
		if got := r.Header.Get(OrgIDHeader); got != clientTestOrg.String() {
			t.Errorf("%s = %q, want %q", OrgIDHeader, got, clientTestOrg)
		}
		var request struct {
			Subject    string `json:"subject"`
			Permission string `json:"permission"`
			Scopes     []struct {
				Type string `json:"type"`
				ID   string `json:"id"`
			} `json:"scopes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode check body: %v", err)
		}
		if request.Subject != "orbit-1" || request.Permission != "inventory.write" {
			t.Errorf("check body = %+v", request)
		}
		if len(request.Scopes) != 1 || request.Scopes[0].Type != "location" || request.Scopes[0].ID != "location-1" {
			t.Errorf("check scopes = %+v", request.Scopes)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"allowed":true,"reason":"granted"}`))
	}))
	defer server.Close()

	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	decision, err := client.Check(clientOrgContext(), authorization.Principal{Subject: "orbit-1", OrgID: clientTestOrg.String()}, PermInventoryWrite, authorization.Resource{
		OrgID:  clientTestOrg.String(),
		Scopes: []authorization.Scope{{Type: "location", ID: "location-1"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allowed || decision.Reason != "granted" {
		t.Fatalf("decision = %+v", decision)
	}
	if seenMethod != http.MethodPost || seenPath != "/internal/identity/v1/check" {
		t.Fatalf("request = %s %s", seenMethod, seenPath)
	}
}

func TestHTTPClientCheckRejectsAnotherOrganization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("request sent for a mismatched organization")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()
	client := NewHTTPClient(server.URL, clientTestToken, server.Client())
	decision, err := client.Check(clientOrgContext(), authorization.Principal{Subject: "orbit-1", OrgID: uuid.NewString()}, PermInventoryWrite, authorization.Resource{OrgID: uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed || decision.Reason != "org_mismatch" {
		t.Fatalf("decision = %+v", decision)
	}
}

func TestHTTPClientCapabilityManifest(t *testing.T) {
	t.Run("posts enabled and switchable modules and normalizes nil collections", func(t *testing.T) {
		var attempts int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := atomic.AddInt32(&attempts, 1); got == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if r.Method != http.MethodPost || r.URL.Path != "/internal/identity/v1/capabilities" {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			}
			if got := r.Header.Get(OrgIDHeader); got != clientTestOrg.String() {
				t.Errorf("%s = %q, want %q", OrgIDHeader, got, clientTestOrg)
			}
			var req struct {
				Subject           string   `json:"subject"`
				Modules           []string `json:"modules"`
				SwitchableModules []string `json:"switchable_modules"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if req.Subject != "orbit-1" {
				t.Errorf("subject = %q, want orbit-1", req.Subject)
			}
			if len(req.Modules) != 2 || req.Modules[0] != "finance" || req.Modules[1] != "inventory" {
				t.Errorf("modules = %#v", req.Modules)
			}
			if len(req.SwitchableModules) != 2 || req.SwitchableModules[0] != "inventory" {
				t.Errorf("switchable_modules = %#v", req.SwitchableModules)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"org_id":"` + clientTestOrg.String() + `","version":"c-1234","modules":null,"permissions":null,"fields":null}`))
		}))
		defer server.Close()

		client := NewHTTPClient(server.URL, clientTestToken, server.Client())
		client.RetryDelay = time.Millisecond
		manifest, err := client.CapabilityManifest(
			clientOrgContext(),
			authorization.Principal{Subject: "orbit-1", OrgID: clientTestOrg.String()},
			[]string{"finance", "inventory"},
			[]string{"inventory", "finance"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if got := atomic.LoadInt32(&attempts); got != 2 {
			t.Fatalf("attempts = %d, want 2", got)
		}
		if manifest.OrgID != clientTestOrg.String() || manifest.Version != "c-1234" {
			t.Fatalf("manifest = %+v", manifest)
		}
		if manifest.Modules == nil || manifest.Permissions == nil || manifest.Fields == nil {
			t.Fatalf("expected non-nil initialized slices/maps, got %+v", manifest)
		}
	})

	t.Run("rejects mismatched organization without calling server", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			t.Error("request sent for mismatched organization")
			w.WriteHeader(http.StatusInternalServerError)
		}))
		defer server.Close()

		client := NewHTTPClient(server.URL, clientTestToken, server.Client())
		manifest, err := client.CapabilityManifest(
			clientOrgContext(),
			authorization.Principal{Subject: "orbit-1", OrgID: uuid.NewString()},
			[]string{"inventory"},
			[]string{"inventory"},
		)
		if err != nil {
			t.Fatal(err)
		}
		if manifest.OrgID != clientTestOrg.String() || manifest.Version == "" || len(manifest.Permissions) != 0 {
			t.Fatalf("manifest = %+v", manifest)
		}
	})

	t.Run("requires organization in context", func(t *testing.T) {
		client := NewHTTPClient("http://127.0.0.1:1", clientTestToken, nil)
		_, err := client.CapabilityManifest(context.Background(), authorization.Principal{Subject: "orbit-1"}, nil, nil)
		if !errors.Is(err, tenancy.ErrOrgRequired) {
			t.Fatalf("error = %v, want ErrOrgRequired", err)
		}
	})
}
