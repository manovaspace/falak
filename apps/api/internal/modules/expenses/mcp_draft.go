package expenses

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// mcpExpenseDraftNamespace scopes deterministic UUIDv5 draft IDs generated from
// MCP idempotency keys so retries target the same draft.
var mcpExpenseDraftNamespace = uuid.MustParse("c3e9d8d2-5a7f-4a47-9d4f-8a5e0c3a4b19")

// MCPDraftInput carries validated parameters for staging an expense draft from
// an external assistant without duplicating WizardState layout in MCP.
type MCPDraftInput struct {
	OrgID          uuid.UUID
	Subject        string
	IdempotencyKey string
	DraftID        string
	Title          string
	AmountToman    int64
	CategoryID     string
	OccurredOn     string
	AccountID      string
	PartyID        string
	SiteID         string
	Notes          string
}

// MCPDraftValidationError describes why an MCP draft staging request is invalid.
type MCPDraftValidationError struct {
	Code    string
	Reason  string
	Message string
}

func (e *MCPDraftValidationError) Error() string {
	return e.Message
}

// BuildMCPExpenseDraft validates in and builds the deterministic draft UUID and
// canonical WizardState expected by the Falak expense wizard.
func BuildMCPExpenseDraft(in MCPDraftInput) (uuid.UUID, WizardState, error) {
	idemKey := strings.TrimSpace(in.IdempotencyKey)
	if idemKey == "" || len(idemKey) > 200 {
		return uuid.Nil, WizardState{}, &MCPDraftValidationError{
			Code:    "invalid_body",
			Reason:  "invalid_idempotency_key",
			Message: "idempotency_key (1-200 chars) is required",
		}
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 200 {
		return uuid.Nil, WizardState{}, &MCPDraftValidationError{
			Code:    "invalid_body",
			Reason:  "invalid_title",
			Message: "title (1-200 chars) is required",
		}
	}
	if in.AmountToman <= 0 {
		return uuid.Nil, WizardState{}, &MCPDraftValidationError{
			Code:    "invalid_amount",
			Reason:  "invalid_amount",
			Message: "amount_toman must be positive",
		}
	}

	var draftID uuid.UUID
	if rawDraftID := strings.TrimSpace(in.DraftID); rawDraftID != "" {
		parsed, err := uuid.Parse(rawDraftID)
		if err != nil || parsed == uuid.Nil {
			return uuid.Nil, WizardState{}, &MCPDraftValidationError{
				Code:    "invalid_id",
				Reason:  "invalid_draft_id",
				Message: "draft_id must be a valid non-nil UUID",
			}
		}
		draftID = parsed
	} else {
		draftID = uuid.NewSHA1(mcpExpenseDraftNamespace, []byte(fmt.Sprintf("%s:%s:%s", in.OrgID.String(), in.Subject, idemKey)))
	}

	state := WizardState{
		Version:   1,
		EntryType: "out",
		Step:      2,
		Form: WizardForm{
			Amount:     strconv.FormatInt(in.AmountToman, 10),
			CategoryID: strings.TrimSpace(in.CategoryID),
			Title:      title,
			PurchaseAt: strings.TrimSpace(in.OccurredOn),
			AccountID:  strings.TrimSpace(in.AccountID),
			ProviderID: strings.TrimSpace(in.PartyID),
			SiteID:     strings.TrimSpace(in.SiteID),
			Notes:      strings.TrimSpace(in.Notes),
		},
		ItemLines:    []WizardLine{},
		Installments: []WizardInstallment{},
		Defaults:     WizardDefaults{Kind: "receipt"},
		Attachments:  []WizardAttachmentState{},
	}
	return draftID, state, nil
}
