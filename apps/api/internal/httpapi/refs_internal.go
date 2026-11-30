package httpapi

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

const maxInternalDescribeRefs = 1000

// RefsInternalHandler serves POST /internal/refs/describe for split-process
// cross-module reference summaries. It authenticates callers with the shared
// internal bearer token, attaches the caller's organization and principal to
// the context, and delegates to the process's local Describer.
type RefsInternalHandler struct {
	Describer  refs.Describer
	Authorizer authorization.Authorizer
}

// Register mounts POST /internal/refs/describe with internal bearer-token
// authentication.
func (h RefsInternalHandler) Register(app fiber.Router, token string) {
	app.Post(refs.InternalDescribePath, internalTokenMiddleware(token), h.describe)
}

func (h RefsInternalHandler) describe(c fiber.Ctx) error {
	orgRaw := strings.TrimSpace(c.Get(refs.OrgIDHeader))
	if orgRaw == "" {
		return apierr.New(fiber.StatusBadRequest, apierr.OrgIDRequired, refs.OrgIDHeader+" is required")
	}
	orgID, err := uuid.Parse(orgRaw)
	if err != nil || orgID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidOrgID, refs.OrgIDHeader+" must be a UUID")
	}

	subject := strings.TrimSpace(c.Get(refs.CallerSubjectHeader))
	if len(subject) > 128 {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidSubject, "caller subject must be at most 128 characters")
	}

	var request struct {
		Refs []refs.Ref `json:"refs"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid describe body")
	}
	if len(request.Refs) > maxInternalDescribeRefs {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, fmt.Sprintf("refs must contain at most %d entries", maxInternalDescribeRefs))
	}
	if err := refs.ValidateMany(request.Refs); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, err.Error())
	}
	if len(request.Refs) == 0 {
		return c.JSON(fiber.Map{"summaries": []refs.Summary{}})
	}

	// Fail closed when no caller principal or no local describer is present.
	if subject == "" || h.Describer == nil {
		summaries := make([]refs.Summary, len(request.Refs))
		for i, ref := range request.Refs {
			summaries[i] = refs.RestrictedSummary(ref)
		}
		return c.JSON(fiber.Map{"summaries": summaries})
	}

	ctx := tenancy.WithOrg(c.Context(), orgID)
	ctx = middleware.WithSubject(ctx, subject)
	authorizer := h.Authorizer
	if authorizer == nil {
		authorizer = denyAllAuthorizer{}
	}
	ctx = identity.WithAuthorization(ctx, authorizer, authorization.Principal{
		Subject: subject,
		OrgID:   orgID.String(),
	})

	summaries, err := h.Describer.DescribeMany(ctx, request.Refs)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to describe references")
	}
	if len(summaries) != len(request.Refs) {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to describe references")
	}
	sanitized := make([]refs.Summary, len(summaries))
	for i, s := range summaries {
		if s.Ref == (refs.Ref{}) {
			s.Ref = request.Refs[i]
		}
		sanitized[i] = refs.SanitizeSummary(s)
	}
	return c.JSON(fiber.Map{"summaries": sanitized})
}

// denyAllAuthorizer guarantees fail-closed authorization when no Authorizer is
// wired on an internal describe handler.
type denyAllAuthorizer struct{}

func (denyAllAuthorizer) Check(context.Context, authorization.Principal, authorization.Permission, authorization.Resource) (authorization.Decision, error) {
	return authorization.Decision{Allowed: false, Reason: "no_authorizer"}, nil
}

func (denyAllAuthorizer) AllowedScopes(context.Context, authorization.Principal, authorization.Permission, string) (bool, []string, error) {
	return false, nil, nil
}

func internalTokenMiddleware(token string) fiber.Handler {
	expected := sha256.Sum256([]byte(token))
	return func(c fiber.Ctx) error {
		value := strings.TrimSpace(c.Get("Authorization"))
		const prefix = "Bearer "
		if token == "" || !strings.HasPrefix(value, prefix) {
			return apierr.New(fiber.StatusUnauthorized, apierr.InternalAuthenticationRequired, "internal authentication required")
		}
		provided := sha256.Sum256([]byte(strings.TrimPrefix(value, prefix)))
		if subtle.ConstantTimeCompare(provided[:], expected[:]) != 1 {
			return apierr.New(fiber.StatusUnauthorized, apierr.InternalAuthenticationRequired, "internal authentication required")
		}
		return c.Next()
	}
}
