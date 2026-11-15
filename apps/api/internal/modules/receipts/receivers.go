package receipts

import (
	"errors"
	"regexp"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

const (
	maxReceiverName        = 120
	maxReceiverDescription = 500
	maxReceiverPhone       = 32
)

// receiverPhonePattern accepts digits, plus signs, spaces and dashes. It matches
// the phone CHECK in 00043.
var receiverPhonePattern = regexp.MustCompile(`^[+0-9 -]{1,32}$`)

type receiverCreate struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Phone       *string `json:"phone"`
	IsActive    *bool   `json:"is_active"`
}

type receiverPatchRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Phone       *string `json:"phone"`
	IsActive    *bool   `json:"is_active"`
}

func (h Handler) listReceivers(c fiber.Ctx) error {
	filter, err := referenceListFilter(c)
	if err != nil {
		return err
	}
	list, err := h.Store.Receivers(c.Context(), filter)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to list receivers")
	}
	return c.JSON(list)
}

func (h Handler) createReceiver(c fiber.Ctx) error {
	var request receiverCreate
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid receiver body")
	}
	name, err := requiredText(request.Name, "name", maxReceiverName, apierr.NameRequired, apierr.InvalidName)
	if err != nil {
		return err
	}
	description, err := optionalText(request.Description, "description", maxReceiverDescription, apierr.ReceiverInvalidDescription)
	if err != nil {
		return err
	}
	phone, err := optionalPhone(request.Phone)
	if err != nil {
		return err
	}
	receiver, err := h.Store.InsertReceiver(c.Context(), ReceiverInput{
		Name: name, Description: description, Phone: phone, IsActive: request.IsActive,
	})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to create receiver")
	}
	return c.Status(fiber.StatusCreated).JSON(receiver)
}

func (h Handler) updateReceiver(c fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid receiver ID")
	}
	var request receiverPatchRequest
	if err := c.Bind().Body(&request); err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidBody, "invalid receiver body")
	}
	patch, err := receiverPatch(request)
	if err != nil {
		return err
	}
	receiver, err := h.Store.UpdateReceiver(c.Context(), id, patch)
	switch {
	case err == nil:
		return c.JSON(receiver)
	case errors.Is(err, ErrReceiverNotFound):
		return apierr.New(fiber.StatusNotFound, apierr.ReceiverNotFound, "receiver not found")
	default:
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to update receiver")
	}
}

func receiverPatch(request receiverPatchRequest) (ReceiverPatch, error) {
	var patch ReceiverPatch
	var err error
	if request.Name != nil {
		if patch.Name, err = requiredPointer(request.Name, "name", maxReceiverName, apierr.NameRequired, apierr.InvalidName); err != nil {
			return ReceiverPatch{}, err
		}
	}
	if request.Description != nil {
		if patch.Description, err = optionalText(request.Description, "description", maxReceiverDescription, apierr.ReceiverInvalidDescription); err != nil {
			return ReceiverPatch{}, err
		}
	}
	if request.Phone != nil {
		if patch.Phone, err = optionalPhone(request.Phone); err != nil {
			return ReceiverPatch{}, err
		}
	}
	patch.IsActive = request.IsActive
	if patch.Name == nil && patch.Description == nil && patch.Phone == nil && patch.IsActive == nil {
		return ReceiverPatch{}, apierr.New(fiber.StatusBadRequest, apierr.ReceiverFieldsRequired, "no receiver fields to update")
	}
	return patch, nil
}

// optionalPhone trims a phone number and checks its characters. A blank value
// is allowed and means no phone.
func optionalPhone(value *string) (*string, error) {
	phone, err := optionalText(value, "phone", maxReceiverPhone, apierr.ReceiverInvalidPhone)
	if err != nil || phone == nil || *phone == "" {
		return phone, err
	}
	if !receiverPhonePattern.MatchString(*phone) {
		return nil, apierr.New(fiber.StatusBadRequest, apierr.ReceiverInvalidPhone, "phone may contain only digits, +, spaces and dashes, at most 32 characters")
	}
	return phone, nil
}
