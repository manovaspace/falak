package reports_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/middleware"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/provisioning"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/modules/sales"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/migrations"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/falak/apps/api/internal/testutil"
	authorization "github.com/manovaspace/orbit-auth/authorization"
	"github.com/manovaspace/orbit-auth/tenancy"
	orbittoken "github.com/manovaspace/orbit-auth/token"
)

type reportSeedPartyAdapter struct{ store *parties.PostgresStore }

func (a reportSeedPartyAdapter) EnsureSeedParty(ctx context.Context, spec expenses.FrytoPartySpec) error {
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
			ActorSubject: "seed-finance",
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
			ActorSubject: "seed-finance",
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
		ActorSubject:   "seed-finance",
	})
	return err
}

func (a reportSeedPartyAdapter) PartyExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.PartyExists(ctx, id)
}

func (a reportSeedPartyAdapter) PartyNames(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	return a.store.PartyNames(ctx, ids)
}

func (a reportSeedPartyAdapter) SearchPartyIDs(ctx context.Context, query string) ([]uuid.UUID, error) {
	return a.store.SearchPartyIDs(ctx, query)
}

func (a reportSeedPartyAdapter) PartyRoles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID][]expenses.PartyRole, error) {
	raw, err := a.store.PartyRoles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]expenses.PartyRole, len(raw))
	for id, roles := range raw {
		mapped := make([]expenses.PartyRole, len(roles))
		for i, r := range roles {
			mapped[i] = expenses.PartyRole(r)
		}
		out[id] = mapped
	}
	return out, nil
}

func (a reportSeedPartyAdapter) PartyPaymentDetailBelongsToParty(ctx context.Context, partyID, detailID uuid.UUID) (bool, error) {
	return a.store.PartyPaymentDetailBelongsToParty(ctx, partyID, detailID)
}

type reportSeedSiteAdapter struct{ store *structure.PostgresStore }

func (a reportSeedSiteAdapter) StructureSiteExists(ctx context.Context, id uuid.UUID) (bool, error) {
	return a.store.SiteExists(ctx, id)
}

type reportSeedRateAdapter struct{ store *rates.PostgresStore }

func (a reportSeedRateAdapter) EnsureSeedManualQuote(ctx context.Context, q expenses.FrytoRateQuoteSpec) error {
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

func (a reportSeedRateAdapter) ListReferenceUnits(ctx context.Context) ([]expenses.ValuationUnit, error) {
	rows, err := a.store.ListReferenceUnits(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]expenses.ValuationUnit, 0, len(rows))
	for _, r := range rows {
		out = append(out, expenses.ValuationUnit{
			Code: r.Code, Name: r.Name, Kind: r.Kind, Decimals: r.Decimals,
		})
	}
	return out, nil
}

func (a reportSeedRateAdapter) ListRateQuotes(ctx context.Context, filter expenses.RateQuoteFilter) ([]expenses.RateQuote, int, error) {
	rows, total, err := a.store.ListRateQuotes(ctx, rates.RateQuoteFilter{
		UnitCode: filter.UnitCode, From: filter.From, To: filter.To, Limit: filter.Limit, Offset: filter.Offset,
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]expenses.RateQuote, 0, len(rows))
	for _, r := range rows {
		out = append(out, toExpenseRateQuote(r))
	}
	return out, total, nil
}

func (a reportSeedRateAdapter) ReferenceUnitsTx(ctx context.Context, tx sqlcgen.DBTX, codes []string) (map[string]expenses.ValuationUnit, error) {
	rows, err := a.store.ReferenceUnitsTx(ctx, tx, codes)
	if err != nil {
		return nil, err
	}
	out := make(map[string]expenses.ValuationUnit, len(rows))
	for k, r := range rows {
		out[k] = expenses.ValuationUnit{Code: r.Code, Name: r.Name, Kind: r.Kind, Decimals: r.Decimals}
	}
	return out, nil
}

func (a reportSeedRateAdapter) LatestQuotesTx(ctx context.Context, tx sqlcgen.DBTX, codes []string, at time.Time) (map[string]expenses.RateQuote, error) {
	rows, err := a.store.LatestQuotesTx(ctx, tx, codes, at)
	if err != nil {
		return nil, err
	}
	out := make(map[string]expenses.RateQuote, len(rows))
	for k, r := range rows {
		out[k] = toExpenseRateQuote(r)
	}
	return out, nil
}

func (a reportSeedRateAdapter) QuoteSources(ctx context.Context, quoteIDs []uuid.UUID) (map[uuid.UUID]string, error) {
	return a.store.QuoteSources(ctx, quoteIDs)
}

