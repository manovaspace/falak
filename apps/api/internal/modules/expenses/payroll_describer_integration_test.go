package expenses

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// TestPayrollEntryDescriberMasksLabelAndAmountWithoutPayrollRead checks the
// reference describer: a payroll entry gives a finance reader without people.payroll.read
// its path and a redacted label, and no amount. Admin, who holds payroll read, sees
// the title and amount. A regular entry is described the same way for both.
func TestPayrollEntryDescriberMasksLabelAndAmountWithoutPayrollRead(t *testing.T) {
	env := newEntryTestEnv(t)
	describer, ok := any(env.store).(refs.Describer)
	if !ok {
		t.Fatal("PostgresStore does not implement refs.Describer")
	}
	cat := createTestCategory(t, env, "Describer Staff", NatureStaff, DefaultCoreFieldToggles())
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)

	payrollID := uuid.New()
	regularID := uuid.New()
	if _, err := env.db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			purchase_at, extras, source_module, source_type, source_id, source_version,
			uploader_subject, version, record_status, posted_at
		) VALUES ($1, $2, 'out', 'Payroll Describer Title', $3, 'IRR', 'toman', '5000000', 50000000,
			NOW(), '{"source_module":"people"}'::jsonb, 'people', 'payslip', $4, '1',
			'payroll-bot', 1, 'posted', NOW())`,
		payrollID, testutil.OrgID, cat.ID, uuid.NewString(),
	); err != nil {
		t.Fatal(err)
	}
	if _, err := env.db.ExecContext(ctx, `
		INSERT INTO expenses.expenses (
			id, org_id, type, title, category_id, currency_code, denomination_code, entered_amount, amount_minor_units,
			purchase_at, extras, uploader_subject, version, record_status, posted_at
		) VALUES ($1, $2, 'out', 'Describer Regular', $3, 'IRR', 'toman', '120000', 1200000,
			NOW(), '{}'::jsonb, 'entry-admin', 1, 'posted', NOW())`,
		regularID, testutil.OrgID, cat.ID,
	); err != nil {
		t.Fatal(err)
	}

	batch := []refs.Ref{
		{Module: "finance", Type: "entry", ID: payrollID, Version: 1},
		{Module: "finance", Type: "entry", ID: regularID, Version: 1},
	}
	callerCtx := func(subject string) context.Context {
		c := tenancy.WithOrg(context.Background(), testutil.OrgID)
		c = middleware.WithSubject(c, subject)
		return identity.WithAuthorization(c, env.authorizer, authorization.Principal{
			Subject: subject,
			OrgID:   testutil.OrgID.String(),
		})
	}

	// Finance reader without payroll read.
	accountant, err := describer.DescribeMany(callerCtx("entry-accountant"), batch)
	if err != nil {
		t.Fatalf("accountant DescribeMany: %v", err)
	}
	if !accountant[0].Accessible || accountant[0].Path == "" {
		t.Fatalf("accountant should see the payroll entry's path: %+v", accountant[0])
	}
	if accountant[0].Label != revisions.RedactedPlaceholder || accountant[0].Amount != nil {
		t.Fatalf("accountant sees the payroll label or amount: %+v", accountant[0])
	}
	if accountant[1].Label != "Describer Regular" || accountant[1].Amount == nil {
		t.Fatalf("accountant lost the regular entry: %+v", accountant[1])
	}

	// Admin holds people.payroll.read and sees the payroll entry as it is.
	admin, err := describer.DescribeMany(callerCtx("entry-admin"), batch)
	if err != nil {
		t.Fatalf("admin DescribeMany: %v", err)
	}
	if admin[0].Label != "Payroll Describer Title" || admin[0].Amount == nil || admin[0].Amount.AmountMinorUnits != "50000000" {
		t.Fatalf("admin does not see the payroll entry: %+v", admin[0])
	}
}
