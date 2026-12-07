package staff_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/staff"
	"github.com/manovaspace/falak/apps/api/internal/platform/iamaudit"
)

const testRetryReason = "Retry after the DNS fix"

// stubDomains stands in for the Vercel client. The tests set its answers
// between requests; app.Test runs each request synchronously.
type stubDomains struct {
	ensureErr   error
	attached    bool
	attachedErr error
	ensureCalls int
	hosts       []string
}

func (s *stubDomains) EnsureTenantDomain(_ context.Context, host string) error {
	s.ensureCalls++
	s.hosts = append(s.hosts, host)
	return s.ensureErr
}

func (s *stubDomains) TenantDomainAttached(_ context.Context, _ string) (bool, error) {
	return s.attached, s.attachedErr
}

func domainOf(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	domain, ok := out["domain"].(map[string]any)
	if !ok {
		t.Fatalf("response has no domain object: %v", out)
	}
	return domain
}

func TestCreateTenantRegistersDomain(t *testing.T) {
	stub := &stubDomains{}
	h := newTenantHarnessWith(t, testTemplate, stub)
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg, testInviteToken)
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusCreated {
		t.Fatalf("status %d body %v", status, out)
	}
	domain := domainOf(t, out)
	if domain["status"] != "registered" || domain["host"] != "acme.falak.example.test" {
		t.Fatalf("domain = %v", domain)
	}
	if _, has := domain["error_code"]; has {
		t.Fatalf("registered domain carries error_code: %v", domain)
	}
}

func TestCreateTenantDomainFailureIsCreatedAndFailed(t *testing.T) {
	stub := &stubDomains{ensureErr: &staff.DomainError{Code: "vercel_request_failed", Detail: "secret-vercel-body"}}
	h := newTenantHarnessWith(t, testTemplate, stub)
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg, testInviteToken)
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusCreated {
		t.Fatalf("status %d body %v; a domain failure must not fail the creation", status, out)
	}
	domain := domainOf(t, out)
	if domain["status"] != "failed" || domain["error_code"] != "vercel_request_failed" {
		t.Fatalf("domain = %v", domain)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), "secret-vercel-body") {
		t.Fatalf("provider detail leaked into the response: %s", raw)
	}
}

func TestCreateTenantWithoutVercelIsSkipped(t *testing.T) {
	h := newTenantHarnessWith(t, testTemplate, nil)
	newOrg := uuid.New().String()
	h.gateway.respond = func(call gatewayCall) (int, any) {
		return http.StatusCreated, createdPhoneAnswer(newOrg, testInviteToken)
	}
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants", createBody(nil))
	if status != http.StatusCreated {
		t.Fatalf("status %d body %v", status, out)
	}
	if domain := domainOf(t, out); domain["status"] != "skipped" {
		t.Fatalf("domain = %v", domain)
	}
}

func TestRetryTenantDomainRecoversAndIsIdempotent(t *testing.T) {
	stub := &stubDomains{ensureErr: &staff.DomainError{Code: "vercel_request_failed", Detail: "down"}}
	h := newTenantHarnessWith(t, testTemplate, stub)
	path := "/api/v1/staff/tenants/" + h.orgID.String() + "/domain"
	body := map[string]any{"reason": testRetryReason}

	status, _, out := h.do(t, http.MethodPost, path, body)
	if status != http.StatusOK || domainOf(t, out)["status"] != "failed" {
		t.Fatalf("first retry while Vercel is down: %d %v", status, out)
	}

	stub.ensureErr = nil
	status, _, out = h.do(t, http.MethodPost, path, body)
	if status != http.StatusOK || domainOf(t, out)["status"] != "registered" {
		t.Fatalf("retry after recovery: %d %v", status, out)
	}
	if domainOf(t, out)["host"] != "existing.falak.example.test" {
		t.Fatalf("retry host = %v", domainOf(t, out)["host"])
	}

	status, _, out = h.do(t, http.MethodPost, path, body)
	if status != http.StatusOK || domainOf(t, out)["status"] != "registered" {
		t.Fatalf("second retry: %d %v", status, out)
	}

	if len(h.tenants.audits) != 3 {
		t.Fatalf("expected one audit row per retry, got %d", len(h.tenants.audits))
	}
	for _, entry := range h.tenants.audits {
		if entry.Action != iamaudit.ActionStaffTenantDomainRetry || entry.ActorSubject != "staff:console-admin" || entry.Reason != testRetryReason {
			t.Fatalf("audit entry = %+v", entry)
		}
		if entry.TargetID != h.orgID.String() {
			t.Fatalf("audit target = %s", entry.TargetID)
		}
	}
}

