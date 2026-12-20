package expenses

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// PreviewInventoryItemRefs carries deterministic inventory item IDs used when
// seeding line-item bills without importing the inventory package (ADR-052).
type PreviewInventoryItemRefs struct {
	WholeChickenID uuid.UUID
	ChickenThighID uuid.UUID
	FryingOilID    uuid.UUID
}

// SeedPreviewFinanceDepth idempotently enriches a seeded Fryto organization with
// realistic M2–M8 finance depth: opening account balances, healthy restaurant
// sales & refund volume, multi-site allocations, line-item bills, revision/void
// history, account reconciliations, cheque books, payment cheques (issued,
// cleared, bounced, due today), and guarantee cheques (held & overdue).
func SeedPreviewFinanceDepth(
	ctx context.Context,
	db *sql.DB,
	deps DemoSeedDeps,
	items PreviewInventoryItemRefs,
	referenceDate time.Time,
) error {
	if deps.Sites.QarenID == uuid.Nil || deps.Sites.SalmanID == uuid.Nil {
		return errors.New("seed preview finance depth: both Qaren and Salman site IDs are required")
	}
	ref := normalizeTehranDay(referenceDate)
	fixture := BuildFrytoFixtureAt(deps.Sites, ref)

	store := NewPostgresStore(db, deps.Subjects).
		WithPartyReader(deps.PartyRead).
		WithRates(deps.RateRead)

	catIDs, err := seedFrytoCategories(ctx, store, fixture.Categories)
	if err != nil {
		return fmt.Errorf("preview categories: %w", err)
	}
	accIDs, err := seedFrytoMoneyAccounts(ctx, store, fixture.MoneyAccounts)
	if err != nil {
		return fmt.Errorf("preview money accounts: %w", err)
	}

	partyByKey := make(map[string]FrytoPartySpec, len(fixture.Parties))
	for _, p := range fixture.Parties {
		partyByKey[p.Key] = p
	}

	if err := seedPreviewOpeningBalances(ctx, db, accIDs, ref); err != nil {
		return fmt.Errorf("preview opening balances: %w", err)
	}
	if err := seedPreviewEntries(ctx, store, deps.Sites, catIDs, accIDs, partyByKey, items, ref); err != nil {
		return fmt.Errorf("preview entries: %w", err)
	}
	if err := seedPreviewReconciliations(ctx, db, store, accIDs, ref); err != nil {
		return fmt.Errorf("preview reconciliations: %w", err)
	}
	if err := seedPreviewChequesAndGuarantees(ctx, store, deps.Sites, accIDs, partyByKey, ref); err != nil {
		return fmt.Errorf("preview cheques and guarantees: %w", err)
	}
	return nil
}