func toExpenseRateQuote(r rates.RateQuote) expenses.RateQuote {
	return expenses.RateQuote{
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

type reportSalesDiscrepancyAdapter struct{ port discrepancies.Port }

func (a reportSalesDiscrepancyAdapter) OpenCashOverShortDiscrepancy(ctx context.Context, in sales.CashOverShortDiscrepancyInput) (uuid.UUID, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return uuid.Nil, fmt.Errorf("missing transaction in context")
	}
	detectedAt := in.OccurredAt.UTC()
	siteID := in.SiteID
	created, err := a.port.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:       &siteID,
		Kind:         discrepancies.KindCashOverShort,
		SourceRefs:   []refs.Ref{{Module: "sales", Type: "day_close", ID: in.DayCloseID, Version: int64(in.Version)}},
		Expected:     strconv.FormatInt(in.ExpectedMinor, 10),
		Actual:       strconv.FormatInt(in.ActualMinor, 10),
		Difference:   strconv.FormatInt(in.OverShortMinor, 10),
		Unit:         in.Unit,
		DetectedAt:   &detectedAt,
		AssignedRole: "site_manager",
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (a reportSalesDiscrepancyAdapter) CloseBySource(ctx context.Context, source, closingRef refs.Ref, actor, note string) (int, error) {
	tx, ok := database.TxFrom(ctx)
	if !ok {
		return 0, fmt.Errorf("missing transaction in context")
	}
	return a.port.CloseBySourceTx(ctx, tx, source, closingRef, actor, note)
}

func (a reportSalesDiscrepancyAdapter) DiscrepanciesByDayClose(ctx context.Context, dayCloseIDs []uuid.UUID) ([]sales.DayCloseDiscrepancyRef, error) {
	raw, err := a.port.DiscrepanciesBySourceRecords(ctx, "sales", "day_close", dayCloseIDs)
	if err != nil {
		return nil, err
	}
	out := make([]sales.DayCloseDiscrepancyRef, len(raw))
	for i, r := range raw {
		out[i] = sales.DayCloseDiscrepancyRef{
			DiscrepancyID: r.DiscrepancyID,
			DayCloseID:    r.SourceRecordID,
			Version:       r.SourceVersion,
		}
	}
	return out, nil
}

type reportsTestHarness struct {
	app         *fiber.App
	db          *sql.DB
	orgID       uuid.UUID
	otherOrgID  uuid.UUID
	qarenID     uuid.UUID
	salmanID    uuid.UUID
	otherSiteID uuid.UUID
	tokens      map[string]string
	ratesStore  *rates.PostgresStore
	expStore    *expenses.PostgresStore
}

func newReportsHarness(t *testing.T, seedFryto bool) reportsTestHarness {
	t.Helper()
	db := testutil.OpenPostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	orgID := uuid.New()
	otherOrgID := uuid.New()
	ctx := context.Background()
	prov := provisioning.NewStore(db, []entitlements.Module{
		entitlements.ModuleInventory,
		entitlements.ModuleFinance,
		entitlements.ModuleSales,
	}, "pilot")
	if err := prov.ProvisionOrg(ctx, orgID); err != nil {
		t.Fatalf("ProvisionOrg(org1): %v", err)
	}
	if err := prov.ProvisionOrg(ctx, otherOrgID); err != nil {
		t.Fatalf("ProvisionOrg(org2): %v", err)
	}

	orgCtx := tenancy.WithOrg(ctx, orgID)
	otherCtx := tenancy.WithOrg(ctx, otherOrgID)

	structStore := structure.NewPostgresStore(db)
	partyStore := parties.NewPostgresStore(db).WithSites(reportSeedSiteAdapter{store: structStore})
	ratesStore := rates.NewPostgresStore(db)
	access := identity.NewPostgresAccessStore(db)
	idClient := identity.NewClient(access)
	partyAdapter := reportSeedPartyAdapter{store: partyStore}
	rateAdapter := reportSeedRateAdapter{store: ratesStore}

	var qarenID, salmanID uuid.UUID
	if seedFryto {
		demoSites, err := structure.SeedDemoSites(orgCtx, db)
		if err != nil {
			t.Fatalf("SeedDemoSites: %v", err)
		}
		qarenID = demoSites.QarenID
		salmanID = demoSites.SalmanID
		if err := expenses.SeedDemoExpenses(orgCtx, db, expenses.DemoSeedDeps{
			Sites:     expenses.DemoSites{QarenID: qarenID, SalmanID: salmanID},
			Subjects:  idClient,
			Parties:   partyAdapter,
			PartyRead: partyAdapter,
			Rates:     rateAdapter,
			RateRead:  rateAdapter,
		}); err != nil {
			t.Fatalf("SeedDemoExpenses: %v", err)
		}
	} else {
		sites, err := structStore.ListSites(orgCtx, true)
		if err != nil || len(sites) == 0 {
			t.Fatalf("ListSites: (%+v, %v)", sites, err)
		}
		qarenID = sites[0].ID
		s2, err := structStore.CreateSite(orgCtx, structure.CreateSiteInput{
			Name: "شعبه سلمان", Type: structure.SiteBranch, ActorSubject: "setup",
		})
		if err != nil {
			t.Fatalf("CreateSite salman: %v", err)
		}
		salmanID = s2.ID
	}

	otherSites, err := structStore.ListSites(otherCtx, true)
	if err != nil || len(otherSites) == 0 {
		t.Fatalf("ListSites(otherOrg): (%+v, %v)", otherSites, err)
	}
	otherSiteID := otherSites[0].ID

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	keys := orbittoken.KeySet{"reports-test-key": &key.PublicKey}
	jwks := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(keys.Document())
	}))
	t.Cleanup(jwks.Close)
	verifier, err := orbittoken.NewRemoteVerifier(jwks.URL, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	authorizer, err := identity.NewAuthorizerWithScopes(identity.NewPostgresAuthorizationStore(db), nil)
	if err != nil {
		t.Fatal(err)
	}
	evaluator, err := identity.NewEvaluator()
	if err != nil {
		t.Fatal(err)
	}

	// Custom site-scoped reporter role (e.g. a site manager granted reports.read for their site).
	if err := access.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "site_reporter",
		Name:        "Site Reporter",
		Permissions: []authorization.Permission{identity.PermReportsRead, identity.PermStructureSitesRead},
	}, "setup"); err != nil {
		t.Fatalf("CreateRoleDefinition(site_reporter): %v", err)
	}
	if err := access.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "reports_only",
		Name:        "Reports Only",
		Permissions: []authorization.Permission{identity.PermReportsRead},
	}, "setup"); err != nil {
		t.Fatalf("CreateRoleDefinition(reports_only): %v", err)
	}
	if err := access.CreateRoleDefinition(orgCtx, identity.RoleDefinition{
		Key:         "sites_only",
		Name:        "Sites Only",
		Permissions: []authorization.Permission{identity.PermStructureSitesRead},
	}, "setup"); err != nil {
		t.Fatalf("CreateRoleDefinition(sites_only): %v", err)
	}

	assign := func(targetCtx context.Context, subject, role string, scopeType identity.ScopeType, scopeID string) {
		if err := access.TouchSubject(targetCtx, subject); err != nil {
			t.Fatalf("TouchSubject(%s): %v", subject, err)
		}
		var st string
		if scopeID != "" {
			st = string(scopeType)
		}
		if _, err := access.CreateRoleAssignmentEntry(targetCtx, identity.CreateRoleAssignmentInput{
			Subject:      subject,
			Role:         role,
			ScopeType:    st,
			ScopeID:      scopeID,
			ActorSubject: "setup",
		}); err != nil {
			t.Fatalf("CreateRoleAssignmentEntry(%s, %s): %v", subject, role, err)
		}
	}

	assign(orgCtx, "admin-1", string(identity.RoleAdmin), identity.ScopeOrg, "")
	assign(orgCtx, "accountant-1", string(identity.RoleAccountant), identity.ScopeOrg, "")
	assign(orgCtx, "mgr-qaren", "site_reporter", identity.ScopeSite, qarenID.String())
	assign(orgCtx, "mgr-salman", "site_reporter", identity.ScopeSite, salmanID.String())
	assign(orgCtx, "reports-only", "reports_only", identity.ScopeOrg, "")
	assign(orgCtx, "sites-only", "sites_only", identity.ScopeOrg, "")
	assign(otherCtx, "other-admin", string(identity.RoleAdmin), identity.ScopeOrg, "")

	tokens := map[string]string{}
	for _, item := range []struct {
		subj  string
		orgID uuid.UUID
	}{
		{"admin-1", orgID},
		{"accountant-1", orgID},
		{"mgr-qaren", orgID},
		{"mgr-salman", orgID},
		{"reports-only", orgID},
		{"sites-only", orgID},
		{"other-admin", otherOrgID},
	} {
		tok, signErr := orbittoken.SignAccessTokenWithOrg(key, "reports-test-key", item.subj, item.orgID.String(), time.Now().Add(5*time.Minute))
		if signErr != nil {
			t.Fatal(signErr)
		}
		tokens[item.subj] = tok
	}

	expStore := expenses.NewPostgresStore(db, idClient).
		WithPartyReader(partyAdapter).
		WithRates(rateAdapter)
	salesStore := sales.NewPostgresStore(db)
	entStore := entitlements.NewPostgresStore(db)
	notifStore := notifications.NewPostgresStore(db)
	discStore := discrepancies.NewPostgresStore(db).WithNotifications(
		httpapi.NewDiscrepancyNotifierPort(notifStore),
		httpapi.NewDiscrepancyRecipientPort(access),
	)

	auth := identity.Authenticator{
		Verifier:        verifier,
		RequireOrgClaim: true,
		Repository:      identity.Repository{Store: access, Roles: idClient},
		Authorizer:      authorizer,
		Evaluator:       evaluator,
		Provisioning:    prov,
	}

	app := fiber.New(fiber.Config{ErrorHandler: middleware.ErrorHandler})
	httpapi.Register(app, httpapi.RouteDependencies{
		Database:           db,
		ExpenseStore:       expStore,
		LedgerReports:      ledgerstore.NewReportReader(db),
		AccessStore:        access,
		StructureStore:     structStore,
		PartyStore:         partyStore,
		SalesStore:         salesStore,
		DiscrepancyStore:   discStore,
		NotificationStore:  notifStore,
		SalesDiscrepancies: reportSalesDiscrepancyAdapter{port: discrepancies.NewPort(discStore)},
		Entitlements:       entStore,
		Subscriptions:      entStore,
		Authenticator:      auth,
		RatesStore:         ratesStore,
	})

	return reportsTestHarness{
		app:         app,
		db:          db,
		orgID:       orgID,
		otherOrgID:  otherOrgID,
		qarenID:     qarenID,
		salmanID:    salmanID,
		otherSiteID: otherSiteID,
		tokens:      tokens,
		ratesStore:  ratesStore,
		expStore:    expStore,
	}
}

