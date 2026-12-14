package expenses

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	"github.com/manovaspace/orbit-auth/tenancy"
)

type testSeedSiteAdapter struct{ store *structure.PostgresStore }

func (a testSeedSiteAdapter) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}

func (a testSeedSiteAdapter) SiteNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return (testStructureSiteReader{store: a.store}).SiteNames(ctx, ids)
}

type testSeedPartyAdapter struct{ store *parties.PostgresStore }

func (a testSeedPartyAdapter) EnsureSeedParty(ctx context.Context, spec FrytoPartySpec) error {
	_, err := a.store.GetParty(ctx, spec.ID)
	if err == nil {
		return nil
	}
	if !errors.Is(err, parties.ErrNotFound) {
		return err
	}
	roles := make([]parties.RoleInput, 0, len(spec.Roles))
	for _, r := range spec.Roles {
		roles = append(roles, parties.RoleInput{
			Role:  parties.PartyRole(r.Role),
			Since: r.Since,
			Until: r.Until,
		})
	}
	details := make([]parties.PaymentDetailInput, 0, len(spec.PaymentDetails))
	for _, pd := range spec.PaymentDetails {
		id := pd.ID
		details = append(details, parties.PaymentDetailInput{
			ID:           &id,
			Kind:         parties.PaymentDetailKind(pd.Kind),
			Value:        pd.Value,
			BankCode:     pd.BankCode,
			HolderName:   pd.HolderName,
			IsDefault:    pd.IsDefault,
			ActorSubject: demoFinanceSubject,
		})
	}
	engagements := make([]parties.EngagementInput, 0, len(spec.Engagements))
	for _, eg := range spec.Engagements {
		engagements = append(engagements, parties.EngagementInput{
			SiteID:       eg.SiteID,
			Type:         parties.EngagementType(eg.Type),
			Label:        eg.Label,
			Position:     eg.Position,
			StartsOn:     eg.StartsOn,
			ActorSubject: demoFinanceSubject,
		})
	}
	_, err = a.store.CreateParty(ctx, parties.CreatePartyInput{
		ID:             &spec.ID,
		Kind:           parties.PartyKind(spec.Kind),
		DisplayName:    spec.DisplayName,
		FirstName:      spec.FirstName,
		LastName:       spec.LastName,
		NationalCode:   spec.NationalCode,
		Mobile:         spec.Mobile,
		Description:    spec.Description,
		Roles:          roles,
		PaymentDetails: details,
		Engagements:    engagements,
		ActorSubject:   demoFinanceSubject,
	})
	return err
}

func (a testSeedPartyAdapter) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.PartyExists(ctx, id)
}

func (a testSeedPartyAdapter) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return a.store.PartyNames(ctx, ids)
}

func (a testSeedPartyAdapter) SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error) {
	return a.store.SearchPartyIDs(ctx, query)
}

func (a testSeedPartyAdapter) PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]PartyRole, error) {
	raw, err := a.store.PartyRoles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]PartyRole, len(raw))
	for id, roles := range raw {
		mapped := make([]PartyRole, len(roles))
		for i, r := range roles {
			mapped[i] = PartyRole(r)
		}
		out[id] = mapped
	}
	return out, nil
}

func (a testSeedPartyAdapter) PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error) {
	return a.store.PartyPaymentDetailBelongsToParty(ctx, partyID, detailID)
}

type testSeedRateAdapter struct{ store *rates.PostgresStore }

func (a testSeedRateAdapter) EnsureSeedManualQuote(ctx context.Context, q FrytoRateQuoteSpec) error {
	_, err := a.store.InsertManualQuote(ctx, rates.ManualQuoteInput{
		UnitCode:  q.UnitCode,
		RateInIRR: q.RateInIRR,
		QuotedAt:  q.QuotedAt,
		Actor:     q.Actor,
		Reason:    q.Reason,
	})
	if errors.Is(err, rates.ErrQuoteConflict) {
		return nil
	}
	return err
}

func (a testSeedRateAdapter) ListReferenceUnits(ctx context.Context) ([]ValuationUnit, error) {
	rows, err := a.store.ListReferenceUnits(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]ValuationUnit, 0, len(rows))
	for _, r := range rows {
		out = append(out, ValuationUnit{
			Code: r.Code, Name: r.Name, Kind: r.Kind, Decimals: r.Decimals,
		})
	}
	return out, nil
}

func (a testSeedRateAdapter) ListRateQuotes(ctx context.Context, filter RateQuoteFilter) ([]RateQuote, int, error) {
	rows, total, err := a.store.ListRateQuotes(ctx, rates.RateQuoteFilter{
		UnitCode: filter.UnitCode, From: filter.From, To: filter.To, Limit: filter.Limit, Offset: filter.Offset,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]RateQuote, 0, len(rows))
	for _, r := range rows {
		out = append(out, toTestExpenseRateQuote(r))
	}
	return out, total, nil
}

