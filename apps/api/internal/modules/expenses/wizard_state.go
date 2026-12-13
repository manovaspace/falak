package expenses

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

// WizardState preserves incomplete input. Posting performs domain validation separately.
type WizardState struct {
	Version             int                     `json:"version"`
	EntryType           string                  `json:"entryType"`
	Step                int                     `json:"step"`
	Form                WizardForm              `json:"form"`
	ItemLines           []WizardLine            `json:"itemLines"`
	InstallmentsEnabled bool                    `json:"installmentsEnabled"`
	Installments        []WizardInstallment     `json:"installments"`
	Defaults            WizardDefaults          `json:"defaults"`
	Attachments         []WizardAttachmentState `json:"attachments"`
	PaymentMethodManual bool                    `json:"paymentMethodManual"`
	PaidAtManual        bool                    `json:"paidAtManual"`
}

type WizardForm struct {
	Amount           string `json:"amount"`
	CategoryID       string `json:"categoryId"`
	Title            string `json:"title"`
	PurchaseAt       string `json:"purchaseAt"`
	AccountID        string `json:"accountId"`
	ToMoneyAccountID string `json:"toMoneyAccountId"`
	ProviderID       string `json:"providerId"`
	PersonPartyID    string `json:"personPartyId"`
	PeriodFrom       string `json:"periodFrom"`
	PeriodTo         string `json:"periodTo"`
	SiteID           string `json:"siteId"`
	PaidAmount       string `json:"paidAmount"`
	PaidAll          bool   `json:"paidAll"`
	PaymentMethod    string `json:"paymentMethod"`
	PaidAt           string `json:"paidAt"`
	DueOn            string `json:"dueOn"`
	ReferenceNo      string `json:"referenceNo"`
	Notes            string `json:"notes"`
}

type WizardLine struct {
	ID                 string                    `json:"id"`
	ItemID             string                    `json:"itemId"`
	Description        string                    `json:"description"`
	Quantity           string                    `json:"quantity"`
	SupplierUnit       string                    `json:"supplierUnit,omitempty"`
	UnitPrice          string                    `json:"unitPrice"`
	ReceiveAllocations []WizardReceiveAllocation `json:"receiveAllocations"`
}

type WizardReceiveAllocation struct {
	ID         string `json:"id"`
	LocationID string `json:"locationId"`
	Quantity   string `json:"quantity"`
}

type WizardInstallment struct {
	ID     string `json:"id"`
	DueOn  string `json:"dueOn"`
	Amount string `json:"amount"`
}

type WizardDefaults struct {
	Kind    string `json:"kind"`
	Caption string `json:"caption"`
}

type WizardAttachmentState struct {
	ID              string  `json:"id"`
	KindOverride    *string `json:"kindOverride,omitempty"`
	CaptionOverride *string `json:"captionOverride,omitempty"`
}

var (
	ErrWizardConflict       = errors.New("draft revision conflict")
	ErrWizardReplayConflict = errors.New("operation key already used for different content")
	ErrWizardManifest       = errors.New("draft attachments are not synchronized")
)

func decodeWizardState(raw []byte) (*WizardState, error) {
	if len(raw) == 0 || len(raw) > 512*1024 {
		return nil, errors.New("wizard_state must be at most 512 KiB")
	}
	var state WizardState
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&state); err != nil {
		return nil, err
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		return nil, errors.New("wizard_state must contain one object")
	}
	if state.Version != 1 || state.Step < 0 || state.Step > 2 {
		return nil, errors.New("unsupported wizard version or step")
	}
	if state.EntryType != EntryTypeIn && state.EntryType != EntryTypeOut && state.EntryType != EntryTypeTransfer {
		return nil, errors.New("invalid wizard entry type")
	}
	if state.Defaults.Kind != AttachmentKindReceipt && state.Defaults.Kind != AttachmentKindOther {
		return nil, errors.New("invalid default attachment kind")
	}
	if utf8.RuneCountInString(strings.TrimSpace(state.Defaults.Caption)) > 500 {
		return nil, errors.New("caption must be at most 500 characters")
	}
	if len(state.Attachments) > MaxAttachmentsPerOwner || len(state.ItemLines) > 200 || len(state.Installments) > 200 {
		return nil, errors.New("wizard collection limit exceeded")
	}
	seen := map[uuid.UUID]bool{}
	for _, att := range state.Attachments {
		id, err := uuid.Parse(att.ID)
		if err != nil || id == uuid.Nil || seen[id] {
			return nil, errors.New("attachment IDs must be distinct UUIDs")
		}
		seen[id] = true
		if att.KindOverride != nil && *att.KindOverride != AttachmentKindReceipt && *att.KindOverride != AttachmentKindOther {
			return nil, errors.New("invalid attachment kind")
		}
		if att.CaptionOverride != nil && utf8.RuneCountInString(strings.TrimSpace(*att.CaptionOverride)) > 500 {
			return nil, errors.New("caption must be at most 500 characters")
		}
	}
	for _, line := range state.ItemLines {
		if len(line.ReceiveAllocations) > 200 {
			return nil, errors.New("receive allocation limit exceeded")
		}
	}
	return &state, nil
}

func wizardFingerprint(v any) string {
	raw, _ := json.Marshal(v)
	return sha256Hex(raw)
}