func (h reportsTestHarness) req(t *testing.T, method, path, subj string, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Authorization", "Bearer "+h.tokens[subj])
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := h.app.Test(req)
	if err != nil {
		t.Fatalf("%s %s error = %v", method, path, err)
	}
	return resp
}

func decodeReport[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("HTTP %d, want 200; body=%s", resp.StatusCode, string(raw))
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal response (%s): %v", string(raw), err)
	}
	return out
}

func TestReportsFrytoFixtureProfitAndLossAndCash(t *testing.T) {
	h := newReportsHarness(t, true)

	// 1. Org-wide P&L in Toman matches hand-computed Fryto fixture totals.
	orgPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=TOMAN", "admin-1", nil))
	if orgPL.Unit != reports.UnitTOMAN ||
		orgPL.Sales.Gross != "79700000" ||
		orgPL.Sales.Refunds != "0" ||
		orgPL.Sales.Net != "79700000" ||
		orgPL.CostOfSales.Total != "71950000" ||
		orgPL.GrossProfit != "7750000" ||
		orgPL.Staff.Total != "39700000" ||
		orgPL.Operating.Total != "77400000" ||
		orgPL.OperatingProfit != "-109350000" ||
		orgPL.OtherIncome.Total != "1800000" ||
		orgPL.Tax.Total != "4500000" ||
		orgPL.NetProfit != "-112050000" {
		t.Fatalf("org P&L TOMAN mismatch: %+v", orgPL)
	}
	if orgPL.OutsideProfit.Assets.Out != "32000000" ||
		orgPL.OutsideProfit.Owner.In != "25000000" ||
		orgPL.OutsideProfit.Owner.Out != "15000000" ||
		orgPL.OutsideProfit.Owner.Net != "10000000" ||
		orgPL.OutsideProfit.Financing.Out != "3000000" ||
		orgPL.OutsideProfit.HeldForOthers.In != "4500000" ||
		orgPL.OutsideProfit.HeldForOthers.Out != "900000" ||
		orgPL.OutsideProfit.HeldForOthers.Net != "3600000" ||
		orgPL.OutsideProfit.Transfers.Out != "45500000" {
		t.Fatalf("org outside-profit mismatch: %+v", orgPL.OutsideProfit)
	}

	// 2. Qaren P&L in Toman and IRR matches hand-computed Qaren totals.
	qarenPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=TOMAN&site="+h.qarenID.String(), "admin-1", nil))
	if qarenPL.Sales.Net != "48500000" ||
		qarenPL.CostOfSales.Total != "38150000" ||
		qarenPL.GrossProfit != "10350000" ||
		qarenPL.Staff.Total != "23200000" ||
		qarenPL.Operating.Total != "69700000" ||
		qarenPL.OperatingProfit != "-82550000" ||
		qarenPL.OtherIncome.Total != "1800000" ||
		qarenPL.Tax.Total != "4500000" ||
		qarenPL.NetProfit != "-85250000" {
		t.Fatalf("qaren P&L mismatch: %+v", qarenPL)
	}
	if qarenPL.FoodCostPercent == nil || *qarenPL.FoodCostPercent != "78.66" {
		t.Fatalf("qaren food_cost_percent = %v, want 78.66", qarenPL.FoodCostPercent)
	}
	if qarenPL.LaborCostPercent == nil || *qarenPL.LaborCostPercent != "47.84" {
		t.Fatalf("qaren labor_cost_percent = %v, want 47.84", qarenPL.LaborCostPercent)
	}
	if qarenPL.OutsideProfit.Owner.Out != "15000000" || qarenPL.OutsideProfit.HeldForOthers.Net != "1700000" || qarenPL.OutsideProfit.Transfers.Out != "30500000" {
		t.Fatalf("qaren outside-profit mismatch: %+v", qarenPL.OutsideProfit)
	}

	// 3. Salman P&L in Toman excludes the unposted draft (3,800,000) and matches hand-computed Salman totals.
	salmanPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=TOMAN&site="+h.salmanID.String(), "admin-1", nil))
	if salmanPL.Sales.Net != "31200000" ||
		salmanPL.CostOfSales.Total != "33800000" ||
		salmanPL.GrossProfit != "-2600000" ||
		salmanPL.Staff.Total != "16500000" ||
		salmanPL.Operating.Total != "7700000" ||
		salmanPL.OperatingProfit != "-26800000" ||
		salmanPL.OtherIncome.Total != "0" ||
		salmanPL.Tax.Total != "0" ||
		salmanPL.NetProfit != "-26800000" {
		t.Fatalf("salman P&L mismatch: %+v", salmanPL)
	}
	if salmanPL.FoodCostPercent == nil || *salmanPL.FoodCostPercent != "108.33" {
		t.Fatalf("salman food_cost_percent = %v, want 108.33", salmanPL.FoodCostPercent)
	}
	if salmanPL.LaborCostPercent == nil || *salmanPL.LaborCostPercent != "52.88" {
		t.Fatalf("salman labor_cost_percent = %v, want 52.88", salmanPL.LaborCostPercent)
	}
	if salmanPL.OutsideProfit.Assets.Out != "32000000" ||
		salmanPL.OutsideProfit.Owner.In != "25000000" ||
		salmanPL.OutsideProfit.Financing.Out != "3000000" ||
		salmanPL.OutsideProfit.HeldForOthers.In != "1900000" ||
		salmanPL.OutsideProfit.Transfers.Out != "8000000" {
		t.Fatalf("salman outside-profit mismatch: %+v", salmanPL.OutsideProfit)
	}

	// 4. Cash per money account for org-wide, Qaren, and Salman equals hand-computed IRR balances.
	// TotalBalanceMinor excludes kind='personal' accounts (-17,000,000 and -9,500,000).
	orgCash := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash", "admin-1", nil))
	if orgCash.TotalBalanceMinor != "-900500000" {
		t.Fatalf("org cash total = %s, want -900500000", orgCash.TotalBalanceMinor)
	}
	balByLabel := make(map[string]string, len(orgCash.Accounts))
	for _, a := range orgCash.Accounts {
		balByLabel[a.Label] = a.BalanceMinorUnits
	}
	wantBalances := map[string]string{
		"صندوق نقدی قارن":          "-15500000",
		"صندوق نقدی سلمان":         "-112500000",
		"صندوق انعام قارن":         "17000000",
		"صندوق انعام سلمان":        "19000000",
		"تنخواه آشپزخانه قارن":     "-3000000",
		"تنخواه شعبه سلمان":        "-43500000",
		"کارتخوان پذیرش قارن":      "185000000",
		"کارتخوان پذیرش سلمان":     "0",
		"حساب جاری سامان مرکزی":    "-1249500000",
		"کارت خرید ملت فرایتو":     "0",
		"حساب تسویه اسنپ‌فود":      "302500000",
		"کارت شخصی امیرحسین رضایی": "-17000000",
		"کارت شخصی مهدی کریمی":     "-9500000",
	}
	for label, want := range wantBalances {
		if got := balByLabel[label]; got != want {
			t.Fatalf("account %q balance = %q, want %q", label, got, want)
		}
	}

	qarenCash := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash?site="+h.qarenID.String(), "admin-1", nil))
	if qarenCash.TotalBalanceMinor != "183500000" || len(qarenCash.Accounts) != 4 {
		t.Fatalf("qaren cash = %+v, want total=183500000 across 4 accounts", qarenCash)
	}
	salmanCash := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash?site="+h.salmanID.String(), "admin-1", nil))
	if salmanCash.TotalBalanceMinor != "-137000000" || len(salmanCash.Accounts) != 4 {
		t.Fatalf("salman cash = %+v, want total=-137000000 across 4 accounts", salmanCash)
	}

	// 5. Point-in-time cash (?at=...) excludes later movements (tips-payout was at daysBack=1).
	atBeforeTipsPayout := expenses.DemoReferenceDate.AddDate(0, 0, -2).UTC().Format(time.RFC3339)
	earlyCash := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash?site="+h.qarenID.String()+"&at="+atBeforeTipsPayout, "admin-1", nil))
	for _, a := range earlyCash.Accounts {
		if a.IsTipBox && a.BalanceMinorUnits != "26000000" {
			t.Fatalf("tip-qaren at -2d = %s, want 26000000 before tips-payout", a.BalanceMinorUnits)
		}
	}

	// 6. Totals grouped by site, category, nature, and recorder + CSV endpoints.
	for _, gb := range []string{"site", "category", "recorder", "nature"} {
		tot := decodeReport[reports.TotalsReport](t, h.req(t, http.MethodGet, "/api/v1/reports/totals?group_by="+gb+"&unit=TOMAN", "admin-1", nil))
		if tot.GroupBy != gb || len(tot.Groups) == 0 {
			t.Fatalf("totals group_by=%s empty: %+v", gb, tot)
		}
	}
	for _, csvPath := range []string{"/api/v1/reports/profit-and-loss.csv", "/api/v1/reports/cash.csv", "/api/v1/reports/totals.csv?group_by=nature"} {
		resp := h.req(t, http.MethodGet, csvPath, "admin-1", nil)
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s status=%d err=%v", csvPath, resp.StatusCode, err)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/csv") {
			t.Fatalf("GET %s Content-Type=%q", csvPath, ct)
		}
		if rows, csvErr := csv.NewReader(strings.NewReader(string(body))).ReadAll(); csvErr != nil || len(rows) < 2 {
			t.Fatalf("GET %s invalid CSV: err=%v rows=%d", csvPath, csvErr, len(rows))
		}
	}
}