func (a testSeedRateAdapter) ReferenceUnitsTx(ctx context.Context, tx sqlcgen.DBTX, codes []string) (map[string]ValuationUnit, error) {
	rows, err := a.store.ReferenceUnitsTx(ctx, tx, codes)
	if err != nil {
		return nil, err
	}
	out := make(map[string]ValuationUnit, len(rows))
	for k, r := range rows {
		out[k] = ValuationUnit{Code: r.Code, Name: r.Name, Kind: r.Kind, Decimals: r.Decimals}
	}
	return out, nil
}

func (a testSeedRateAdapter) LatestQuotesTx(ctx context.Context, tx sqlcgen.DBTX, codes []string, at time.Time) (map[string]RateQuote, error) {
	rows, err := a.store.LatestQuotesTx(ctx, tx, codes, at)
	if err != nil {
		return nil, err
	}
	out := make(map[string]RateQuote, len(rows))
	for k, r := range rows {
		out[k] = toTestExpenseRateQuote(r)
	}
	return out, nil
}

func (a testSeedRateAdapter) QuoteSources(ctx context.Context, quoteIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return a.store.QuoteSources(ctx, quoteIDs)
}

func toTestExpenseRateQuote(r rates.RateQuote) RateQuote {
	return RateQuote{
		ID:            r.ID,
		UnitCode:      r.UnitCode,
		RateInIRR:     r.RateInIRR,
		QuotedAt:      r.QuotedAt,
		FetchedAt:     r.FetchedAt,
		Source:        r.Source,
		SourceVersion: r.SourceVersion,
		SourceKey:     r.SourceKey,
		IsManual:      r.IsManual,
	}
}

type frytoSeedTestEnv struct {
	db         *sql.DB
	ctx        context.Context
	sites      DemoSites
	deps       DemoSeedDeps
	siteStore  *structure.PostgresStore
	partyStore *parties.PostgresStore
	rateStore  *rates.PostgresStore
	expStore   *PostgresStore
}

func seedFrytoTestEnv(t *testing.T, db *sql.DB) *frytoSeedTestEnv {
	t.Helper()
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}
	ctx := tenancy.WithOrg(context.Background(), testutil.OrgID)
	demoSites, err := structure.SeedDemoSites(ctx, db)
	if err != nil {
		t.Fatalf("seed demo sites: %v", err)
	}
	siteStore := structure.NewPostgresStore(db)
	partyStore := parties.NewPostgresStore(db).WithSites(testSeedSiteAdapter{store: siteStore})
	rateStore := rates.NewPostgresStore(db)
	identityClient := identity.NewClient(identity.NewPostgresAccessStore(db))
	partyAdapter := testSeedPartyAdapter{store: partyStore}
	rateAdapter := testSeedRateAdapter{store: rateStore}

	sites := DemoSites{QarenID: demoSites.QarenID, SalmanID: demoSites.SalmanID}
	deps := DemoSeedDeps{
		Sites:     sites,
		Subjects:  identityClient,
		Parties:   partyAdapter,
		PartyRead: partyAdapter,
		Rates:     rateAdapter,
		RateRead:  rateAdapter,
	}
	if err := SeedDemoExpenses(ctx, db, deps); err != nil {
		t.Fatalf("seed demo expenses: %v", err)
	}
	expStore := NewPostgresStore(db, identityClient).
		WithPartyReader(partyAdapter).
		WithRates(rateAdapter)
	return &frytoSeedTestEnv{
		db:         db,
		ctx:        ctx,
		sites:      sites,
		deps:       deps,
		siteStore:  siteStore,
		partyStore: partyStore,
		rateStore:  rateStore,
		expStore:   expStore,
	}
}

