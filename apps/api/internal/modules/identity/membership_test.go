package identity

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// fakeMembership answers from a fixed set of active subjects, or fails with err.
type fakeMembership struct {
	active map[string]bool
	err    error
}

func (f *fakeMembership) ActiveMember(_ fiber.Ctx, _ uuid.UUID, subject string) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	return f.active[subject], nil
}

// membershipProbe mounts a membership port on a route that reports the answer
// for the subject in the path. The port then runs under a real fiber context,
// as it does in a request.
func membershipProbe(port MembershipPort, orgID uuid.UUID) *fiber.App {
	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	app.Get("/probe/:subject", func(c fiber.Ctx) error {
		active, err := port.ActiveMember(c, orgID, c.Params("subject"))
		if err != nil {
			return middleware.RespondFailure(c, err)
		}
		return c.JSON(fiber.Map{"active": active})
	})
	return app
}

// probeMembership asks the probe about one subject with a caller token and
// returns the status and, for a 200, the answer.
func probeMembership(t *testing.T, app *fiber.App, subject string) (int, bool) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/probe/"+subject, nil)
	request.Header.Set("Authorization", "Bearer caller-token")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return response.StatusCode, false
	}
	var body struct {
		Active bool `json:"active"`
	}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, body.Active
}

// TestGatewayMembershipAnswersOnlyActiveMembers reads the Orbit Auth member list
// and reports true only for a subject whose membership is active. It also checks
// that the caller's token goes to the gateway, so Orbit Auth authorizes the read.
func TestGatewayMembershipAnswersOnlyActiveMembers(t *testing.T) {
	orgID := uuid.MustParse("461c9ad2-afef-4f6c-810c-0a828a51c23f")
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusOK, `{"members":[
		{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"active-sub","status":"active","role":"member"},
		{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"suspended-sub","status":"suspended","role":"member"},
		{"org_id":"461c9ad2-afef-4f6c-810c-0a828a51c23f","user_id":"invited-sub","status":"invited","role":"member"}
	]}`)
	port := GatewayMembership{GatewayURL: server.URL, Client: server.Client()}
	app := membershipProbe(port, orgID)

	want := map[string]bool{
		"active-sub":    true,
		"suspended-sub": false,
		"invited-sub":   false,
		"absent-sub":    false,
	}
	for subject, expected := range want {
		status, active := probeMembership(t, app, subject)
		if status != http.StatusOK || active != expected {
			t.Fatalf("ActiveMember(%s) = %v (status %d), want %v", subject, active, status, expected)
		}
	}

	record := gateway.last(t)
	if record.Method != http.MethodGet || record.Path != memberOrgPath+"/members" {
		t.Fatalf("gateway request = %s %s, want GET %s/members", record.Method, record.Path, memberOrgPath)
	}
	if record.Authorization != "Bearer caller-token" {
		t.Fatalf("gateway Authorization = %q, want the caller's token forwarded", record.Authorization)
	}
}

// TestGatewayMembershipGatewayFailureIsUpstream maps an Orbit Auth failure to a
// 502 upstream error, so a grant is refused rather than assumed.
func TestGatewayMembershipGatewayFailureIsUpstream(t *testing.T) {
	orgID := uuid.MustParse("461c9ad2-afef-4f6c-810c-0a828a51c23f")
	gateway, server := newMemberGateway(t)
	gateway.reply("GET "+memberOrgPath+"/members", http.StatusInternalServerError, `{"error":"boom"}`)
	app := membershipProbe(GatewayMembership{GatewayURL: server.URL, Client: server.Client()}, orgID)

	request := httptest.NewRequest(http.MethodGet, "/probe/active-sub", nil)
	request.Header.Set("Authorization", "Bearer caller-token")
	response, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", response.StatusCode)
	}
	var envelope middleware.ErrorResponse
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Error != string(apierr.UpstreamUnavailable) {
		t.Fatalf("code = %q, want %q", envelope.Error, apierr.UpstreamUnavailable)
	}
}

// TestIAMGrantNeedsAnActiveMember grants a role to a subject the membership port
// answers for. A non-member, a membership error and a missing port must each
// refuse the grant and leave no assignment row.
func TestIAMGrantNeedsAnActiveMember(t *testing.T) {
	const body = `{"subject":"target-user","role":"staff"}`
	tests := []struct {
		name    string
		members MembershipPort
		status  int
		code    string
		granted bool
	}{
		{
			name:    "active member is granted",
			members: &fakeMembership{active: map[string]bool{"target-user": true}},
			status:  http.StatusCreated,
			granted: true,
		},
		{
			name:    "subject outside the organization is refused",
			members: &fakeMembership{active: map[string]bool{"admin-user": true}},
			status:  http.StatusBadRequest,
			code:    string(apierr.InvalidSubject),
		},
		{
			name:    "membership lookup failure refuses the grant",
			members: &fakeMembership{err: apierr.New(http.StatusBadGateway, apierr.UpstreamUnavailable, "Orbit Auth is unavailable")},
			status:  http.StatusBadGateway,
			code:    string(apierr.UpstreamUnavailable),
		},
		{
			name:    "missing membership port refuses every grant",
			members: nil,
			status:  http.StatusInternalServerError,
			code:    string(apierr.InternalError),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := iamEscalationFixture()
			before := len(store.assignments)
			app := iamGrantApp(store, "admin-user", RoleAdmin, tt.members)
			request := httptest.NewRequest(http.MethodPost, "/iam/assignments", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			response, err := app.Test(request)
			if err != nil {
				t.Fatal(err)
			}
			if tt.code == "" {
				if response.StatusCode != tt.status {
					t.Fatalf("status = %d, want %d", response.StatusCode, tt.status)
				}
				_ = response.Body.Close()
			} else {
				iamCodeError(t, response, tt.status, tt.code)
			}
			wrote := len(store.assignments) > before
			if wrote != tt.granted {
				t.Fatalf("assignment written = %v, want %v", wrote, tt.granted)
			}
		})
	}
}