func TestReportsUSDStoredEquivalentsIgnoreNewerRates(t *testing.T) {
	h := newReportsHarness(t, true)

	beforePL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=USD", "admin-1", nil))
	if beforePL.Unit != "USD" || beforePL.Decimals != 2 {
		t.Fatalf("unexpected USD unit metadata: unit=%s decimals=%d", beforePL.Unit, beforePL.Decimals)
	}
	if beforePL.ValuationWarnings.StaleCount != 1 ||
		beforePL.ValuationWarnings.MissingCount != 1 ||
		beforePL.ValuationWarnings.MissingIRRMinor != "95000000" {
		t.Fatalf("USD valuation warnings mismatch: %+v", beforePL.ValuationWarnings)
	}
	beforeTotals := decodeReport[reports.TotalsReport](t, h.req(t, http.MethodGet, "/api/v1/reports/totals?group_by=site&unit=USD", "admin-1", nil))

	// Insert a dramatically different later USD rate quote (1,500,000 IRR/USD vs ~700,000).
	// Stored USD equivalents on existing entries MUST NOT change.
	if _, err := h.ratesStore.InsertManualQuote(context.Background(), rates.ManualQuoteInput{
		UnitCode:  "USD",
		RateInIRR: "1500000",
		QuotedAt:  expenses.DemoReferenceDate.Add(48 * time.Hour),
		Actor:     "staff-1",
		Reason:    "later rate spike must not rewrite historical report equivalents",
	}); err != nil {
		t.Fatalf("InsertManualQuote: %v", err)
	}

	afterPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=USD", "admin-1", nil))
	afterTotals := decodeReport[reports.TotalsReport](t, h.req(t, http.MethodGet, "/api/v1/reports/totals?group_by=site&unit=USD", "admin-1", nil))

	if afterPL.Sales.Net != beforePL.Sales.Net ||
		afterPL.CostOfSales.Total != beforePL.CostOfSales.Total ||
		afterPL.NetProfit != beforePL.NetProfit ||
		afterTotals.TotalNet != beforeTotals.TotalNet {
		t.Fatalf("later USD quote altered stored-equivalent report:\nbeforePL=%+v\nafterPL=%+v", beforePL, afterPL)
	}

	// GOLD_18K_GRAM unit works and unknown unit fails 400.
	goldPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=GOLD_18K_GRAM", "admin-1", nil))
	if goldPL.Unit != "GOLD_18K_GRAM" || goldPL.Decimals != 3 {
		t.Fatalf("unexpected gold unit metadata: %+v", goldPL)
	}
	badUnit := h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=BTC", "admin-1", nil)
	_ = badUnit.Body.Close()
	if badUnit.StatusCode != http.StatusBadRequest {
		t.Fatalf("unknown unit status = %d, want 400", badUnit.StatusCode)
	}
}

