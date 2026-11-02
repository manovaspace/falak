package receipts

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// demoSeedNamespace keeps the demo IDs stable, so running the seed again finds
// the rows it wrote earlier instead of adding copies.
var demoSeedNamespace = uuid.MustParse("6a34b7d1-9e2c-4f58-8d17-2f0c5b9e4a63")

// demoSeedSubject is the uploader and payer recorded on every demo receipt. It
// has no Orbit account, so it cannot sign in; it only names demo rows.
const (
	demoSeedSubject     = "seed-demo"
	demoSeedSubjectName = "دمو"
)

// demoReceiptPayment is one movement of money seeded against a demo receipt.
// amount is Toman as entered; dayOffset counts days before the Tehran today.
type demoReceiptPayment struct {
	key       string
	amount    string
	method    string
	dayOffset int
}

// demoReceiptCase is one demo receipt. total is Toman as entered, purchaseDay
// counts days before the Tehran today, and dueOffset counts days from it.
type demoReceiptCase struct {
	key         string
	title       string
	category    string
	total       string
	purchaseDay int
	dueOffset   *int
	payments    []demoReceiptPayment
}

// demoReceipts covers the four payment states the UI renders: paid, unpaid with
// a future due date, partially paid, and overdue. Every receipt is file-less,
// which migration 00012 allows, so the seed uploads nothing to object storage.
var demoReceipts = []demoReceiptCase{
	{
		key:         "paid",
		title:       "خرید مواد اولیه از بازار",
		category:    "ingredients",
		total:       "4500000",
		purchaseDay: 8,
		payments: []demoReceiptPayment{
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
		payments: []demoReceiptPayment{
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
		payments: []demoReceiptPayment{
			{key: "overdue-cash", amount: "2400000", method: "cash", dayOffset: 18},
		},
	},
}

// SeedDemoReceipts inserts four development receipts and their payments. It is
// idempotent: every row has a stable ID, and ON CONFLICT (id) DO NOTHING leaves
// an existing row alone. The seed never deletes or rewrites receipt data. The
// demo subject's display name is written through the identity port, never by
// this module touching an identity table.
func SeedDemoReceipts(ctx context.Context, db *sql.DB, subjects SubjectWriter) error {
	if err := seedDemoReceipts(ctx, db, subjects); err != nil {
		return fmt.Errorf("seed demo receipts: %w", err)
	}
	return nil
}

func seedDemoReceipts(ctx context.Context, db *sql.DB, subjects SubjectWriter) error {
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
	for _, item := range demoReceipts {
		if err := seedDemoReceipt(ctx, tx, orgID, item); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func seedDemoReceipt(ctx context.Context, tx *sql.Tx, orgID uuid.UUID, item demoReceiptCase) error {
	receiptID := demoSeedID("receipt", item.key)
	// Use the API's conversion so a fractional Rial fails the seed instead of
	// being rounded or mis-scaled.
	totalMinor, err := toMinorUnits(item.total)
	if err != nil {
		return fmt.Errorf("receipt %s amount: %w", item.key, err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO receipts.receipts(id,org_id,title,category_id,currency_code,denomination_code,entered_amount,amount_minor_units,purchase_at,uploader_subject,due_on)
		VALUES($1,$2,$3,(SELECT id FROM receipts.receipt_categories WHERE slug=$4 AND org_id=$2),'IRR','toman',$5,$6,
			((now() AT TIME ZONE 'Asia/Tehran')::date - $7::int + time '10:00') AT TIME ZONE 'Asia/Tehran',
			$8,(now() AT TIME ZONE 'Asia/Tehran')::date + $9::int)
		ON CONFLICT (id) DO NOTHING`,
		receiptID, orgID, item.title, item.category, item.total, totalMinor, item.purchaseDay, demoSeedSubject, item.dueOffset); err != nil {
		return fmt.Errorf("receipt %s: %w", item.key, err)
	}
	for _, payment := range item.payments {
		paymentMinor, err := toMinorUnits(payment.amount)
		if err != nil {
			return fmt.Errorf("receipt %s payment %s amount: %w", item.key, payment.key, err)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO receipts.receipt_payments(id,org_id,receipt_id,entered_amount,amount_minor_units,paid_at,method,recorded_by_subject)
			VALUES($1,$2,$3,$4,$5,
				((now() AT TIME ZONE 'Asia/Tehran')::date - $6::int + time '12:00') AT TIME ZONE 'Asia/Tehran',
				$7,$8)
			ON CONFLICT (id) DO NOTHING`,
			demoSeedID("payment", item.key, payment.key), orgID, receiptID, payment.amount, paymentMinor,
			payment.dayOffset, payment.method, demoSeedSubject); err != nil {
			return fmt.Errorf("receipt %s payment %s: %w", item.key, payment.key, err)
		}
	}
	return nil
}

// demoDayOffset returns a due-date offset as a pointer, so a receipt without a
// due date can store NULL instead of a zero offset.
func demoDayOffset(days int) *int { return &days }

// demoSeedID derives a stable UUID from the parts that identify a demo row.
func demoSeedID(parts ...string) uuid.UUID {
	return uuid.NewSHA1(demoSeedNamespace, []byte(strings.Join(parts, "|")))
}