func TestFrytoFixtureBuilderIsDeterministic(t *testing.T) {
	sites := DemoSites{
		QarenID:  demoSeedID("site-test", "qaren"),
		SalmanID: demoSeedID("site-test", "salman"),
	}
	first := BuildFrytoFixture(sites)
	second := BuildFrytoFixture(sites)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("BuildFrytoFixture is not deterministic across two calls")
	}

	altDate := time.Date(2026, 12, 13, 14, 0, 0, 0, demoTehranLocation)
	shifted := BuildFrytoFixtureAt(sites, altDate)
	if shifted.ReferenceDate.Format("2006-01-02") != "2026-12-13" {
		t.Fatalf("BuildFrytoFixtureAt ReferenceDate = %s, want 2026-12-13", shifted.ReferenceDate.Format("2006-01-02"))
	}
	if len(shifted.Entries) != len(first.Entries) {
		t.Fatalf("BuildFrytoFixtureAt entries = %d, want %d", len(shifted.Entries), len(first.Entries))
	}
	if !shifted.Entries[0].OccurredAt.After(first.Entries[0].OccurredAt) {
		t.Fatalf("BuildFrytoFixtureAt did not shift entry timestamps forward")
	}
	if len(first.Entries) < 25 {
		t.Fatalf("fixture entries = %d, want at least 25 across ~1 month", len(first.Entries))
	}
	if len(first.Drafts) < 1 {
		t.Fatalf("fixture drafts = %d, want at least 1", len(first.Drafts))
	}
	if len(first.Payments) < 3 {
		t.Fatalf("fixture payments = %d, want at least 3 (spread, prepayment, voided)", len(first.Payments))
	}
	if len(first.RateQuotes) < 20 {
		t.Fatalf("fixture rate quotes = %d, want at least 20", len(first.RateQuotes))
	}

	accByKey := make(map[string]FrytoMoneyAccountSpec, len(first.MoneyAccounts))
	for _, acc := range first.MoneyAccounts {
		accByKey[acc.Key] = acc
	}
	var voidOut, voidIn, voidTransfer, adjIn, adjOut, longTitle, overduePartial, threeAtt, personalXfer, labeledXfer int
	for _, acc := range first.MoneyAccounts {
		if strings.TrimSpace(acc.Label) == "" {
			t.Fatalf("money account %q has an empty label", acc.Key)
		}
	}
	for _, e := range first.Entries {
		if e.Void {
			switch e.Type {
			case EntryTypeOut:
				if e.ImmediatePayment == nil {
					voidOut++
				}
			case EntryTypeIn:
				voidIn++
			case EntryTypeTransfer:
				voidTransfer++
			}
		}
		if e.Type == EntryTypeAdjustment {
			switch e.AdjustmentDirection {
			case EntryTypeIn:
				adjIn++
			case EntryTypeOut:
				adjOut++
			}
		}
		if e.Type == EntryTypeOut && utf8.RuneCountInString(e.Title) == 90 && e.CategorySlug != "" {
			longTitle++
		}
		if e.Type == EntryTypeOut && e.DueOn != nil && e.DueOn.Before(DemoReferenceDate) && e.ImmediatePayment != nil && e.ImmediatePayment.EnteredAmount != e.EnteredAmount {
			overduePartial++
		}
		if e.Type == EntryTypeOut && len(e.Attachments) == 3 {
			threeAtt++
		}
		if e.Type == EntryTypeTransfer && !e.Void {
			fromAcc := accByKey[e.MoneyAccountKey]
			toAcc := accByKey[e.ToMoneyAccountKey]
			if fromAcc.Label != "" && toAcc.Label != "" {
				labeledXfer++
			}
			if fromAcc.Label != "" && toAcc.Label != "" && fromAcc.HolderPartyID != nil && toAcc.HolderPartyID != nil && *fromAcc.HolderPartyID == *toAcc.HolderPartyID {
				personalXfer++
			}
		}
	}
	if voidOut == 0 || voidIn == 0 || voidTransfer == 0 {
		t.Fatalf("missing voided entry variants: out=%d in=%d transfer=%d", voidOut, voidIn, voidTransfer)
	}
	if adjIn == 0 || adjOut == 0 {
		t.Fatalf("missing adjustment variants: in=%d out=%d", adjIn, adjOut)
	}
	if longTitle == 0 || overduePartial == 0 || threeAtt == 0 {
		t.Fatalf("missing out variants: longTitle=%d overduePartial=%d threeAtt=%d", longTitle, overduePartial, threeAtt)
	}
	if labeledXfer == 0 || personalXfer == 0 {
		t.Fatalf("missing transfer variants: labeled=%d personal=%d", labeledXfer, personalXfer)
	}
	if len(first.Providers) != 5 {
		t.Fatalf("fixture providers = %d, want 5 supplier providers", len(first.Providers))
	}
}