func TestReportsSiteManagerScopeAndPayrollMasking(t *testing.T) {
	h := newReportsHarness(t, true)

	// Site-scoped caller for Qaren sees ONLY Qaren entries & Qaren accounts, with payroll masked.
	qarenPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=TOMAN", "mgr-qaren", nil))
	if qarenPL.Sales.Net != "48500000" || qarenPL.NetProfit != "-85250000" {
		t.Fatalf("mgr-qaren P&L leaked other site: %+v", qarenPL)
	}
	if !qarenPL.Staff.PayrollMasked || qarenPL.Staff.MaskedCount != 1 || len(qarenPL.Staff.ByPerson) != 0 {
		t.Fatalf("mgr-qaren should have masked staff payroll without per-person rows: %+v", qarenPL.Staff)
	}

	// Requesting Salman explicitly as Qaren site manager is refused with 403.
	forbiddenPL := h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?site="+h.salmanID.String(), "mgr-qaren", nil)
	_ = forbiddenPL.Body.Close()
	if forbiddenPL.StatusCode != http.StatusForbidden {
		t.Fatalf("mgr-qaren requesting salman P&L status = %d, want 403", forbiddenPL.StatusCode)
	}

	qarenCash := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash", "mgr-qaren", nil))
	if qarenCash.TotalBalanceMinor != "183500000" || len(qarenCash.Accounts) != 4 {
		t.Fatalf("mgr-qaren cash = %+v, want only Qaren's 4 accounts (183500000)", qarenCash)
	}
	forbiddenCash := h.req(t, http.MethodGet, "/api/v1/reports/cash?site="+h.salmanID.String(), "mgr-qaren", nil)
	_ = forbiddenCash.Body.Close()
	if forbiddenCash.StatusCode != http.StatusForbidden {
		t.Fatalf("mgr-qaren requesting salman cash status = %d, want 403", forbiddenCash.StatusCode)
	}

	// Accountant (org-wide, lacks people.manage/people.payroll.read) sees org aggregate with payroll masked.
	accPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=TOMAN", "accountant-1", nil))
	if accPL.Staff.Total != "39700000" || !accPL.Staff.PayrollMasked || accPL.Staff.MaskedCount != 2 || len(accPL.Staff.ByPerson) != 0 {
		t.Fatalf("accountant should see masked staff aggregate: %+v", accPL.Staff)
	}
	accTotals := decodeReport[reports.TotalsReport](t, h.req(t, http.MethodGet, "/api/v1/reports/totals?group_by=recorder&unit=TOMAN", "accountant-1", nil))
	hasMaskedPayrollBucket := false
	for _, g := range accTotals.Groups {
		if g.Key == "masked:payroll" && g.Masked && g.MaskedCount == 2 && g.OutAmount == "38500000" {
			hasMaskedPayrollBucket = true
		}
	}
	if !hasMaskedPayrollBucket {
		t.Fatalf("accountant recorder totals missing masked:payroll bucket for 38500000 (22M+16.5M): %+v", accTotals.Groups)
	}

	// Admin (holds people.manage) sees unmasked per-person rows in Staff.ByPerson.
	adminPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=TOMAN", "admin-1", nil))
	if adminPL.Staff.PayrollMasked || len(adminPL.Staff.ByPerson) != 2 {
		t.Fatalf("admin should see 2 unmasked person rows: %+v", adminPL.Staff)
	}
}

