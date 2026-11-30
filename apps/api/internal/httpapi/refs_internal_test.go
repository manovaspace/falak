package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/authorization/memstore"
)

func newRefsInternalTestApp(t *testing.T, orgID string, token string, describer refs.Describer, withAuthorizer bool) *fiber.App {
	t.Helper()
	var authz authorization.Authorizer
	if withAuthorizer {
		catalog, err := identity.NewCatalog()
		if err != nil {
			t.Fatal(err)
		}
		store := memstore.New()
		store.SetRoles(orgID, identity.SystemRoles())
		store.SetAssignments(orgID, "admin-1", []authorization.Assignment{
			{OrgID: orgID, Subject: "admin-1", RoleKey: string(identity.RoleAdmin)},
		})
		store.SetAssignments(orgID, "staff-1", []authorization.Assignment{
			{OrgID: orgID, Subject: "staff-1", RoleKey: string(identity.RoleStaff)},
		})
		authz = authorization.NewRBAC(catalog, store)
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	httpapi.RegisterRefsInternal(app, httpapi.RouteDependencies{
		IdentityInternalToken: token,
		InternalDescriber:     describer,
		Authenticator: identity.Authenticator{
			Authorizer: authz,
		},
	})
	return app
}

func sendRefsInternalRequest(t *testing.T, app *fiber.App, token, orgID, subject, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, refs.InternalDescribePath, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if orgID != "" {
		req.Header.Set(refs.OrgIDHeader, orgID)
	}
	if subject != "" {
		req.Header.Set(refs.CallerSubjectHeader, subject)
	}
	req.Header.Set("Content-Type", fiber.MIMEApplicationJSON)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestRefsInternalAuthAndValidation(t *testing.T) {
	orgID := uuid.NewString()
	const token = "refs-internal-secret"
	app := newRefsInternalTestApp(t, orgID, token, nil, true)

	for name, tok := range map[string]string{"missing": "", "wrong": "wrong-token"} {
		t.Run("token_"+name, func(t *testing.T) {
			resp := sendRefsInternalRequest(t, app, tok, orgID, "admin-1", `{"refs":[]}`)
			defer func() { _ = resp.Body.Close() }()
			if resp.StatusCode != fiber.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", resp.StatusCode)
			}
		})
	}

	t.Run("missing org header", func(t *testing.T) {
		resp := sendRefsInternalRequest(t, app, token, "", "admin-1", `{"refs":[]}`)
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
		var env middleware.ErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&env); err != nil {
			t.Fatal(err)
		}
		if env.Error != string(apierr.OrgIDRequired) {
			t.Fatalf("error = %q, want %q", env.Error, apierr.OrgIDRequired)
		}
	})

	t.Run("invalid org header", func(t *testing.T) {
		resp := sendRefsInternalRequest(t, app, token, "not-a-uuid", "admin-1", `{"refs":[]}`)
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("invalid ref payload", func(t *testing.T) {
		resp := sendRefsInternalRequest(t, app, token, orgID, "admin-1", `{"refs":[{"module":"","type":"doc","id":"`+uuid.NewString()+`","version":0}]}`)
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != fiber.StatusBadRequest {
			t.Fatalf("status = %d, want 400", resp.StatusCode)
		}
	})

	t.Run("not mounted on public Register", func(t *testing.T) {
		pubApp := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
		httpapi.Register(pubApp, httpapi.RouteDependencies{IdentityInternalToken: token})
		resp := sendRefsInternalRequest(t, pubApp, token, orgID, "admin-1", `{"refs":[]}`)
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != fiber.StatusNotFound {
			t.Fatalf("public Register status = %d, want 404", resp.StatusCode)
		}
	})
}

func TestRefsInternalExecutesWithCallerPrincipal(t *testing.T) {
	orgID := uuid.NewString()
	const token = "refs-internal-secret"
	targetID := uuid.New()

	permissionDescriber := refs.DescriberFunc(func(ctx context.Context, targetRefs []refs.Ref) ([]refs.Summary, error) {
		allowed, err := identity.ContextHasPermission(ctx, identity.PermExpensesRead)
		if err != nil {
			return nil, err
		}
		out := make([]refs.Summary, len(targetRefs))
		for i, ref := range targetRefs {
			if !allowed {
				out[i] = refs.RestrictedSummary(ref)
				continue
			}
			out[i] = refs.Summary{
				Ref:        ref,
				Accessible: true,
				Label:      "Bill 123 · Amin Poultry",
				Status:     "posted",
				Path:       "/finance/expenses/" + ref.ID.String(),
				Amount:     &refs.Money{AmountMinorUnits: "250000", Currency: "IRR"},
			}
		}
		return out, nil
	})

	app := newRefsInternalTestApp(t, orgID, token, permissionDescriber, true)
	body := `{"refs":[{"module":"finance","type":"document","id":"` + targetID.String() + `","version":1}]}`

	// Authorized principal receives full summary + amount.
	adminResp := sendRefsInternalRequest(t, app, token, orgID, "admin-1", body)
	if adminResp.StatusCode != fiber.StatusOK {
		t.Fatalf("admin status = %d, want 200", adminResp.StatusCode)
	}
	var adminOut struct {
		Summaries []refs.Summary `json:"summaries"`
	}
	if err := json.NewDecoder(adminResp.Body).Decode(&adminOut); err != nil {
		t.Fatal(err)
	}
	_ = adminResp.Body.Close()
	if len(adminOut.Summaries) != 1 || !adminOut.Summaries[0].Accessible || adminOut.Summaries[0].Amount == nil || adminOut.Summaries[0].Amount.AmountMinorUnits != "250000" {
		t.Fatalf("admin summaries = %+v", adminOut.Summaries)
	}

	// Staff principal lacks expenses.read -> Accessible: false, Amount: nil, generic label.
	staffResp := sendRefsInternalRequest(t, app, token, orgID, "staff-1", body)
	if staffResp.StatusCode != fiber.StatusOK {
		t.Fatalf("staff status = %d, want 200", staffResp.StatusCode)
	}
	var staffOut struct {
		Summaries []refs.Summary `json:"summaries"`
	}
	if err := json.NewDecoder(staffResp.Body).Decode(&staffOut); err != nil {
		t.Fatal(err)
	}
	_ = staffResp.Body.Close()
	if len(staffOut.Summaries) != 1 || staffOut.Summaries[0].Accessible || staffOut.Summaries[0].Amount != nil || staffOut.Summaries[0].Label != refs.GenericRestrictedLabel {
		t.Fatalf("staff summaries = %+v", staffOut.Summaries)
	}

	// Missing caller subject fails closed without hitting describer.
	noSubjectResp := sendRefsInternalRequest(t, app, token, orgID, "", body)
	if noSubjectResp.StatusCode != fiber.StatusOK {
		t.Fatalf("no-subject status = %d, want 200", noSubjectResp.StatusCode)
	}
	var noSubjectOut struct {
		Summaries []refs.Summary `json:"summaries"`
	}
	if err := json.NewDecoder(noSubjectResp.Body).Decode(&noSubjectOut); err != nil {
		t.Fatal(err)
	}
	_ = noSubjectResp.Body.Close()
	if len(noSubjectOut.Summaries) != 1 || noSubjectOut.Summaries[0].Accessible || noSubjectOut.Summaries[0].Amount != nil {
		t.Fatalf("no-subject summaries = %+v", noSubjectOut.Summaries)
	}

	// Missing Authorizer on handler still fails closed.
	noAuthzApp := newRefsInternalTestApp(t, orgID, token, permissionDescriber, false)
	noAuthzResp := sendRefsInternalRequest(t, noAuthzApp, token, orgID, "admin-1", body)
	defer func() { _ = noAuthzResp.Body.Close() }()
	var noAuthzOut struct {
		Summaries []refs.Summary `json:"summaries"`
	}
	if err := json.NewDecoder(noAuthzResp.Body).Decode(&noAuthzOut); err != nil {
		t.Fatal(err)
	}
	if len(noAuthzOut.Summaries) != 1 || noAuthzOut.Summaries[0].Accessible || noAuthzOut.Summaries[0].Amount != nil {
		t.Fatalf("no-authorizer summaries = %+v", noAuthzOut.Summaries)
	}

	// Error from describer maps to 500.
	errApp := newRefsInternalTestApp(t, orgID, token, refs.DescriberFunc(func(context.Context, []refs.Ref) ([]refs.Summary, error) {
		return nil, errors.New("boom")
	}), true)
	errResp := sendRefsInternalRequest(t, errApp, token, orgID, "admin-1", body)
	defer func() { _ = errResp.Body.Close() }()
	if errResp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("error status = %d, want 500", errResp.StatusCode)
	}
}
