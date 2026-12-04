package people

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// gateVerifier accepts every bearer token and names one subject and organization.
type gateVerifier struct {
	subject string
	org     string
}

func (v gateVerifier) ParseAccessToken(string) (*orbittoken.AccessClaims, error) {
	return &orbittoken.AccessClaims{Subject: v.subject, OrgID: v.org}, nil
}

// gateRoles gives the subject a role; what it may do is decided by gateChecker.
type gateRoles struct{}

func (gateRoles) Roles(context.Context, string) ([]authorization.Role, error) {
	return []authorization.Role{identity.RoleAdmin}, nil
}

// gateChecker holds exactly the permissions it is given, organization-wide.
type gateChecker struct {
	held map[authorization.Permission]bool
}

func (c gateChecker) Check(_ context.Context, _ authorization.Principal, permission authorization.Permission, _ authorization.Resource) (authorization.Decision, error) {
	return authorization.Decision{Allowed: c.held[permission]}, nil
}

func (c gateChecker) AllowedScopes(_ context.Context, _ authorization.Principal, permission authorization.Permission, _ string) (bool, []string, error) {
	return c.held[permission], nil, nil
}

// gateApp mounts the real People routes behind the real permission middleware,
// with a store that records what it was asked to write.
func gateApp(t *testing.T, store Persister, held ...authorization.Permission) *fiber.App {
	t.Helper()
	granted := make(map[authorization.Permission]bool, len(held))
	for _, permission := range held {
		granted[permission] = true
	}
	org := uuid.NewString()
	auth := identity.Authenticator{
		Verifier:    gateVerifier{subject: "caller", org: org},
		Repository:  identity.Repository{Roles: gateRoles{}},
		Authorizer:  gateChecker{held: granted},
		FallbackOrg: uuid.MustParse(org),
	}
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	Handler{Store: store, Auth: auth}.RegisterRoutes(app.Group("/api/v1"))
	return app
}

func gateRequest(t *testing.T, app *fiber.App, method, body string) (int, string) {
	t.Helper()
	request := httptest.NewRequest(method, "/api/v1/people/state", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(data)
}

// TestPeopleStateNeedsPeopleManageAndPayrollRead pins the gate on the whole
// document route. The document holds every employee's base wage, allowances
// and deductions, so people.manage alone must not read or write it (#653).
func TestPeopleStateNeedsPeopleManageAndPayrollRead(t *testing.T) {
	const update = `{"version":1,"state":` + validDoc + `}`
	cases := []struct {
		name string
		held []authorization.Permission
		want int
	}{
		{"people.manage alone", []authorization.Permission{identity.PermPeopleManage}, http.StatusForbidden},
		{"people.payroll.read alone", []authorization.Permission{identity.PermPeoplePayrollRead}, http.StatusForbidden},
		{"neither permission", nil, http.StatusForbidden},
		{"people.manage and people.payroll.read", []authorization.Permission{identity.PermPeopleManage, identity.PermPeoplePayrollRead}, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			readStore := &fakeStore{exists: true, state: State{Version: 1, Data: []byte(validDoc)}}
			status, body := gateRequest(t, gateApp(t, readStore, tc.held...), http.MethodGet, "")
			if status != tc.want {
				t.Fatalf("GET = %d %s, want %d", status, body, tc.want)
			}
			if tc.want != http.StatusOK && (strings.Contains(body, "Ahmad") || strings.Contains(body, "employees")) {
				t.Fatalf("denied GET leaked the document: %s", body)
			}

			writeStore := &fakeStore{exists: true, state: State{Version: 1, Data: []byte(validDoc)}}
			status, body = gateRequest(t, gateApp(t, writeStore, tc.held...), http.MethodPut, update)
			if status != tc.want {
				t.Fatalf("PUT = %d %s, want %d", status, body, tc.want)
			}
			if tc.want != http.StatusOK && writeStore.lastPut.data != "" {
				t.Fatalf("denied PUT reached the store with %q", writeStore.lastPut.data)
			}
			if tc.want == http.StatusOK && writeStore.lastPut.data != validDoc {
				t.Fatalf("allowed PUT did not reach the store: %+v", writeStore.lastPut)
			}
		})
	}
}
