package expenses

import (
	"errors"
	"regexp"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	maxProviderName        = 120
	maxProviderDescription = 500
	maxProviderPhone       = 32
)

// providerPhonePattern accepts digits, plus signs, spaces and dashes. It matches
// the phone CHECK in 00043.
var providerPhonePattern = regexp.MustCompile(`^[+0-9 -]{1,32}$`)

type providerCreate struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Phone       *string `json:"phone"`
	IsActive    *bool   `json:"is_active"`
}

type providerPatchRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Phone       *string `json:"phone"`
	IsActive    *bool   `json:"is_active"`
}

func (h Handler) listProviders(c fiber.Ctx) error {
	filter, err := referenceListFilter(c)
	if err != nil {
		return err
	}
	list, err := h.Store.Providers(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list providers")
	}
	return c.JSON(list)
}

// getProvider returns one provider with its expense summary. Inactive providers
// are returned too.
func (h Handler) getProvider(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid provider ID")
	}
	scope, err := entryReadScopeFor(c.Context(), identity.PermFinanceEntriesRead, identity.PermFinanceEntriesReadOwn)
	if err != nil {
		return err
	}
	provider, err := h.Store.ProviderSummary(c.Context(), id, scope)
	switch {
	case err == nil:
		return c.JSON(provider)
	case errors.Is(err, ErrProviderNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ProviderNotFound, "provider not found")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load provider")
	}
}

func (h Handler) createProvider(c fiber.Ctx) error {
	var request providerCreate
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid provider body")
	}
	name, err := requiredText(request.Name, "name", maxProviderName, apierr.NameRequired, apierr.InvalidName)
	if err != nil {
		return err
	}
	description, err := optionalText(request.Description, "description", maxProviderDescription, apierr.ProviderInvalidDescription)
	if err != nil {
		return err
	}
	phone, err := optionalPhone(request.Phone)
	if err != nil {
		return err
	}
	provider, err := h.Store.InsertProvider(c.Context(), ProviderInput{
		Name: name, Description: description, Phone: phone, IsActive: request.IsActive, ActorSubject: identity.Subject(c),
	})
	switch {
	case err == nil:
		return c.Status(fiber.StatusCreated).JSON(provider)
	case errors.Is(err, ErrProviderNameTaken):
		return providerNameTakenError()
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to create provider")
	}
}

func providerNameTakenError() error {
	return apierr.New(fiber.StatusConflict, apierr.ProviderNameTaken, ErrProviderNameTaken.Error())
}

func (h Handler) updateProvider(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid provider ID")
	}
	var request providerPatchRequest
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid provider body")
	}
	patch, err := providerPatch(request)
	if err != nil {
		return err
	}
	patch.ActorSubject = identity.Subject(c)
	provider, err := h.Store.UpdateProvider(c.Context(), id, patch)
	switch {
	case err == nil:
		return c.JSON(provider)
	case errors.Is(err, ErrProviderNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ProviderNotFound, "provider not found")
	case errors.Is(err, ErrProviderNameTaken):
		return providerNameTakenError()
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to update provider")
	}
}

func providerPatch(request providerPatchRequest) (ProviderPatch, error) {
	var patch ProviderPatch
	var err error
	if request.Name != nil {
		if patch.Name, err = requiredPointer(request.Name, "name", maxProviderName, apierr.NameRequired, apierr.InvalidName); err != nil {
			return ProviderPatch{}, err
		}
	}
	if request.Description != nil {
		if patch.Description, err = optionalText(request.Description, "description", maxProviderDescription, apierr.ProviderInvalidDescription); err != nil {
			return ProviderPatch{}, err
		}
	}
	if request.Phone != nil {
		if patch.Phone, err = optionalPhone(request.Phone); err != nil {
			return ProviderPatch{}, err
		}
	}
	patch.IsActive = request.IsActive
	if patch.Name == nil && patch.Description == nil && patch.Phone == nil && patch.IsActive == nil {
		return ProviderPatch{}, apierr.New(fiber.StatusBadRequest, apierr.ProviderFieldsRequired, "no provider fields to update")
	}
	return patch, nil
}

// optionalPhone trims a phone number and checks its characters. A blank value
// is allowed and means no phone.
func optionalPhone(value *string) (*string, error) {
	phone, err := optionalText(value, "phone", maxProviderPhone, apierr.ProviderInvalidPhone)
	if err != nil || phone == nil || *phone == "" {
		return phone, err
	}
	if !providerPhonePattern.MatchString(*phone) {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ProviderInvalidPhone, "phone may contain only digits, +, spaces and dashes, at most 32 characters")
	}
	return phone, nil
}
