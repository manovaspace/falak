package identity

import (
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// SignInMethod is one linked Google identity of the account.
type SignInMethod struct {
	Email       string  `json:"email"`
	LinkedAt    *string `json:"linked_at"`
	LastLoginAt *string `json:"last_login_at"`
}

// SignInMethods is the account's sign-in methods as the gateway answers them,
// with the Falak response shape the settings page reads.
type SignInMethods struct {
	HasPassword    bool           `json:"has_password"`
	Google         []SignInMethod `json:"google"`
	Username       *string        `json:"username"`
	Email          *string        `json:"email"`
	EmailVerified  bool           `json:"email_verified"`
	Mobile         *string        `json:"mobile"`
	MobileVerified bool           `json:"mobile_verified"`
}

// signInMethods lists the sign-in methods of the signed-in account.
func (h GoogleSSO) signInMethods(c fiber.Ctx) error {
	var methods SignInMethods
	status, _, err := h.call(c, http.MethodGet, "/api/v1/session/sign-in-methods", nil, &methods, true)
	if err != nil {
		return ssoUnavailable()
	}
	noStoreNoReferrer(c)
	if status < 200 || status > 299 {
		return gatewayRejection(status)
	}
	if methods.Google == nil {
		methods.Google = []SignInMethod{}
	}
	return c.JSON(methods)
}

// changePassword sets or changes the account password. The refresh cookie is
// sent with it so the current session survives the change.
func (h GoogleSSO) changePassword(c fiber.Ctx) error {
	var request struct {
		CurrentPassword *string `json:"current_password"`
		NewPassword     string  `json:"new_password"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "request body is invalid")
	}
	payload := map[string]string{"new_password": request.NewPassword}
	if request.CurrentPassword != nil {
		payload["current_password"] = *request.CurrentPassword
	}
	if refresh := c.Cookies(refreshCookie); refresh != "" {
		payload["refresh_token"] = refresh
	}
	status, upstream, err := h.call(c, http.MethodPut, "/api/v1/session/password", payload, nil, true)
	if err != nil {
		return ssoUnavailable()
	}
	noStoreNoReferrer(c)
	switch {
	case status >= 200 && status < 300:
		return c.SendStatus(fiber.StatusNoContent)
	case upstream == "password_too_short":
		return apierr.New(fiber.StatusBadRequest, apierr.PasswordTooShort, "the new password is too short")
	case upstream == "no_password_identifier":
		return apierr.New(fiber.StatusConflict, apierr.NoPasswordIdentifier, "add an email address or a phone number before setting a password")
	case status == fiber.StatusUnauthorized || status == fiber.StatusForbidden:
		return apierr.New(fiber.StatusBadRequest, apierr.CurrentPasswordInvalid, "the current password is not correct")
	}
	return gatewayRejection(status)
}

// revokeSessions ends the account's other sessions. With keep_current the
// refresh cookie is sent so this session survives; without it the cookie is
// cleared too.
func (h GoogleSSO) revokeSessions(c fiber.Ctx) error {
	var request struct {
		KeepCurrent bool `json:"keep_current"`
	}
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidRequest, "request body is invalid")
	}
	payload := map[string]string{}
	if request.KeepCurrent {
		if refresh := strings.TrimSpace(c.Cookies(refreshCookie)); refresh != "" {
			payload["refresh_token"] = refresh
		}
	}
	status, _, err := h.call(c, http.MethodPost, "/api/v1/session/revoke-all", payload, nil, true)
	if err != nil {
		return ssoUnavailable()
	}
	noStoreNoReferrer(c)
	if status < 200 || status > 299 {
		return gatewayRejection(status)
	}
	if !request.KeepCurrent {
		c.Cookie(&fiber.Cookie{Name: refreshCookie, Value: "", Path: "/api/v1", HTTPOnly: true, Secure: h.CookieSecure, SameSite: "Strict", MaxAge: -1})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
