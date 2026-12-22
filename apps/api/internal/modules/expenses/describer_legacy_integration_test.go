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

// TestLegacyLineDescriberFollowsBillLineVisibility checks the legacy closing ref (#678)
// against a stored bill line. A finance reader sees the line where the bill line shows, under
// the legacy ref. A caller without finance access, an unknown line and an expenses ref of
// another type stay restricted.
func TestLegacyLineDescriberFollowsBillLineVisibility(t *testing.T) {
	env := newEntryTestEnv(t)
	describer := NewLegacyLineDescriber(env.store)
	cat := createTestCategory(t, env, "Legacy Purchases", NatureOperating, DefaultCoreFieldToggles())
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

	legacyLine := refs.Ref{Module: "expenses", Type: "expense_line", ID: line, Version: 1}
	unknownLine := refs.Ref{Module: "expenses", Type: "expense_line", ID: uuid.New(), Version: 1}
	otherType := refs.Ref{Module: "expenses", Type: "expense", ID: expense, Version: 1}
	batch := []refs.Ref{legacyLine, unknownLine, otherType}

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
	if got := accountant[0]; !got.Accessible || got.Ref != legacyLine || got.Path != "/finance/expenses?expense="+expense.String() || got.Label != "Chicken Breast" {
		t.Fatalf("accountant legacy line = %+v, want the bill path and line label under the legacy ref", got)
	}
	if accountant[1].Accessible || accountant[1].Ref != unknownLine {
		t.Fatalf("unknown legacy line = %+v, want restricted", accountant[1])
	}
	if accountant[2].Accessible {
		t.Fatalf("expense ref = %+v, want restricted: only expense_line is mapped", accountant[2])
	}

	stranger, err := describer.DescribeMany(callerCtx("describer-no-finance"), []refs.Ref{legacyLine})
	if err != nil {
		t.Fatalf("stranger DescribeMany: %v", err)
	}
	if got := stranger[0]; got.Accessible || got.Path != "" || got.Label == "Chicken Breast" {
		t.Fatalf("caller without finance access sees the legacy bill line: %+v", got)
	}
}