func TestReportsReadReachesReferenceUnitsOnly(t *testing.T) {
	h := newReportsHarness(t, true)

	// reports.read alone reads reference units, org-wide and site-scoped.
	for _, subj := range []string{"reports-only", "mgr-qaren"} {
		resp := h.req(t, http.MethodGet, "/api/v1/reference-units", subj, nil)
		raw, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "GOLD_18K_GRAM") {
			t.Fatalf("%s GET /reference-units status=%d body=%s, want 200 with units", subj, resp.StatusCode, raw)
		}
	}

	// A caller without reports.read, finance.entries.read or .own is refused.
	resp := h.req(t, http.MethodGet, "/api/v1/reference-units", "sites-only", nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("sites-only GET /reference-units status=%d, want 403", resp.StatusCode)
	}

	// The widening covers reference-units only: rate-quotes still needs finance entries read.
	resp = h.req(t, http.MethodGet, "/api/v1/rate-quotes?unit=USD", "reports-only", nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("reports-only GET /rate-quotes status=%d, want 403", resp.StatusCode)
	}
}

func TestReportsCashIsCurrencyOnly(t *testing.T) {
	h := newReportsHarness(t, true)

	// Default and the account currency stay unchanged.
	base := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash", "admin-1", nil))
	if base.TotalBalanceMinor != "-900500000" {
		t.Fatalf("default cash total = %s, want -900500000", base.TotalBalanceMinor)
	}
	for _, unit := range []string{"IRR", "toman"} {
		got := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash?unit="+unit, "admin-1", nil))
		if got.TotalBalanceMinor != base.TotalBalanceMinor {
			t.Fatalf("cash unit=%s total = %s, want %s", unit, got.TotalBalanceMinor, base.TotalBalanceMinor)
		}
	}

	// A reference unit is refused on both the JSON and CSV routes.
	for _, path := range []string{"/api/v1/reports/cash?unit=USD", "/api/v1/reports/cash?unit=usd", "/api/v1/reports/cash.csv?unit=GOLD_18K_GRAM"} {
		resp := h.req(t, http.MethodGet, path, "admin-1", nil)
		raw, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "unit_not_supported") {
			t.Fatalf("%s status=%d body=%s, want 400 unit_not_supported", path, resp.StatusCode, raw)
		}
	}
}