func TestRetryTenantDomainRequiresReason(t *testing.T) {
	stub := &stubDomains{}
	h := newTenantHarnessWith(t, testTemplate, stub)
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+h.orgID.String()+"/domain", map[string]any{"reason": "no"})
	if status != http.StatusBadRequest || out["error"] != "reason_required" {
		t.Fatalf("status %d body %v", status, out)
	}
	if stub.ensureCalls != 0 {
		t.Fatalf("Vercel was called without a reason")
	}
}

func TestRetryTenantDomainUnknownTenant(t *testing.T) {
	stub := &stubDomains{}
	h := newTenantHarnessWith(t, testTemplate, stub)
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+uuid.New().String()+"/domain", map[string]any{"reason": testRetryReason})
	if status != http.StatusNotFound || out["error"] != "tenant_not_found" {
		t.Fatalf("status %d body %v", status, out)
	}
	if stub.ensureCalls != 0 {
		t.Fatalf("Vercel was called for an unknown tenant")
	}
}

func TestRetryTenantDomainAuditFailureIsIncomplete(t *testing.T) {
	stub := &stubDomains{}
	h := newTenantHarnessWith(t, testTemplate, stub)
	h.tenants.auditErr = errors.New("audit table unavailable")
	status, _, out := h.do(t, http.MethodPost, "/api/v1/staff/tenants/"+h.orgID.String()+"/domain", map[string]any{"reason": testRetryReason})
	if status != http.StatusBadGateway || out["error"] != "tenant_provision_incomplete" {
		t.Fatalf("status %d body %v", status, out)
	}
}

func TestTenantDetailDomainStatus(t *testing.T) {
	cases := []struct {
		name   string
		stub   *stubDomains
		status string
		code   string
	}{
		{name: "attached", stub: &stubDomains{attached: true}, status: "registered"},
		{name: "not attached", stub: &stubDomains{}, status: "failed", code: "not_registered"},
		{name: "vercel read fails", stub: &stubDomains{attachedErr: &staff.DomainError{Code: "vercel_request_failed", Detail: "x"}}, status: "failed", code: "vercel_request_failed"},
	}
	for _, tc := range cases {
		h := newTenantHarnessWith(t, testTemplate, tc.stub)
		status, _, out := h.do(t, http.MethodGet, "/api/v1/staff/tenants/"+h.orgID.String(), nil)
		if status != http.StatusOK {
			t.Fatalf("%s: status %d body %v", tc.name, status, out)
		}
		domain, ok := out["domain"].(map[string]any)
		if !ok || domain["status"] != tc.status || domain["error_code"] != nilIfEmpty(tc.code) {
			t.Fatalf("%s: domain = %v", tc.name, out["domain"])
		}
	}

	h := newTenantHarnessWith(t, testTemplate, nil)
	_, _, out := h.do(t, http.MethodGet, "/api/v1/staff/tenants/"+h.orgID.String(), nil)
	if domain, _ := out["domain"].(map[string]any); domain["status"] != "skipped" {
		t.Fatalf("unconfigured: domain = %v", out["domain"])
	}
}

// nilIfEmpty turns an empty expected code into nil, the value JSON gives an absent field.
func nilIfEmpty(code string) any {
	if code == "" {
		return nil
	}
	return code
}
