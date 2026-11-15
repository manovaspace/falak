package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

// RequireOrg applies orbit-auth's tenancy.RequireOrg after a token has been
// verified. It puts the resolved organization in the Fiber request context so
// database transactions opened by the handler can set app.org_id.
//
// It returns the middleware's rejection as a Fiber error: 403 org_required
// when a verified token has no org and no fallback is configured, and 401
// invalid_org for a malformed claim.
func RequireOrg(c fiber.Ctx, claims orbittoken.AccessClaims, opts ...tenancy.Option) error {
	var (
		ran   bool
		orgID uuid.UUID
	)
	handler := tenancy.RequireOrg(func(*http.Request) (orbittoken.AccessClaims, bool) {
		return claims, true
	}, opts...)(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		orgID, ran = tenancy.OrgFrom(r.Context())
	}))

	request, err := http.NewRequestWithContext(c.Context(), http.MethodGet, "http://falak.internal/", nil)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to resolve organization")
	}
	recorder := &orgResponse{status: http.StatusInternalServerError}
	handler.ServeHTTP(recorder, request)
	if !ran {
		message := recorder.code
		if message == "" {
			message = "org_required"
		}
		return apierr.New(recorder.status, orgFailureCode(recorder.status, message), message)
	}
	c.SetContext(tenancy.WithOrg(c.Context(), orgID))
	return nil
}

// orgResponse records only the status and error code tenancy.RequireOrg writes.
type orgResponse struct {
	status int
	code   string
}

func (r *orgResponse) Header() http.Header { return http.Header{} }

func (r *orgResponse) WriteHeader(status int) { r.status = status }

func (r *orgResponse) Write(body []byte) (int, error) {
	var envelope struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(body, &envelope) == nil {
		r.code = envelope.Error
	}
	return len(body), nil
}

// orgFailureCode returns the stable code for a refusal tenancy.RequireOrg wrote.
// Its envelope error field is the message, so the two known values map to their
// own codes; anything else keeps the generic code for the status.
func orgFailureCode(status int, message string) apierr.Code {
	switch message {
	case "org_required":
		return apierr.OrgRequired
	case "invalid_org":
		return apierr.InvalidOrg
	}
	return apierr.FromStatus(status)
}