func TestReportsSalesDayCloseIntegrationAndTenancyIsolation(t *testing.T) {
	h := newReportsHarness(t, false)
	ctx := tenancy.WithOrg(context.Background(), h.orgID)

	// Create cash box, tip box, and POS terminal for Qaren.
	cashBox, err := h.expStore.InsertMoneyAccount(ctx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "Cash Box Qaren", SiteID: &h.qarenID, ActorSubject: "admin-1",
	})
	if err != nil {
		t.Fatalf("InsertMoneyAccount cashBox: %v", err)
	}
	if _, err := h.expStore.InsertMoneyAccount(ctx, expenses.MoneyAccountInput{
		Kind: expenses.KindCashBox, Label: "Tip Box Qaren", SiteID: &h.qarenID, IsTipBox: true, ActorSubject: "admin-1",
	}); err != nil {
		t.Fatalf("InsertMoneyAccount tipBox: %v", err)
	}
	posAcc, err := h.expStore.InsertMoneyAccount(ctx, expenses.MoneyAccountInput{
		Kind: expenses.KindPOSTerminal, Label: "POS Qaren", SiteID: &h.qarenID, ActorSubject: "admin-1",
	})
	if err != nil {
		t.Fatalf("InsertMoneyAccount posAcc: %v", err)
	}

	// Map payment methods for Qaren.
	mapResp := h.req(t, http.MethodPut, "/api/v1/sales/sites/"+h.qarenID.String()+"/payment-method-accounts", "admin-1", map[string]any{
		"mappings": []map[string]any{
			{"payment_method": "cash", "money_account_id": cashBox.ID},
			{"payment_method": "card_on_pos", "money_account_id": posAcc.ID},
		},
	})
	_ = mapResp.Body.Close()
	if mapResp.StatusCode != http.StatusOK {
		t.Fatalf("PUT payment-method-accounts status = %d", mapResp.StatusCode)
	}

	// List channels to grab dine_in channel ID.
	chResp := h.req(t, http.MethodGet, "/api/v1/sales/channels", "admin-1", nil)
	var channels []struct {
		ID   string `json:"id"`
		Kind string `json:"kind"`
	}
	chBody, _ := io.ReadAll(chResp.Body)
	_ = chResp.Body.Close()
	if err := json.Unmarshal(chBody, &channels); err != nil || len(channels) == 0 {
		t.Fatalf("list channels (%s): %v", string(chBody), err)
	}
	dineInID := channels[0].ID

	// Create and close a day close with 5,000,000 IRR cash + 10,000,000 IRR POS + 500,000 IRR cash tip.
	dcResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes", "admin-1", map[string]any{
		"site_id":            h.qarenID.String(),
		"business_date":      "2026-11-10",
		"counted_cash_minor": 5_000_000,
		"lines": []map[string]any{
			{"channel_id": dineInID, "payment_method": "cash", "amount_minor": 5_000_000, "order_count": 12},
			{"channel_id": dineInID, "payment_method": "card_on_pos", "amount_minor": 10_000_000, "order_count": 20},
		},
		"tips": []map[string]any{
			{"payment_method": "cash", "split_mode": "shared", "amount_minor": 500_000},
		},
	})
	var dc struct {
		ID      string `json:"id"`
		Version int    `json:"version"`
	}
	dcRaw, _ := io.ReadAll(dcResp.Body)
	_ = dcResp.Body.Close()
	if dcResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST day-closes status=%d body=%s", dcResp.StatusCode, string(dcRaw))
	}
	_ = json.Unmarshal(dcRaw, &dc)

	closeResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dc.ID+"/close", "admin-1", map[string]any{
		"expected_version": dc.Version,
	})
	closeRaw, _ := io.ReadAll(closeResp.Body)
	_ = closeResp.Body.Close()
	if closeResp.StatusCode != http.StatusOK {
		t.Fatalf("POST day-closes/close status=%d body=%s", closeResp.StatusCode, string(closeRaw))
	}
	_ = json.Unmarshal(closeRaw, &dc)

	pl := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?from=2026-11-10&to=2026-11-11&unit=IRR", "admin-1", nil))
	if pl.Sales.Net != "15000000" || pl.NetProfit != "15000000" {
		t.Fatalf("closed day-close P&L = %+v, want sales.net=15000000 and net_profit=15000000 (tips excluded)", pl)
	}
	if pl.OutsideProfit.HeldForOthers.In != "500000" {
		t.Fatalf("tips should appear in outside_profit.held_for_others: %+v", pl.OutsideProfit.HeldForOthers)
	}
	if pl.SalesSummary == nil || pl.SalesSummary.ClosedCount != 1 || len(pl.SalesSummary.ByChannel) != 1 || pl.SalesSummary.ByChannel[0].AmountMinor != 15_000_000 {
		t.Fatalf("sales_summary mismatch: %+v", pl.SalesSummary)
	}

	// Reopening reverses the posted entries, bringing net sales and net profit back to 0.
	reopenResp := h.req(t, http.MethodPost, "/api/v1/sales/day-closes/"+dc.ID+"/reopen", "admin-1", map[string]any{
		"expected_version": dc.Version,
		"reason":           "recount shift",
	})
	_ = reopenResp.Body.Close()
	if reopenResp.StatusCode != http.StatusOK {
		t.Fatalf("reopen status = %d", reopenResp.StatusCode)
	}

	reopenedPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?from=2026-11-10&to=2026-11-11&unit=IRR", "admin-1", nil))
	if reopenedPL.Sales.Net != "0" || reopenedPL.NetProfit != "0" || reopenedPL.OutsideProfit.HeldForOthers.Net != "0" {
		t.Fatalf("reopened day-close should reverse to 0, got %+v", reopenedPL)
	}
	if reopenedPL.SalesSummary == nil || reopenedPL.SalesSummary.OpenCount != 1 || reopenedPL.SalesSummary.OpenTotalMinor != "15000000" {
		t.Fatalf("reopened sales_summary mismatch: %+v", reopenedPL.SalesSummary)
	}

	// Tenancy isolation: otherOrg sees 0 entries and 0 accounts from org1.
	otherPL := decodeReport[reports.ProfitAndLossReport](t, h.req(t, http.MethodGet, "/api/v1/reports/profit-and-loss?unit=IRR", "other-admin", nil))
	if otherPL.Sales.Net != "0" || otherPL.NetProfit != "0" || otherPL.Sales.EntryCount != 0 {
		t.Fatalf("tenancy leak in P&L: %+v", otherPL)
	}
	otherCash := decodeReport[reports.CashReport](t, h.req(t, http.MethodGet, "/api/v1/reports/cash", "other-admin", nil))
	if len(otherCash.Accounts) != 0 || otherCash.TotalBalanceMinor != "0" {
		t.Fatalf("tenancy leak in Cash: %+v", otherCash)
	}
}