func seedPreviewOpeningBalances(ctx context.Context, db *sql.DB, accIDs map[string]uuid.UUID, ref time.Time) error {
	org := tenancy.MustOrg(ctx)
	openings := []struct {
		accountKey    string
		enteredAmount string
		title         string
	}{
		{"bank-saman", "280000000", "مانده افتتاحیه حساب جاری سامان"},
		{"card-mellat", "25000000", "مانده افتتاحیه کارت خرید ملت"},
		{"cash-qaren", "16000000", "مانده افتتاحیه صندوق نقدی قارن"},
		{"cash-salman", "18000000", "مانده افتتاحیه صندوق نقدی سلمان"},
		{"petty-qaren", "8000000", "مانده افتتاحیه تنخواه آشپزخانه قارن"},
		{"petty-salman", "8000000", "مانده افتتاحیه تنخواه شعبه سلمان"},
	}

	openedAt := tehranInstantAt(ref, 30, 8, 0)
	tx, err := database.BeginTx(ctx, db, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, op := range openings {
		accID, ok := accIDs[op.accountKey]
		if !ok {
			return fmt.Errorf("unknown account %q", op.accountKey)
		}
		minor, err := toMinorUnits(op.enteredAmount)
		if err != nil {
			return err
		}
		id := demoSeedID("preview|opening", op.accountKey)
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO expenses.expenses (
				id, org_id, type, record_status, purchase_at, entered_amount, amount_minor_units,
				posted_at, uploader_subject, account_id, currency_code, denomination_code, title, version
			)
			VALUES ($1, $2, 'opening', 'posted', $3, $4, $5, $3, $6, $7, 'IRR', 'toman', $8, 1)
			ON CONFLICT (id) DO NOTHING`,
			id, org, openedAt, op.enteredAmount, minor, demoFinanceSubject, accID, op.title,
		); err != nil {
			return fmt.Errorf("insert opening %q: %w", op.accountKey, err)
		}
	}
	return tx.Commit()
}

func seedPreviewEntries(
	ctx context.Context,
	store *PostgresStore,
	sites DemoSites,
	catIDs map[string]uuid.UUID,
	accIDs map[string]uuid.UUID,
	partyByKey map[string]FrytoPartySpec,
	items PreviewInventoryItemRefs,
	ref time.Time,
) error {
	protein := partyByKey["supplier-protein"]
	pack := partyByKey["supplier-pack"]

	salesCat := catIDs["sales-correction"]
	refundCat, hasRefund := catIDs["sales-refund"]
	if !hasRefund {
		refundCat = salesCat
	}
	marketingCat, hasMkt := catIDs["marketing-ads"]
	if !hasMkt {
		marketingCat = catIDs["rent"]
	}
	meatCat := catIDs["meat-poultry"]
	oilCat, hasOil := catIDs["oils-fats"]
	if !hasOil {
		oilCat = meatCat
	}

	// 1. Realistic sales inflows (making Fryto Food Cost ~25% and Net Profit positive).
	type previewSaleSpec struct {
		key, title, accKey, amount, method, refNo string
		siteID                                    uuid.UUID
		daysBack                                  int
	}
	sales := []previewSaleSpec{
		{"preview|sales|qaren-pos-w2", "فروش هفتگی کارتخوان شعبه قارن", "pos-qaren", "148000000", "card_on_pos", "POS-Q-W2", sites.QarenID, 15},
		{"preview|sales|qaren-cash-w3", "فروش نقدی هفته سوم شعبه قارن", "cash-qaren", "56000000", "cash", "CSH-Q-W3", sites.QarenID, 9},
		{"preview|sales|qaren-snapp-w4", "تسویه اسنپ‌فود شعبه قارن", "market-snappfood", "64000000", "marketplace", "SNP-Q-W4", sites.QarenID, 3},
		{"preview|sales|salman-pos-w2", "فروش هفتگی کارتخوان شعبه سلمان", "pos-salman", "124000000", "card_on_pos", "POS-S-W2", sites.SalmanID, 14},
		{"preview|sales|salman-pos-w4", "فروش پایان ماه کارتخوان شعبه سلمان", "pos-salman", "72000000", "card_on_pos", "POS-S-W4", sites.SalmanID, 2},
		{"preview|sales|salman-cash-w3", "فروش نقدی هفته سوم شعبه سلمان", "cash-salman", "44000000", "cash", "CSH-S-W3", sites.SalmanID, 7},
	}
	for _, s := range sales {
		id := demoSeedID("entry", s.key)
		if _, err := store.Entry(ctx, id.String()); err == nil {
			continue
		} else if !errors.Is(err, ErrExpenseNotFound) {
			return err
		}
		accID := accIDs[s.accKey]
		siteID := s.siteID
		minor, err := toMinorUnits(s.amount)
		if err != nil {
			return err
		}
		at := tehranInstantAt(ref, s.daysBack, 22, 30)
		title := s.title
		refNo := s.refNo
		if err := store.InsertEntry(ctx, EntryInsert{
			ID:               id,
			Type:             EntryTypeIn,
			Title:            &title,
			CategoryID:       salesCat,
			EnteredAmount:    s.amount,
			AmountMinorUnits: minor,
			OccurredAt:       at,
			AccountID:        &accID,
			SiteID:           &siteID,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: &ImmediateEntryPaymentInput{
				ID:               demoSeedID("payment", s.key, "imm"),
				MoneyAccountID:   accID,
				SiteID:           &siteID,
				EnteredAmount:    s.amount,
				AmountMinorUnits: minor,
				Method:           s.method,
				PaidAt:           at.Add(5 * time.Minute),
				Reference:        &refNo,
				IdempotencyKey:   "seed:" + s.key,
				ActorSubject:     demoFinanceSubject,
			},
		}); err != nil {
			return fmt.Errorf("insert preview sale %q: %w", s.key, err)
		}
	}

	// 2. Sales refund entry (exercises P&L Sales Refunds section).
	refundID := demoSeedID("entry", "preview|sales|refund-qaren")
	if _, err := store.Entry(ctx, refundID.String()); errors.Is(err, ErrExpenseNotFound) {
		accID := accIDs["pos-qaren"]
		siteID := sites.QarenID
		minor, _ := toMinorUnits("3500000")
		at := tehranInstantAt(ref, 4, 18, 15)
		title := "مرجوعی و استرداد سفارش شرکتی قارن"
		refNo := "REF-Q-104"
		if err := store.InsertEntry(ctx, EntryInsert{
			ID:               refundID,
			Type:             EntryTypeOut,
			Title:            &title,
			CategoryID:       refundCat,
			EnteredAmount:    "3500000",
			AmountMinorUnits: minor,
			OccurredAt:       at,
			AccountID:        &accID,
			SiteID:           &siteID,
			UploaderSubject:  demoFinanceSubject,
			ImmediatePayment: &ImmediateEntryPaymentInput{
				ID:               demoSeedID("payment", "preview|sales|refund-qaren", "imm"),
				MoneyAccountID:   accID,
				SiteID:           &siteID,
				EnteredAmount:    "3500000",
				AmountMinorUnits: minor,
				Method:           "card_to_card",
				PaidAt:           at.Add(5 * time.Minute),
				Reference:        &refNo,
				IdempotencyKey:   "seed:preview|sales|refund-qaren",
				ActorSubject:     demoFinanceSubject,
			},
		}); err != nil {
			return fmt.Errorf("insert preview refund: %w", err)
		}
	}

	// 3. Multi-site split expense (60% Qaren / 40% Salman).
	splitID := demoSeedID("entry", "preview|split|marketing")
	if _, err := store.Entry(ctx, splitID.String()); errors.Is(err, ErrExpenseNotFound) {
		accID := accIDs["bank-saman"]
		minor, _ := toMinorUnits("12000000")
		at := tehranInstantAt(ref, 6, 13, 0)
		title := "تبلیغات مشترک اینستاگرام و بنر شعب"
		refNo := "TRF-MKT-6040"
		if err := store.InsertEntry(ctx, EntryInsert{
			ID:               splitID,
			Type:             EntryTypeOut,
			Title:            &title,
			CategoryID:       marketingCat,
			EnteredAmount:    "12000000",
			AmountMinorUnits: minor,
			OccurredAt:       at,
			AccountID:        &accID,
			SiteID:           &sites.QarenID,
			UploaderSubject:  demoFinanceSubject,
			Allocations: []EntryAllocation{
				{SiteID: sites.QarenID.String(), BasisPoints: 6000},
				{SiteID: sites.SalmanID.String(), BasisPoints: 4000},
			},
			ImmediatePayment: &ImmediateEntryPaymentInput{
				ID:               demoSeedID("payment", "preview|split|marketing", "imm"),
				MoneyAccountID:   accID,
				EnteredAmount:    "12000000",
				AmountMinorUnits: minor,
				Method:           "bank_transfer",
				PaidAt:           at.Add(10 * time.Minute),
				Reference:        &refNo,
				IdempotencyKey:   "seed:preview|split|marketing",
				ActorSubject:     demoFinanceSubject,
			},
		}); err != nil {
			return fmt.Errorf("insert preview split entry: %w", err)
		}
	}

	// 4. Multi-line item-linked purchase bill (expense_lines).
	lineBillID := demoSeedID("entry", "preview|lines|protein-oil")
	if _, err := store.Entry(ctx, lineBillID.String()); errors.Is(err, ErrExpenseNotFound) {
		minor, _ := toMinorUnits("18400000")
		at := tehranInstantAt(ref, 2, 10, 0)
		dueOn := tehranDateAt(ref, 5)
		title := "فاکتور تجمیعی مرغ و روغن قارن (با ریز اقلام)"
		qarenStr := sites.QarenID.String()
		meatCatStr := meatCat.String()
		oilCatStr := oilCat.String()
		var wholeIDStr, thighIDStr, oilIDStr *string
		if items.WholeChickenID != uuid.Nil {
			s := items.WholeChickenID.String()
			wholeIDStr = &s
		}
		if items.ChickenThighID != uuid.Nil {
			s := items.ChickenThighID.String()
			thighIDStr = &s
		}
		if items.FryingOilID != uuid.Nil {
			s := items.FryingOilID.String()
			oilIDStr = &s
		}
		if err := store.InsertEntry(ctx, EntryInsert{
			ID:                  lineBillID,
			Type:                EntryTypeOut,
			Title:               &title,
			CategoryID:          meatCat,
			EnteredAmount:       "18400000",
			AmountMinorUnits:    minor,
			OccurredAt:          at,
			DueOn:               &dueOn,
			ProviderID:          &protein.ID,
			CounterpartyPartyID: &protein.ID,
			SiteID:              &sites.QarenID,
			UploaderSubject:     demoFinanceSubject,
			Lines: []ExpenseLine{
				{
					ID:          demoSeedID("line", "preview|lines|1").String(),
					ItemID:      wholeIDStr,
					CategoryID:  &meatCatStr,
					SiteID:      &qarenStr,
					Description: "مرغ کامل تازه (۱۰۰ کیلوگرم)",
					Quantity:    100,
					UnitPrice:   92000,
					TotalPrice:  9200000,
				},
				{
					ID:          demoSeedID("line", "preview|lines|2").String(),
					ItemID:      thighIDStr,
					CategoryID:  &meatCatStr,
					SiteID:      &qarenStr,
					Description: "ران مرغ بدون استخوان (۵۰ کیلوگرم)",
					Quantity:    50,
					UnitPrice:   112000,
					TotalPrice:  5600000,
				},
				{
					ID:          demoSeedID("line", "preview|lines|3").String(),
					ItemID:      oilIDStr,
					CategoryID:  &oilCatStr,
					SiteID:      &qarenStr,
					Description: "روغن سرخ‌کردنی آفتابگردان (۴۰ لیتر)",
					Quantity:    40,
					UnitPrice:   90000,
					TotalPrice:  3600000,
				},
			},
		}); err != nil {
			return fmt.Errorf("insert preview line-item bill: %w", err)
		}
	}

	// 5. Edited entry (version 2) & voided entry (for History & Restore).
	editedID := demoSeedID("entry", "preview|history|edited")
	if existing, err := store.Entry(ctx, editedID.String()); errors.Is(err, ErrExpenseNotFound) {
		accID := accIDs["card-mellat"]
		minor, _ := toMinorUnits("1850000")
		at := tehranInstantAt(ref, 8, 12, 0)
		title := "خرید ملزومات بسته‌بندی (ثبت اولیه)"
		if err := store.InsertEntry(ctx, EntryInsert{
			ID:                  editedID,
			Type:                EntryTypeOut,
			Title:               &title,
			CategoryID:          catIDs["packaging"],
			EnteredAmount:       "1850000",
			AmountMinorUnits:    minor,
			OccurredAt:          at,
			AccountID:           &accID,
			ProviderID:          &pack.ID,
			CounterpartyPartyID: &pack.ID,
			SiteID:              &sites.QarenID,
			UploaderSubject:     demoSeedSubject,
		}); err != nil {
			return fmt.Errorf("insert preview edited entry: %w", err)
		}
		existing, err = store.Entry(ctx, editedID.String())
		if err != nil {
			return err
		}
		if existing.Version == 1 {
			newTitle := "خرید ملزومات بسته‌بندی (اصلاح‌شده پس از تطبیق فاکتور)"
			newEntered := "2150000"
			newMinor, _ := toMinorUnits(newEntered)
			packCat := catIDs["packaging"]
			if err := store.UpdateEntry(ctx, EntryUpdate{
				ID:               editedID,
				Title:            &newTitle,
				CategoryID:       &packCat,
				EnteredAmount:    newEntered,
				AmountMinorUnits: newMinor,
				OccurredAt:       at,
				Actor:            demoFinanceSubject,
				ExpectedVersion:  existing.Version,
			}); err != nil {
				return fmt.Errorf("update preview edited entry: %w", err)
			}
		}
	} else if err != nil {
		return err
	}

	voidedID := demoSeedID("entry", "preview|history|voided")
	if _, err := store.Entry(ctx, voidedID.String()); errors.Is(err, ErrExpenseNotFound) {
		minor, _ := toMinorUnits("950000")
		at := tehranInstantAt(ref, 10, 11, 0)
		title := "ثبت تکراری هزینه پیک (باطل‌شده)"
		if err := store.InsertEntry(ctx, EntryInsert{
			ID:               voidedID,
			Type:             EntryTypeOut,
			Title:            &title,
			CategoryID:       catIDs["logistics"],
			EnteredAmount:    "950000",
			AmountMinorUnits: minor,
			OccurredAt:       at,
			SiteID:           &sites.SalmanID,
			UploaderSubject:  demoSeedSubject,
		}); err != nil {
			return fmt.Errorf("insert preview voided entry: %w", err)
		}
		if err := store.VoidEntry(ctx, VoidExpenseInput{
			ID:     voidedID,
			Actor:  demoFinanceSubject,
			Reason: demoStrPtr("ثبت تکراری توسط کاربر"),
		}); err != nil {
			return fmt.Errorf("void preview entry: %w", err)
		}
	}

	return nil
}

func seedPreviewReconciliations(
	ctx context.Context,
	db *sql.DB,
	store *PostgresStore,
	accIDs map[string]uuid.UUID,
	ref time.Time,
) error {
	org := tenancy.MustOrg(ctx)
	balances, err := store.ListMoneyAccountBalances(ctx, nil)
	if err != nil {
		return err
	}
	balByID := make(map[string]int64, len(balances))
	for _, b := range balances {
		balByID[b.AccountID.String()] = b.BalanceMinorUnits
	}

	type recSpec struct {
		key        string
		accountKey string
		daysBack   int
		diffMinor  int64
		reason     *string
	}
	specs := []recSpec{
		{
			key:        "preview|rec|bank-saman",
			accountKey: "bank-saman",
			daysBack:   1,
			diffMinor:  0,
		},
		{
			key:        "preview|rec|pos-qaren",
			accountKey: "pos-qaren",
			daysBack:   2,
			diffMinor:  0,
		},
		{
			key:        "preview|rec|cash-qaren",
			accountKey: "cash-qaren",
			daysBack:   3,
			diffMinor:  -1500000, // -150,000 Toman
			reason:     demoStrPtr("کسری جزئی صندوق شیفت شب قارن در شمارش نقدی"),
		},
	}

	for _, spec := range specs {
		recID := demoSeedID("reconciliation", spec.key)
		var exists int
		err := db.QueryRowContext(ctx, `SELECT 1 FROM expenses.reconciliations WHERE org_id=$1 AND id=$2`, org, recID).Scan(&exists)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		accID := accIDs[spec.accountKey]
		at := tehranInstantAt(ref, spec.daysBack, 23, 0)
		counted := balByID[accID.String()] + spec.diffMinor
		entryID := demoSeedID("reconciliation-entry", spec.key)
		if _, err := store.ReconcileMoneyAccount(ctx, ReconcileMoneyAccountInput{
			ID:                  &recID,
			EntryID:             &entryID,
			ReconciledAt:        &at,
			MoneyAccountID:      accID,
			CountedBalanceMinor: counted,
			Reason:              spec.reason,
			ActorSubject:        demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("reconcile %q: %w", spec.accountKey, err)
		}
	}
	return nil
}

func seedPreviewChequesAndGuarantees(
	ctx context.Context,
	store *PostgresStore,
	sites DemoSites,
	accIDs map[string]uuid.UUID,
	partyByKey map[string]FrytoPartySpec,
	ref time.Time,
) error {
	samanID := accIDs["bank-saman"]
	protein := partyByKey["supplier-protein"]
	pack := partyByKey["supplier-pack"]
	arta := partyByKey["supplier-arta"]
	bazaar := partyByKey["supplier-bazaar"]
	landlord := partyByKey["landlord-qaren"]

	// 1. Cheque Books (2 books on bank-saman).
	book1ID := demoSeedID("cheque-book", "preview|saman|1405-a")
	if _, err := store.GetChequeBook(ctx, book1ID); errors.Is(err, ErrChequeBookNotFound) {
		if _, err := store.CreateChequeBook(ctx, ChequeBookCreateInput{
			ID:             book1ID,
			MoneyAccountID: samanID,
			BankCode:       "056",
			Series:         "1405-A",
			FirstSerial:    100101,
			LeafCount:      10,
			ReceivedOn:     tehranDateAt(ref, -25),
			Branch:         demoStrPtr("شعبه مرکزی ساری"),
			Note:           demoStrPtr("دسته چک جاری سامان برای پرداخت به تامین‌کنندگان"),
			ActorSubject:   demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create cheque book 1: %w", err)
		}
	} else if err != nil {
		return err
	}

	book2ID := demoSeedID("cheque-book", "preview|saman|1405-b")
	if _, err := store.GetChequeBook(ctx, book2ID); errors.Is(err, ErrChequeBookNotFound) {
		if _, err := store.CreateChequeBook(ctx, ChequeBookCreateInput{
			ID:             book2ID,
			MoneyAccountID: samanID,
			BankCode:       "056",
			Series:         "1405-B",
			FirstSerial:    200101,
			LeafCount:      5,
			ReceivedOn:     tehranDateAt(ref, -10),
			Branch:         demoStrPtr("شعبه مرکزی ساری"),
			Note:           demoStrPtr("دسته چک ذخیره و تضمین"),
			ActorSubject:   demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create cheque book 2: %w", err)
		}
	} else if err != nil {
		return err
	}

	// 2. Payment Cheques covering issued/received/cleared/bounced/due-today.
	sayad := func(suffix string) *string {
		s := "140500000000" + suffix
		return &s
	}

	// 2a. Issued cheque delivered, due in +2 days.
	chqIssuedDueID := demoSeedID("cheque", "preview|issued|due-soon")
	chqDue, err := store.GetCheque(ctx, chqIssuedDueID)
	if errors.Is(err, ErrChequeNotFound) {
		chqDue, err = store.CreateCheque(ctx, ChequeCreateInput{
			ID:               chqIssuedDueID,
			Direction:        ChequeDirectionIssued,
			Purpose:          ChequePurposePayment,
			SayadID:          sayad("1001"),
			Serial:           "100150",
			BankCode:         "056",
			Branch:           demoStrPtr("ساری مرکزی"),
			MoneyAccountID:   &samanID,
			PayeePartyID:     &protein.ID,
			AmountMinorUnits: 185000000, // 18.5M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -10),
			DueDate:          tehranDateAt(ref, 2),
			OccurredAt:       tehranInstantAt(ref, 10, 11, 0),
			Note:             demoStrPtr("بابت خرید مرغ ماهانه پروتئین پگاه"),
			ActorSubject:     demoFinanceSubject,
		})
		if err != nil {
			return fmt.Errorf("create issued due cheque: %w", err)
		}
	} else if err != nil {
		return err
	}
	if chqDue.Status == ChequeStatusDrafted {
		if chqDue, err = store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqIssuedDueID,
			Kind:         ChequeEventRegister,
			SayadID:      sayad("1001"),
			OccurredAt:   tehranInstantAt(ref, 10, 11, 5),
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("register issued due cheque: %w", err)
		}
	}
	if chqDue.Status == ChequeStatusRegistered {
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqIssuedDueID,
			Kind:         ChequeEventDeliver,
			OccurredAt:   tehranInstantAt(ref, 9, 15, 0),
			PartyID:      &protein.ID,
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("deliver issued due cheque: %w", err)
		}
	}

	// 2b. Issued cheque cleared.
	chqIssuedClearedID := demoSeedID("cheque", "preview|issued|cleared")
	if _, err := store.GetCheque(ctx, chqIssuedClearedID); errors.Is(err, ErrChequeNotFound) {
		if _, err := store.CreateCheque(ctx, ChequeCreateInput{
			ID:               chqIssuedClearedID,
			Direction:        ChequeDirectionIssued,
			Purpose:          ChequePurposePayment,
			SayadID:          sayad("1002"),
			Serial:           "100151",
			BankCode:         "056",
			Branch:           demoStrPtr("ساری مرکزی"),
			MoneyAccountID:   &samanID,
			PayeePartyID:     &pack.ID,
			AmountMinorUnits: 120000000, // 12M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -20),
			DueDate:          tehranDateAt(ref, -5),
			OccurredAt:       tehranInstantAt(ref, 20, 10, 0),
			Note:             demoStrPtr("تسویه فاکتور بسته‌بندی نوین"),
			ActorSubject:     demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create issued cleared cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqIssuedClearedID,
			Kind:         ChequeEventRegister,
			SayadID:      sayad("1002"),
			OccurredAt:   tehranInstantAt(ref, 20, 10, 5),
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("register cleared cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqIssuedClearedID,
			Kind:         ChequeEventDeliver,
			OccurredAt:   tehranInstantAt(ref, 19, 12, 0),
			PartyID:      &pack.ID,
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("deliver cleared cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:       chqIssuedClearedID,
			Kind:           ChequeEventClear,
			OccurredAt:     tehranInstantAt(ref, 5, 14, 0),
			MoneyAccountID: &samanID,
			ActorSubject:   demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("clear issued cheque: %w", err)
		}
	} else if err != nil {
		return err
	}

	// 2c. Issued cheque bounced (exercises bounce follow-up & discrepancy view).
	chqBouncedID := demoSeedID("cheque", "preview|issued|bounced")
	if _, err := store.GetCheque(ctx, chqBouncedID); errors.Is(err, ErrChequeNotFound) {
		if _, err := store.CreateCheque(ctx, ChequeCreateInput{
			ID:               chqBouncedID,
			Direction:        ChequeDirectionIssued,
			Purpose:          ChequePurposePayment,
			SayadID:          sayad("1003"),
			Serial:           "100152",
			BankCode:         "056",
			Branch:           demoStrPtr("ساری مرکزی"),
			MoneyAccountID:   &samanID,
			PayeePartyID:     &arta.ID,
			AmountMinorUnits: 95000000, // 9.5M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -18),
			DueDate:          tehranDateAt(ref, -3),
			OccurredAt:       tehranInstantAt(ref, 18, 11, 0),
			Note:             demoStrPtr("چک تعمیرات تجهیزات آرتا"),
			ActorSubject:     demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create bounced cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqBouncedID,
			Kind:         ChequeEventRegister,
			SayadID:      sayad("1003"),
			OccurredAt:   tehranInstantAt(ref, 18, 11, 5),
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("register bounced cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqBouncedID,
			Kind:         ChequeEventDeliver,
			OccurredAt:   tehranInstantAt(ref, 17, 10, 0),
			PartyID:      &arta.ID,
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("deliver bounced cheque: %w", err)
		}
		bounceDate := tehranDateAt(ref, -3)
		followUpOn := tehranDateAt(ref, 1)
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqBouncedID,
			Kind:         ChequeEventBounce,
			OccurredAt:   tehranInstantAt(ref, 3, 13, 0),
			BounceDate:   &bounceDate,
			Reason:       demoStrPtr("نقص امضا / عدم تطابق تاریخ حروفی"),
			FollowUpNote: demoStrPtr("هماهنگی برای صدور چک جایگزین"),
			FollowUpOn:   &followUpOn,
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("bounce issued cheque: %w", err)
		}
	} else if err != nil {
		return err
	}

	// 2d. Received cheque due TODAY (triggers received_due_today_undeposited reminder!).
	chqRecvTodayID := demoSeedID("cheque", "preview|received|due-today")
	if _, err := store.GetCheque(ctx, chqRecvTodayID); errors.Is(err, ErrChequeNotFound) {
		if _, err := store.CreateCheque(ctx, ChequeCreateInput{
			ID:               chqRecvTodayID,
			Direction:        ChequeDirectionReceived,
			Purpose:          ChequePurposePayment,
			SayadID:          sayad("2001"),
			Serial:           "774201",
			BankCode:         "012",
			Branch:           demoStrPtr("ملت شعبه بلوار خزر"),
			DrawerPartyID:    &bazaar.ID,
			AmountMinorUnits: 140000000, // 14M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -12),
			DueDate:          tehranDateAt(ref, 0),
			OccurredAt:       tehranInstantAt(ref, 12, 16, 0),
			Note:             demoStrPtr("چک دریافتی بابت بازگشت بستانکاری سفارش سازمانی"),
			ActorSubject:     demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create received due-today cheque: %w", err)
		}
	} else if err != nil {
		return err
	}

	// 2e. Received cheque confirmed & deposited.
	chqRecvDepID := demoSeedID("cheque", "preview|received|deposited")
	if _, err := store.GetCheque(ctx, chqRecvDepID); errors.Is(err, ErrChequeNotFound) {
		if _, err := store.CreateCheque(ctx, ChequeCreateInput{
			ID:               chqRecvDepID,
			Direction:        ChequeDirectionReceived,
			Purpose:          ChequePurposePayment,
			SayadID:          sayad("2002"),
			Serial:           "774202",
			BankCode:         "017",
			Branch:           demoStrPtr("ملی شعبه مرکزی"),
			DrawerPartyID:    &protein.ID,
			AmountMinorUnits: 110000000, // 11M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -15),
			DueDate:          tehranDateAt(ref, -1),
			OccurredAt:       tehranInstantAt(ref, 15, 14, 0),
			Note:             demoStrPtr("چک دریافتی خوابانده‌شده به حساب سامان"),
			ActorSubject:     demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create received deposited cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:     chqRecvDepID,
			Kind:         ChequeEventConfirm,
			OccurredAt:   tehranInstantAt(ref, 14, 11, 0),
			ActorSubject: demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("confirm received cheque: %w", err)
		}
		if _, err := store.TransitionCheque(ctx, ChequeTransitionInput{
			ChequeID:       chqRecvDepID,
			Kind:           ChequeEventDeposit,
			OccurredAt:     tehranInstantAt(ref, 1, 10, 0),
			MoneyAccountID: &samanID,
			ActorSubject:   demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("deposit received cheque: %w", err)
		}
	} else if err != nil {
		return err
	}

	// 3. Guarantee Cheques (1 active rent deposit + 1 overdue contract guarantee).
	guarRentID := demoSeedID("guarantee", "preview|rent-qaren")
	if _, err := store.GetGuarantee(ctx, guarRentID); errors.Is(err, ErrGuaranteeNotFound) || errors.Is(err, ErrChequeNotFound) {
		if _, err := store.CreateGuarantee(ctx, GuaranteeCreateInput{
			ID:               guarRentID,
			Direction:        ChequeDirectionIssued,
			PartyID:          landlord.ID,
			Reason:           GuaranteeReasonRentDeposit,
			ExpectedReturnOn: tehranDateAt(ref, 180),
			SayadID:          sayad("3001"),
			Serial:           "200105",
			BankCode:         "056",
			Branch:           demoStrPtr("ساری مرکزی"),
			MoneyAccountID:   &samanID,
			SiteID:           &sites.QarenID,
			AmountMinorUnits: 1500000000, // 150M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -30),
			DueDate:          tehranDateAt(ref, 180),
			OccurredAt:       tehranInstantAt(ref, 30, 10, 0),
			Note:             demoStrPtr("چک تضمین اجاره‌نامه شعبه قارن"),
			ActorSubject:     demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create rent guarantee cheque: %w", err)
		}
	} else if err != nil {
		return err
	}

	guarOverdueID := demoSeedID("guarantee", "preview|contract-overdue")
	if _, err := store.GetGuarantee(ctx, guarOverdueID); errors.Is(err, ErrGuaranteeNotFound) || errors.Is(err, ErrChequeNotFound) {
		if _, err := store.CreateGuarantee(ctx, GuaranteeCreateInput{
			ID:               guarOverdueID,
			Direction:        ChequeDirectionIssued,
			PartyID:          arta.ID,
			Reason:           GuaranteeReasonContract,
			ExpectedReturnOn: tehranDateAt(ref, -5), // overdue!
			SayadID:          sayad("3002"),
			Serial:           "200106",
			BankCode:         "056",
			Branch:           demoStrPtr("ساری مرکزی"),
			MoneyAccountID:   &samanID,
			SiteID:           &sites.SalmanID,
			AmountMinorUnits: 450000000, // 45M Toman
			Currency:         "IRR",
			IssueDate:        tehranDateAt(ref, -45),
			DueDate:          tehranDateAt(ref, -5),
			OccurredAt:       tehranInstantAt(ref, 30, 12, 0),
			Note:             demoStrPtr("چک حسن انجام تعهدات تجهیز آشپزخانه (سررسید برگشت گذشته)"),
			ActorSubject:     demoFinanceSubject,
		}); err != nil {
			return fmt.Errorf("create overdue guarantee cheque: %w", err)
		}
	} else if err != nil {
		return err
	}

	return nil
}