func TestFrytoFixtureCoverageAndSanity(t *testing.T) {
	db := testutil.OpenPostgres(t)
	env := seedFrytoTestEnv(t, db)
	ctx := env.ctx

	// 1. Coverage: Sites.
	sites, err := env.siteStore.ListSites(ctx, false)
	if err != nil {
		t.Fatalf("list sites: %v", err)
	}
	siteNames := make(map[string]uuid.UUID, len(sites))
	for _, s := range sites {
		siteNames[s.Name] = s.ID
	}
	if _, ok := siteNames[structure.DemoSiteQarenName]; !ok {
		t.Fatalf("missing Qaren site %q", structure.DemoSiteQarenName)
	}
	if _, ok := siteNames[structure.DemoSiteSalmanName]; !ok {
		t.Fatalf("missing Salman site %q", structure.DemoSiteSalmanName)
	}

	// 2. Coverage: All 7 MoneyAccountKinds + tip box across both sites.
	allKinds := []MoneyAccountKind{
		KindCashBox, KindPettyCash, KindBankAccount, KindBankCard,
		KindPOSTerminal, KindMarketplace, KindPersonal,
	}
	for _, k := range allKinds {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.accounts WHERE org_id=$1 AND kind=$2 AND is_active=true`, testutil.OrgID, string(k)).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("missing money account of kind %q", k)
		}
	}
	var tipBoxCount int
	if err := db.QueryRowContext(ctx, `SELECT count(DISTINCT site_id) FROM expenses.accounts WHERE org_id=$1 AND is_tip_box=true AND is_active=true`, testutil.OrgID).Scan(&tipBoxCount); err != nil {
		t.Fatal(err)
	}
	if tipBoxCount < 2 {
		t.Fatalf("tip boxes across sites = %d, want 2 (Qaren and Salman)", tipBoxCount)
	}

	// 3. Coverage: All 10 CategoryNatures used by posted entries.
	for _, nature := range AllNatures() {
		var count int
		if err := db.QueryRowContext(ctx, `
			SELECT count(*) FROM expenses.expenses e
			JOIN expenses.expense_categories c ON c.org_id=e.org_id AND c.id=e.category_id
			WHERE e.org_id=$1 AND e.record_status='posted' AND c.nature=$2`,
			testutil.OrgID, string(nature),
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("no posted entry uses category nature %q", nature)
		}
	}

	// 4. Coverage: Entry types (in, out, transfer), draft, owner withdrawal & contribution, both sites.
	for _, entryType := range []string{EntryTypeIn, EntryTypeOut, EntryTypeTransfer, EntryTypeAdjustment} {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted' AND type=$2`, testutil.OrgID, entryType).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("no posted entry of type %q", entryType)
		}
	}
	for _, entryType := range []string{EntryTypeOut, EntryTypeIn, EntryTypeTransfer} {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='void' AND type=$2`, testutil.OrgID, entryType).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("no voided entry of type %q", entryType)
		}
	}
	for _, dir := range []string{EntryTypeIn, EntryTypeOut} {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted' AND type='adjustment' AND adjustment_direction=$2`, testutil.OrgID, dir).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("no posted adjustment entry with direction %q", dir)
		}
	}
	saraTransfer, err := env.expStore.Entry(ctx, demoSeedID("entry", "fryto|transfer|unlabeled-owner-sara").String())
	if err != nil {
		t.Fatalf("lookup personal transfer: %v", err)
	}
	if saraTransfer.AccountName == nil || *saraTransfer.AccountName != "کارت شخصی سارا محمدی (پاسارگاد)" {
		t.Fatalf("personal transfer AccountName = %v, want Persian Pasargad label", saraTransfer.AccountName)
	}
	if saraTransfer.ToMoneyAccountName == nil || *saraTransfer.ToMoneyAccountName != "کارت شخصی سارا محمدی (پارسیان)" {
		t.Fatalf("personal transfer ToMoneyAccountName = %v, want Persian Parsian label", saraTransfer.ToMoneyAccountName)
	}
	var blankAccountLabels int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.accounts
		WHERE org_id=$1 AND is_active=true AND btrim(label)=''`, testutil.OrgID).Scan(&blankAccountLabels); err != nil {
		t.Fatal(err)
	}
	if blankAccountLabels != 0 {
		t.Fatalf("active accounts with empty labels = %d, want 0", blankAccountLabels)
	}
	var providerCount, linkedEntries, linkedDrafts int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.providers WHERE org_id=$1`, testutil.OrgID).Scan(&providerCount); err != nil {
		t.Fatal(err)
	}
	if providerCount != 5 {
		t.Fatalf("provider rows = %d, want 5", providerCount)
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND provider_id IS NOT NULL AND record_status IN ('posted','void')`, testutil.OrgID).Scan(&linkedEntries); err != nil {
		t.Fatal(err)
	}
	if linkedEntries == 0 {
		t.Fatalf("posted/void entries linked to providers = 0, want supplier entries linked")
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND provider_id IS NOT NULL AND record_status='draft'`, testutil.OrgID).Scan(&linkedDrafts); err != nil {
		t.Fatal(err)
	}
	if linkedDrafts == 0 {
		t.Fatalf("draft entries linked to providers = 0, want supplier draft linked")
	}
	var draftCount int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='draft'`, testutil.OrgID).Scan(&draftCount); err != nil {
		t.Fatal(err)
	}
	if draftCount == 0 {
		t.Fatalf("expected at least 1 unposted draft")
	}
	for _, slug := range []string{"owner-withdrawal", "owner-contribution"} {
		var count int
		if err := db.QueryRowContext(ctx, `
			SELECT count(*) FROM expenses.expenses e
			JOIN expenses.expense_categories c ON c.org_id=e.org_id AND c.id=e.category_id
			WHERE e.org_id=$1 AND e.record_status='posted' AND c.slug=$2`,
			testutil.OrgID, slug,
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("missing posted entry for category slug %q", slug)
		}
	}
	for _, siteID := range []uuid.UUID{env.sites.QarenID, env.sites.SalmanID} {
		var count int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted' AND site_id=$2`, testutil.OrgID, siteID).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("no posted entry for site %s", siteID)
		}
	}

	// 5. Coverage: Spread payment, prepayment, voided payment.
	var spreadCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM (
			SELECT pa.payment_id
			FROM expenses.payment_allocations pa
			JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
			WHERE pa.org_id=$1 AND p.voided_at IS NULL
			GROUP BY pa.payment_id
			HAVING count(*) >= 2
		) s`, testutil.OrgID).Scan(&spreadCount); err != nil {
		t.Fatal(err)
	}
	if spreadCount == 0 {
		t.Fatalf("expected at least 1 spread payment allocated across >=2 entries")
	}

	var prepaymentCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.payments p
		WHERE p.org_id=$1 AND p.voided_at IS NULL
		  AND p.amount_minor_units > COALESCE((
			SELECT SUM(pa.amount_minor_units) FROM expenses.payment_allocations pa
			WHERE pa.org_id=p.org_id AND pa.payment_id=p.id
		  ), 0)`, testutil.OrgID).Scan(&prepaymentCount); err != nil {
		t.Fatal(err)
	}
	if prepaymentCount == 0 {
		t.Fatalf("expected at least 1 prepayment with unallocated balance")
	}

	var voidedCount int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.payments WHERE org_id=$1 AND voided_at IS NOT NULL`, testutil.OrgID).Scan(&voidedCount); err != nil {
		t.Fatal(err)
	}
	if voidedCount == 0 {
		t.Fatalf("expected at least 1 voided payment")
	}

	// 6. Coverage: Captioned attachments (receipt + other) and no-receipt entries.
	for _, kind := range []string{AttachmentKindReceipt, AttachmentKindOther} {
		var count int
		if err := db.QueryRowContext(ctx, `
			SELECT count(*) FROM expenses.attachments
			WHERE org_id=$1 AND removed_at IS NULL AND kind=$2 AND caption IS NOT NULL AND char_length(btrim(caption)) > 0`,
			testutil.OrgID, kind,
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("expected captioned attachment of kind %q", kind)
		}
	}
	var multiAttEntryCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM (
			SELECT owner_id FROM expenses.attachments
			WHERE org_id=$1 AND owner_type='entry' AND removed_at IS NULL
			GROUP BY owner_id HAVING count(*) >= 2
		) s`, testutil.OrgID).Scan(&multiAttEntryCount); err != nil {
		t.Fatal(err)
	}
	if multiAttEntryCount == 0 {
		t.Fatalf("expected at least 1 entry with multiple attachments")
	}

	var noReceiptCount int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.expenses e
		WHERE e.org_id=$1 AND e.record_status='posted' AND e.type IN ('in','out')
		  AND NOT EXISTS (
			SELECT 1 FROM expenses.attachments a
			WHERE a.org_id=e.org_id AND a.owner_type='entry' AND a.owner_id=e.id AND a.kind='receipt' AND a.removed_at IS NULL
		  )`, testutil.OrgID).Scan(&noReceiptCount); err != nil {
		t.Fatal(err)
	}
	if noReceiptCount == 0 {
		t.Fatalf("expected at least 1 no-receipt posted entry")
	}

	// 7. Coverage: USD and GOLD_18K_GRAM valuations, including stale and missing.
	for _, unit := range []string{"USD", "GOLD_18K_GRAM"} {
		var count int
		if err := db.QueryRowContext(ctx, `
			SELECT count(*) FROM expenses.valuations
			WHERE org_id=$1 AND superseded_at IS NULL AND unit_code=$2 AND rate_quote_id IS NOT NULL`,
			testutil.OrgID, unit,
		).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count == 0 {
			t.Fatalf("expected at least 1 non-missing valuation for unit %q", unit)
		}
	}
	var staleCount, missingCount int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.valuations WHERE org_id=$1 AND superseded_at IS NULL AND is_stale=true`, testutil.OrgID).Scan(&staleCount); err != nil {
		t.Fatal(err)
	}
	if staleCount == 0 {
		t.Fatalf("expected at least 1 stale valuation")
	}
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM expenses.valuations WHERE org_id=$1 AND superseded_at IS NULL AND rate_quote_id IS NULL AND rate_in_irr IS NULL`, testutil.OrgID).Scan(&missingCount); err != nil {
		t.Fatal(err)
	}
	if missingCount == 0 {
		t.Fatalf("expected at least 1 missing valuation")
	}

	// 8. Sanity: Allocations never exceed entry amount or payment amount.
	var overAllocatedEntries int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.expenses e
		WHERE e.org_id=$1 AND COALESCE((
			SELECT SUM(pa.amount_minor_units)
			FROM expenses.payment_allocations pa
			JOIN expenses.payments p ON p.org_id=pa.org_id AND p.id=pa.payment_id
			WHERE pa.org_id=e.org_id AND pa.entry_id=e.id AND p.voided_at IS NULL
		), 0) > e.amount_minor_units`, testutil.OrgID).Scan(&overAllocatedEntries); err != nil {
		t.Fatal(err)
	}
	if overAllocatedEntries != 0 {
		t.Fatalf("found %d over-allocated entries", overAllocatedEntries)
	}

	var overAllocatedPayments int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.payments p
		WHERE p.org_id=$1 AND COALESCE((
			SELECT SUM(pa.amount_minor_units)
			FROM expenses.payment_allocations pa
			WHERE pa.org_id=p.org_id AND pa.payment_id=p.id
		), 0) > p.amount_minor_units`, testutil.OrgID).Scan(&overAllocatedPayments); err != nil {
		t.Fatal(err)
	}
	if overAllocatedPayments != 0 {
		t.Fatalf("found %d over-allocated payments", overAllocatedPayments)
	}

	// 9. Sanity: No non-transfer entry without a site.
	var sitelessNonTransfer int
	if err := db.QueryRowContext(ctx, `
		SELECT count(*) FROM expenses.expenses
		WHERE org_id=$1 AND type <> 'transfer' AND site_id IS NULL`, testutil.OrgID).Scan(&sitelessNonTransfer); err != nil {
		t.Fatal(err)
	}
	if sitelessNonTransfer != 0 {
		t.Fatalf("found %d non-transfer entries without site_id", sitelessNonTransfer)
	}

	// 10. Sanity: Every owner-nature entry names a party with an active owner role.
	rows, err := db.QueryContext(ctx, `
		SELECT e.id, e.person_party_id, e.counterparty_party_id
		FROM expenses.expenses e
		JOIN expenses.expense_categories c ON c.org_id=e.org_id AND c.id=e.category_id
		WHERE e.org_id=$1 AND c.nature='owner'`, testutil.OrgID)
	if err != nil {
		t.Fatal(err)
	}
	type ownerRow struct {
		entryID uuid.UUID
		partyID uuid.UUID
	}
	var ownerChecks []ownerRow
	for rows.Next() {
		var (
			entryID uuid.UUID
			person  uuid.NullUUID
			cp      uuid.NullUUID
		)
		if err := rows.Scan(&entryID, &person, &cp); err != nil {
			_ = rows.Close()
			t.Fatal(err)
		}
		var partyID uuid.UUID
		if person.Valid {
			partyID = person.UUID
		} else if cp.Valid {
			partyID = cp.UUID
		} else {
			_ = rows.Close()
			t.Fatalf("owner entry %s has neither person_party_id nor counterparty_party_id", entryID)
		}
		ownerChecks = append(ownerChecks, ownerRow{entryID: entryID, partyID: partyID})
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if len(ownerChecks) < 2 {
		t.Fatalf("owner entries = %d, want at least 2", len(ownerChecks))
	}
	for _, oc := range ownerChecks {
		rolesByParty, err := env.deps.PartyRead.PartyRoles(ctx, []uuid.UUID{oc.partyID})
		if err != nil {
			t.Fatal(err)
		}
		if CurrentAccountNature(rolesByParty[oc.partyID]) != NatureOwner {
			t.Fatalf("owner entry %s party %s lacks active owner role: %v", oc.entryID, oc.partyID, rolesByParty[oc.partyID])
		}
	}

	// 11. Sanity: Each personal account's balance equals negated current-account Term A.
	personalKind := KindPersonal
	personalAccounts, err := env.expStore.MoneyAccounts(ctx, MoneyAccountListFilter{Kind: &personalKind})
	if err != nil {
		t.Fatalf("list personal money accounts: %v", err)
	}
	if len(personalAccounts) == 0 {
		t.Fatalf("expected at least 1 personal money account")
	}
	allCAMovements, err := env.expStore.ListCurrentAccountMovements(ctx, nil, SiteScopeFilter{})
	if err != nil {
		t.Fatalf("list current account movements: %v", err)
	}
	for _, acc := range personalAccounts {
		accID := uuid.MustParse(acc.ID)
		if acc.HolderPartyID == nil {
			t.Fatalf("personal account %s missing holder_party_id", acc.ID)
		}
		holderID := uuid.MustParse(*acc.HolderPartyID)
		var termASum int64
		for _, m := range allCAMovements[holderID] {
			if m.MoneyAccountID == nil || *m.MoneyAccountID != accID {
				continue
			}
			switch m.Kind {
			case MovementPaidFromPersonalAccount,
				MovementReceivedIntoPersonalAccount,
				MovementTransferFromPersonalAccount,
				MovementTransferToPersonalAccount,
				MovementPersonalAccountOpening,
				MovementPersonalAccountAdjustment:
				signed, ok := CurrentAccountSignedAmount(m.Kind, m.AmountMinor)
				if !ok {
					t.Fatalf("unknown Term A kind %q", m.Kind)
				}
				termASum += signed
			}
		}
		if acc.BalanceMinorUnits != -termASum {
			t.Fatalf("personal account %s balance %d != -TermA (%d)", acc.ID, acc.BalanceMinorUnits, -termASum)
		}
	}

	counts := frytoTableCounts(ctx, t, db, env.partyStore, env.rateStore)
	t.Logf("Fryto single-seed row counts: %+v", counts)
}

func TestFrytoFixtureSeedIsIdempotent(t *testing.T) {
	db := testutil.OpenPostgres(t)
	env := seedFrytoTestEnv(t, db)

	before := frytoTableCounts(env.ctx, t, db, env.partyStore, env.rateStore)
	if err := SeedDemoExpenses(env.ctx, db, env.deps); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	after := frytoTableCounts(env.ctx, t, db, env.partyStore, env.rateStore)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("second seed changed row counts:\nbefore: %+v\nafter:  %+v", before, after)
	}
}

func TestFrytoFixtureSeedIsDeterministicAcrossFreshDBs(t *testing.T) {
	db1 := testutil.OpenPostgres(t)
	env1 := seedFrytoTestEnv(t, db1)
	counts1 := frytoTableCounts(env1.ctx, t, db1, env1.partyStore, env1.rateStore)
	if counts1.Entries < 25 {
		t.Fatalf("seeded entries = %d, want at least 25", counts1.Entries)
	}
	digest1 := frytoStableDigest(env1.ctx, t, db1, env1.sites, env1.siteStore, env1.partyStore, env1.rateStore)

	db2 := testutil.OpenPostgres(t)
	env2 := seedFrytoTestEnv(t, db2)
	digest2 := frytoStableDigest(env2.ctx, t, db2, env2.sites, env2.siteStore, env2.partyStore, env2.rateStore)

	if digest1 != digest2 {
		t.Fatalf("two fresh DB seeds produced different digests:\ndb1: %s\ndb2: %s", digest1, digest2)
	}
}

type frytoCounts struct {
	Categories         int
	Providers          int
	MoneyAccounts      int
	Entries            int
	Drafts             int
	Payments           int
	PaymentAllocations int
	Attachments        int
	Valuations         int
	Parties            int
	RateQuotes         int
}

func frytoTableCounts(ctx context.Context, t *testing.T, db *sql.DB, partyStore *parties.PostgresStore, rateStore *rates.PostgresStore) frytoCounts {
	t.Helper()
	var c frytoCounts
	countSQL := func(q string) int {
		var n int
		if err := db.QueryRowContext(ctx, q, testutil.OrgID).Scan(&n); err != nil {
			t.Fatalf("count %q: %v", q, err)
		}
		return n
	}
	c.Categories = countSQL(`SELECT count(*) FROM expenses.expense_categories WHERE org_id=$1`)
	c.Providers = countSQL(`SELECT count(*) FROM expenses.providers WHERE org_id=$1`)
	c.MoneyAccounts = countSQL(`SELECT count(*) FROM expenses.accounts WHERE org_id=$1`)
	c.Entries = countSQL(`SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='posted'`)
	c.Drafts = countSQL(`SELECT count(*) FROM expenses.expenses WHERE org_id=$1 AND record_status='draft'`)
	c.Payments = countSQL(`SELECT count(*) FROM expenses.payments WHERE org_id=$1`)
	c.PaymentAllocations = countSQL(`SELECT count(*) FROM expenses.payment_allocations WHERE org_id=$1`)
	c.Attachments = countSQL(`SELECT count(*) FROM expenses.attachments WHERE org_id=$1`)
	c.Valuations = countSQL(`SELECT count(*) FROM expenses.valuations WHERE org_id=$1`)

	_, totalParties, err := partyStore.ListParties(ctx, parties.ListPartiesFilter{IncludeInactive: true, Page: 1, PageSize: 200})
	if err != nil {
		t.Fatal(err)
	}
	c.Parties = totalParties

	_, totalQuotes, err := rateStore.ListRateQuotes(ctx, rates.RateQuoteFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	c.RateQuotes = totalQuotes
	return c
}

func frytoStableDigest(
	ctx context.Context,
	t *testing.T,
	db *sql.DB,
	sites DemoSites,
	siteStore *structure.PostgresStore,
	partyStore *parties.PostgresStore,
	rateStore *rates.PostgresStore,
) string {
	t.Helper()
	normSite := func(raw string) string {
		switch raw {
		case sites.QarenID.String():
			return "SITE:qaren"
		case sites.SalmanID.String():
			return "SITE:salman"
		default:
			return raw
		}
	}
	var lines []string

	// Sites
	siteRows, err := siteStore.ListSites(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(siteRows, func(i, j int) bool { return siteRows[i].Name < siteRows[j].Name })
	for _, s := range siteRows {
		lines = append(lines, fmt.Sprintf("site|%s|%s|%t", s.Name, s.Type, s.Active))
	}

	// Parties
	partyRows, _, err := partyStore.ListParties(ctx, parties.ListPartiesFilter{IncludeInactive: true, Page: 1, PageSize: 200})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(partyRows, func(i, j int) bool { return partyRows[i].ID.String() < partyRows[j].ID.String() })
	for _, p := range partyRows {
		full, err := partyStore.GetParty(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		var roleParts []string
		for _, r := range full.Roles {
			roleParts = append(roleParts, string(r.Role))
		}
		sort.Strings(roleParts)
		var pdParts []string
		for _, pd := range full.PaymentDetails {
			pdParts = append(pdParts, fmt.Sprintf("%s:%s:%s:%t", pd.ID.String(), pd.Kind, pd.Value, pd.IsDefault))
		}
		sort.Strings(pdParts)
		var engParts []string
		for _, eg := range full.Engagements {
			s := ""
			if eg.SiteID != nil {
				s = normSite(eg.SiteID.String())
			}
			lbl := ""
			if eg.Label != nil {
				lbl = *eg.Label
			}
			engParts = append(engParts, fmt.Sprintf("%s:%s:%s", eg.Type, s, lbl))
		}
		sort.Strings(engParts)
		lines = append(lines, fmt.Sprintf("party|%s|%s|%s|%v|%v|%v",
			full.ID.String(), full.Kind, full.DisplayName, roleParts, pdParts, engParts))
	}

	// Rate quotes
	quoteRows, _, err := rateStore.ListRateQuotes(ctx, rates.RateQuoteFilter{Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(quoteRows, func(i, j int) bool {
		if quoteRows[i].UnitCode != quoteRows[j].UnitCode {
			return quoteRows[i].UnitCode < quoteRows[j].UnitCode
		}
		return quoteRows[i].QuotedAt.Before(quoteRows[j].QuotedAt)
	})
	for _, q := range quoteRows {
		lines = append(lines, fmt.Sprintf("quote|%s|%s|%s|%s", q.UnitCode, q.RateInIRR, q.QuotedAt.UTC().Format("2006-01-02T15:04:05Z"), q.Source))
	}

	queryLines := func(label, q string, mapSiteCols ...int) {
		rows, err := db.QueryContext(ctx, q, testutil.OrgID)
		if err != nil {
			t.Fatalf("digest query %s: %v", label, err)
		}
		defer func() { _ = rows.Close() }()
		cols, err := rows.Columns()
		if err != nil {
			t.Fatal(err)
		}
		siteColSet := make(map[int]bool, len(mapSiteCols))
		for _, idx := range mapSiteCols {
			siteColSet[idx] = true
		}
		for rows.Next() {
			vals := make([]sql.NullString, len(cols))
			ptrs := make([]any, len(cols))
			for i := range vals {
				ptrs[i] = &vals[i]
			}
			if err := rows.Scan(ptrs...); err != nil {
				t.Fatal(err)
			}
			parts := make([]string, len(cols))
			for i, v := range vals {
				if v.Valid {
					s := v.String
					if siteColSet[i] {
						s = normSite(s)
					}
					parts[i] = s
				} else {
					parts[i] = "<nil>"
				}
			}
			lines = append(lines, label+"|"+strings.Join(parts, "|"))
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}

	queryLines("cat", `SELECT id::text, parent_id::text, depth::text, nature, slug, name_fa, name_en, standard_category_code, field_toggles::text, sort_order::text, is_active::text FROM expenses.expense_categories WHERE org_id=$1 ORDER BY id`)
	queryLines("prov", `SELECT id::text, name, description, phone, is_active::text FROM expenses.providers WHERE org_id=$1 ORDER BY id`)
	queryLines("acc", `SELECT id::text, kind, label, site_id::text, holder_party_id::text, currency, bank_code, bank_name, account_number, iban, card_number, is_tip_box::text, is_active::text, holder_name FROM expenses.accounts WHERE org_id=$1 ORDER BY id`, 3)
	queryLines("entry", `SELECT id::text, type, record_status, title, category_id::text, entered_amount::text, amount_minor_units::text, quantity::text, quantity_unit, notes, (purchase_at AT TIME ZONE 'UTC')::text, period_from::text, period_to::text, due_on::text, account_id::text, to_money_account_id::text, counterparty_party_id::text, person_party_id::text, site_id::text, uploader_subject, provider_id::text FROM expenses.expenses WHERE org_id=$1 ORDER BY id`, 18)
	queryLines("pay", `SELECT id::text, direction, money_account_id::text, entered_amount::text, amount_minor_units::text, (paid_at AT TIME ZONE 'UTC')::text, method, counterparty_party_id::text, payment_detail_id::text, site_id::text, reference, note, recorded_by_subject, idempotency_key, (voided_at IS NOT NULL)::text, voided_by_subject, void_reason FROM expenses.payments WHERE org_id=$1 ORDER BY id`, 9)
	queryLines("alloc", `SELECT payment_id::text, entry_id::text, amount_minor_units::text, recorded_by_subject FROM expenses.payment_allocations WHERE org_id=$1 ORDER BY payment_id, entry_id`)
	queryLines("att", `SELECT id::text, owner_type, owner_id::text, kind, caption, object_key, original_filename, media_type, size_bytes::text, position::text, created_by_subject FROM expenses.attachments WHERE org_id=$1 ORDER BY id`)
	queryLines("val", `SELECT record_type, record_id::text, unit_code, rate_in_irr::text, (quoted_at AT TIME ZONE 'UTC')::text, equivalent_amount::text, is_stale::text, is_manual_override::text, record_version::text FROM expenses.valuations WHERE org_id=$1 ORDER BY record_type, record_id, unit_code`)

	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(sum[:])
}
