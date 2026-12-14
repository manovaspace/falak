package expenses

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

func TestBuildMCPExpenseDraftDeterministicAndTyped(t *testing.T) {
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	in := MCPDraftInput{
		OrgID:          orgID,
		Subject:        "user-1",
		IdempotencyKey: "idem-123",
		Title:          "Electricity bill",
		AmountToman:    250000,
		SiteID:         "site-1",
	}

	id1, state1, err := BuildMCPExpenseDraft(in)
	if err != nil {
		t.Fatalf("BuildMCPExpenseDraft failed: %v", err)
	}
	id2, _, err := BuildMCPExpenseDraft(in)
	if err != nil {
		t.Fatalf("second BuildMCPExpenseDraft failed: %v", err)
	}
	if id1 != id2 || id1 == uuid.Nil {
		t.Fatalf("expected deterministic non-nil UUID, got %v and %v", id1, id2)
	}
	if state1.Version != 1 || state1.EntryType != "out" || state1.Step != 2 {
		t.Fatalf("unexpected wizard metadata: %+v", state1)
	}
	if state1.Form.Amount != "250000" || state1.Form.Title != "Electricity bill" || state1.Form.SiteID != "site-1" {
		t.Fatalf("unexpected wizard form: %+v", state1.Form)
	}
}

func TestBuildMCPExpenseDraftValidationErrors(t *testing.T) {
	orgID := uuid.New()
	_, _, err := BuildMCPExpenseDraft(MCPDraftInput{OrgID: orgID, Subject: "u", Title: "x", AmountToman: 10})
	var verr *MCPDraftValidationError
	if !errors.As(err, &verr) || verr.Reason != "invalid_idempotency_key" {
		t.Fatalf("expected invalid_idempotency_key, got %v", err)
	}

	_, _, err = BuildMCPExpenseDraft(MCPDraftInput{
		OrgID:          orgID,
		Subject:        "u",
		IdempotencyKey: "k",
		DraftID:        "not-a-uuid",
		Title:          "x",
		AmountToman:    10,
	})
	if !errors.As(err, &verr) || verr.Reason != "invalid_draft_id" {
		t.Fatalf("expected invalid_draft_id, got %v", err)
	}
}
