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

// demoSeedSubject is the uploader and account recorded on every pinned demo
// expense. demoFinanceSubject records the report corpus's bookkeeping rows
// (bills, rent and supplier transfers). Neither has an Orbit account, so
// neither can sign in; they only name demo rows.
const (
	demoSeedSubject        = "seed-demo"
	demoSeedSubjectName    = "دمو"
	demoFinanceSubject     = "seed-finance"
	demoFinanceSubjectName = "حسابداری"
)

// demoExpensePayment is one movement of money seeded against a demo expense.
// amount is Toman as entered; dayOffset counts days before the Tehran today.
// reference, note and the void fields are optional and stay unset on the
// pinned cases. An empty subject means demoSeedSubject.
type demoExpensePayment struct {
	key           string
	amount        string
	method        string
	dayOffset     int
	reference     string
	note          string
	subject       string
	voided        bool
	voidReason    string
	voidDayOffset int
}

// demoExpenseCase is one demo expense. total is Toman as entered, purchaseDay
// counts days before the Tehran today, and dueOffset counts days from it.
// The remaining fields are report-corpus extras the pinned cases leave zero:
// provider and account name corpus reference rows, an empty uploader
// means demoSeedSubject, and hour 0 keeps the pinned 10:00 purchase time.
type demoExpenseCase struct {
	key          string
	title        string
	category     string
	total        string
	purchaseDay  int
	dueOffset    *int
	payments     []demoExpensePayment
	quantity     *string
	quantityUnit string
	notes        string
	provider     string
	account      string
	uploader     string
	hour         int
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

// SeedDemoExpenses inserts the development expenses and their payments: the
// four pinned payment-state cases plus the report corpus, a deterministic
// year of demo expenses for the finance reports. It is idempotent: every row
// has a stable ID, and ON CONFLICT (id) DO NOTHING leaves an existing row
// alone. The seed never deletes or rewrites expense data. The demo subjects'
// display names are written through the identity port, never by this module
// touching an identity table.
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
		if err := subjects.SetDisplayName(ctx, demoFinanceSubject, demoFinanceSubjectName); err != nil {
			return fmt.Errorf("subject %s: %w", demoFinanceSubject, err)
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
	for _, account := range demoCorpusAccounts() {
		if err := seedDemoAccount(ctx, tx, orgID, account); err != nil {
			return err
		}
	}
	for _, provider := range demoCorpusProviders() {
		if err := seedDemoProvider(ctx, tx, orgID, provider); err != nil {
			return err
		}
	}
	for _, item := range demoExpenses {
		if err := seedDemoExpense(ctx, tx, orgID, item); err != nil {
			return err
		}
	}
	for _, item := range demoCorpusExpenses() {
		if err := seedDemoExpense(ctx, tx, orgID, item); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func seedDemoAccount(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, account demoAccount) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.accounts(id,org_id,holder_name,bank_name,account_ref)
		VALUES($1,$2,$3,$4,$5)
		ON CONFLICT (id) DO NOTHING`,
		demoSeedID("account", account.key), orgID, account.holder, account.bank, account.ref); err != nil {
		return fmt.Errorf("account %s: %w", account.key, err)
	}
	return nil
}

func seedDemoProvider(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, provider demoProvider) error {
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.providers(id,org_id,name,description,phone)
		VALUES($1,$2,$3,$4,$5)
		ON CONFLICT (id) DO NOTHING`,
		demoSeedID("provider", provider.key), orgID, provider.name, provider.description, provider.phone); err != nil {
		return fmt.Errorf("provider %s: %w", provider.key, err)
	}
	return nil
}

func seedDemoExpense(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, item demoExpenseCase) error {
	expenseID := demoSeedID("expense", item.key)
	// Use the API's conversion so a fractional Rial fails the seed instead of
	// being rounded or mis-scaled.
	totalMinor, err := toMinorUnits(item.total)
	if err != nil {
		return fmt.Errorf("expense %s amount: %w", item.key, err)
	}
	uploader := item.uploader
	if uploader == "" {
		uploader = demoSeedSubject
	}
	purchaseHour := item.hour
	if purchaseHour == 0 {
		purchaseHour = 10
	}
	var providerID, accountID uuid.NullUUID
	if item.provider != "" {
		providerID = uuid.NullUUID{UUID: demoSeedID("provider", item.provider), Valid: true}
	}
	if item.account != "" {
		accountID = uuid.NullUUID{UUID: demoSeedID("account", item.account), Valid: true}
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.expenses(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,quantity,quantity_unit,notes,purchase_at,uploader_subject,due_on,account_id,provider_id)
		VALUES($1,$2,$3,(SELECT id FROM expenses.expense_categories WHERE slug=$4 AND org_id=$2),'IRR','toman',$5,$6,$7,$8,$9,
			(((now() AT TIME ZONE 'Asia/Tehran')::date - $10::int) + make_interval(hours => $11::int)) AT TIME ZONE 'Asia/Tehran',
			$12,((now() AT TIME ZONE 'Asia/Tehran')::date - $10::int + $13::int),$14,$15)
		ON CONFLICT (id) DO NOTHING`,
		expenseID, orgID, item.title, item.category, item.total, totalMinor, item.quantity, demoNullString(item.quantityUnit), demoNullString(item.notes),
		item.purchaseDay, purchaseHour, uploader, item.dueOffset, accountID, providerID); err != nil {
		return fmt.Errorf("expense %s: %w", item.key, err)
	}
	for _, payment := range item.payments {
		paymentMinor, err := toMinorUnits(payment.amount)
		if err != nil {
			return fmt.Errorf("expense %s payment %s amount: %w", item.key, payment.key, err)
		}
		subject := payment.subject
		if subject == "" {
			subject = demoSeedSubject
		}
		var voidDayOffset *int
		var voidBySubject, voidReason *string
		if payment.voided {
			voidDayOffset = &payment.voidDayOffset
			voidBySubject = &subject
			voidReason = &payment.voidReason
		}
		closedMethod, ok := LegacyPaymentMethodIn(payment.method)
		if !ok {
			closedMethod = payment.method
		}
		paymentID := demoSeedID("payment", item.key, payment.key)
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.payments(id,org_id,direction,money_account_id,entered_amount,amount_minor_units,paid_at,method,reference,note,recorded_by_subject,voided_at,voided_by_subject,void_reason)
			VALUES($1,$2,'out',$3,$4,$5,
				(((now() AT TIME ZONE 'Asia/Tehran')::date - $6::int) + time '12:00') AT TIME ZONE 'Asia/Tehran',
				$7,$8,$9,$10,
				CASE WHEN $11::int IS NULL THEN NULL ELSE (((now() AT TIME ZONE 'Asia/Tehran')::date - $11::int) + time '15:00') AT TIME ZONE 'Asia/Tehran' END,
				CASE WHEN $11::int IS NULL THEN NULL ELSE $12 END,
				CASE WHEN $11::int IS NULL THEN NULL ELSE $13 END)
			ON CONFLICT (id) DO NOTHING`,
			paymentID, orgID, accountID, payment.amount, paymentMinor,
			payment.dayOffset, closedMethod, demoNullString(payment.reference), demoNullString(payment.note), subject,
			voidDayOffset, voidBySubject, voidReason); err != nil {
			return fmt.Errorf("expense %s payment %s: %w", item.key, payment.key, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO expenses.payment_allocations(id,org_id,payment_id,entry_id,amount_minor_units,recorded_by_subject)
			VALUES($1,$2,$3,$4,$5,$6)
			ON CONFLICT (payment_id, entry_id) DO NOTHING`,
			demoSeedID("payment_allocation", item.key, payment.key), orgID, paymentID, expenseID, paymentMinor, subject); err != nil {
			return fmt.Errorf("expense %s payment allocation %s: %w", item.key, payment.key, err)
		}
	}
	return nil
}

// demoDayOffset returns a due-date offset as a pointer, so an expense without a
// due date can store NULL instead of a zero offset.
func demoDayOffset(days int) *int { return &days }

// demoNullString stores an empty optional string as NULL rather than an empty
// string, so the seeded columns stay exactly as optional as their checks and
// filters expect.
func demoNullString(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

// demoSeedID derives a stable UUID from the parts that identify a demo row.
func demoSeedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(demoSeedNamespace, []byte(strings.Join(parts, "|")))
}
