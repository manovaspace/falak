package expenses

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestBillLineDescriberFollowsBillVisibility checks the describer for purchase discrepancy
// references (ADR-082): document_line and document_line_price name a bill line. A finance
// reader gets the bill's path and the line's label. A caller without finance access, or a
// line the store does not know, gets a restricted summary.
func TestBillLineDescriberFollowsBillVisibility(t *testing.T) {
	env := newEntryTestEnv(t)
	describer := any(env.store).(refs.Describer)
	cat := createTestCategory(t, env, "Describer Purchases", NatureOperating, DefaultCoreFieldToggles())
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	expense, line := uuid.New(), uuid.New()
	if err := env.store.InsertEntry(ctx, EntryInsert{
		ID:               expense,
		Type:             EntryTypeOut,
		CategoryID:       uuid.MustParse(cat.ID),
		EnteredAmount:    "200",
		AmountMinorUnits: "200",
		OccurredAt:       time.Now().UTC(),
		UploaderSubject:  "entry-admin",
		Lines: []ExpenseLine{{
			ID: line.String(), Description: "Chicken Breast", Quantity: 2, UnitPrice: 100, TotalPrice: 200,
		}},
	}); err != nil {
		t.Fatalf("insert bill: %v", err)
	}

	batch := []refs.Ref{
		{Module: "finance", Type: "document_line", ID: line, Version: 1},
		{Module: "finance", Type: "document_line_price", ID: line, Version: 1},
		{Module: "finance", Type: "document_line", ID: uuid.New(), Version: 1},
	}
	callerCtx := func(subject string) context.Context {
		c := tenancy.WithOrg(context.Background(), testutil.OrgID)
		c = middleware.WithSubject(c, subject)
		return identity.WithAuthorization(c, env.authorizer, authorization.Principal{
			Subject: subject,
			OrgID:   testutil.OrgID.String(),
		})
	}

	accountant, err := describer.DescribeMany(callerCtx("entry-accountant"), batch)
	if err != nil {
		t.Fatalf("accountant DescribeMany: %v", err)
	}
	for i := 0; i < 2; i++ {
		got := accountant[i]
		if !got.Accessible || got.Path != "/finance/expenses?expense="+expense.String() || got.Label != "Chicken Breast" {
			t.Fatalf("accountant summary %d = %+v, want the bill path and line label", i, got)
		}
	}
	if accountant[2].Accessible {
		t.Fatalf("unknown bill line is accessible: %+v", accountant[2])
	}

	stranger, err := describer.DescribeMany(callerCtx("describer-no-finance"), batch[:2])
	if err != nil {
		t.Fatalf("stranger DescribeMany: %v", err)
	}
	for i, got := range stranger {
		if got.Accessible || got.Path != "" || got.Label == "Chicken Breast" {
			t.Fatalf("caller without finance access sees bill line %d: %+v", i, got)
		}
	}
}
