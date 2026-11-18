package expenses

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// demoSeedNamespace keeps the demo IDs stable, so running the seed again finds
// the rows it wrote earlier instead of adding copies.
var demoSeedNamespace = uuid.MustParse("6a34b7d1-9e2c-4f58-8d17-2f0c5b9e4a63")

// demoSeedSubject is the uploader and payer recorded on every demo expense. It
// has no Orbit account, so it cannot sign in; it only names demo rows.
const (
	demoSeedSubject     = "seed-demo"
	demoSeedSubjectName = "دمو"
)

// demoExpensePayment is one movement of money seeded against a demo expense.
// amount is Toman as entered; dayOffset counts days before the Tehran today.
type demoExpensePayment struct {
	key       string
	amount    string
	method    string
	dayOffset int
}

// demoExpenseCase is one demo expense. total is Toman as entered, purchaseDay
// counts days before the Tehran today, and dueOffset counts days from it.
type demoExpenseCase struct {
	key         string
	title       string
	category    string
	total       string
	purchaseDay int
	dueOffset   *int
	payments    []demoExpensePayment
}

// demoExpenses covers the four payment states the UI renders: paid, unpaid with
// a future due date, partially paid, and overdue. Every expense is file-less,
// which migration 00012 allows, so the seed uploads nothing to object storage.
var demoExpenses = []demoExpenseCase{
	{
		key:         "paid",
		title:       "خرید مواد اولیه از بازار",
		category:    "ingredients",
		total:       "4500000",
		purchaseDay: 8,
		payments: []demoExpensePayment{
			{key: "paid-cash", amount: "4500000", method: "cash", dayOffset: 8},
		},
	},
	{
		key:         "unpaid",
		title:       "خرید هفتگی مواد اولیه",
		category:    "ingredients",
		total:       "10000000",
		purchaseDay: 2,
		dueOffset:   demoDayOffset(7),
	},
	{
		key:         "partial",
		title:       "خرید میوه و سبزیجات",
		category:    "produce",
		total:       "10000000",
		purchaseDay: 12,
		dueOffset:   demoDayOffset(14),
		payments: []demoExpensePayment{
			{key: "partial-transfer", amount: "2000000", method: "transfer", dayOffset: 11},
			{key: "partial-cash", amount: "1000000", method: "cash", dayOffset: 6},
		},
	},
	{
		key:         "overdue",
		title:       "خرید تجهیزات آشپزخانه",
		category:    "equipment",
		total:       "6000000",
		purchaseDay: 20,
		dueOffset:   demoDayOffset(-5),
		payments: []demoExpensePayment{
			{key: "overdue-cash", amount: "2400000", method: "cash", dayOffset: 18},
		},
	},
}

// SeedDemoExpenses inserts four development expenses and their payments. It is
// idempotent: every row has a stable ID, and ON CONFLICT (id) DO NOTHING leaves
// an existing row alone. The seed never deletes or rewrites expense data. The
// demo subject's display name is written through the identity port, never by
// this module touching an identity table.
func SeedDemoExpenses(ctx context.Context, db *sql.DB, subjects SubjectWriter) error {
	if err := seedDemoExpenses(ctx, db, subjects); err != nil {
		return fmt.Errorf("seed demo expenses: %w", err)
	}
	return nil
}

func seedDemoExpenses(ctx context.Context, db *sql.DB, subjects SubjectWriter) error {
	if subjects != nil {
		if err := subjects.SetDisplayName(ctx, demoSeedSubject, demoSeedSubjectName); err != nil {
			return fmt.Errorf("subject %s: %w", demoSeedSubject, err)
		}
	}
	// cmd/seed resolves the configured DEFAULT_ORG_ID and puts it in ctx, so the
	// demo rows belong to the configured default organization.
	orgID := tenancy.MustOrg(ctx)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, item := range demoExpenses {
		if err := seedDemoExpense(ctx, tx, orgID, item); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func seedDemoExpense(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, item demoExpenseCase) error {
	expenseID := demoSeedID("expense", item.key)
	// Use the API's conversion so a fractional Rial fails the seed instead of
	// being rounded or mis-scaled.
	totalMinor, err := toMinorUnits(item.total)
	if err != nil {
		return fmt.Errorf("expense %s amount: %w", item.key, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.expenses(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject,due_on)
		VALUES($1,$2,$3,(SELECT id FROM expenses.expense_categories WHERE slug=$4 AND org_id=$2),'IRR','toman',$5,$6,
			((now() AT TIME ZONE 'Asia/Tehran')::date - $7::int + time '10:00') AT TIME ZONE 'Asia/Tehran',
			$8,(now() AT TIME ZONE 'Asia/Tehran')::date + $9::int)
		ON CONFLICT (id) DO NOTHING`,
		expenseID, orgID, item.title, item.category, item.total, totalMinor, item.purchaseDay, demoSeedSubject, item.dueOffset); err != nil {
		return fmt.Errorf("expense %s: %w", item.key, err)
	}
	for _, payment := range item.payments {
		paymentMinor, err := toMinorUnits(payment.amount)
		if err != nil {
			return fmt.Errorf("expense %s payment %s amount: %w", item.key, payment.key, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.expense_payments(id,org_id,expense_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject)
			VALUES($1,$2,$3,$4,$5,
				((now() AT TIME ZONE 'Asia/Tehran')::date - $6::int + time '12:00') AT TIME ZONE 'Asia/Tehran',
				$7,$8)
			ON CONFLICT (id) DO NOTHING`,
			demoSeedID("payment", item.key, payment.key), orgID, expenseID, payment.amount, paymentMinor,
			payment.dayOffset, payment.method, demoSeedSubject); err != nil {
			return fmt.Errorf("expense %s payment %s: %w", item.key, payment.key, err)
		}
	}
	return nil
}

// demoDayOffset returns a due-date offset as a pointer, so an expense without a
// due date can store NULL instead of a zero offset.
func demoDayOffset(days int) *int { return &days }

// demoSeedID derives a stable UUID from the parts that identify a demo row.
func demoSeedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(demoSeedNamespace, []byte(strings.Join(parts, "|")))
}
