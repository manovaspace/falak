package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/branding"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/imports"
	"github.com/manovaspace/falak/apps/api/internal/modules/inventory"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	ledgerstore "github.com/manovaspace/falak/apps/api/internal/modules/ledger/store"
	"github.com/manovaspace/falak/apps/api/internal/modules/notifications"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func seedPreviewEntitlementsAndBranding(ctx context.Context, db *sql.DB) error {
	org := tenancy.MustOrg(ctx)
	entStore := entitlements.NewPostgresStore(db)
	allModules := []entitlements.Module{
		entitlements.ModuleInventory,
		entitlements.ModuleFinance,
		entitlements.ModulePeople,
		entitlements.ModuleSales,
		entitlements.ModuleAssets,
		entitlements.ModuleImports,
	}
	for _, mod := range allModules {
		if err := entStore.Enable(ctx, org, mod, "seed:preview"); err != nil {
			if errors.Is(err, entitlements.ErrModuleNotInPlan) {
				log.Printf("skipping module %s (%v)", mod, err)
				continue
			}
			return fmt.Errorf("enable module %s: %w", mod, err)
		}
	}

	brandStore := branding.NewStore(db, nil)
	existing, err := brandStore.Get(ctx)
	if err != nil {
		return fmt.Errorf("get branding: %w", err)
	}
	if existing.PrimaryColor == nil {
		palette, err := branding.BuildPalette("#B82132", strPtr("#8D1523"))
		if err != nil {
			return err
		}
		if _, err := brandStore.Update(ctx, branding.UpdateInput{
			DisplayName:       strPtr("Fryto"),
			PrimaryColor:      palette.Primary,
			AccentColor:       palette.Accent,
			PrimaryForeground: palette.PrimaryForeground,
			UpdatedBy:         "seed:preview",
		}); err != nil {
			return fmt.Errorf("update fryto branding: %w", err)
		}
	}
	return nil
}

func seedPreviewOps(
	ctx context.Context,
	db *sql.DB,
	sites structure.DemoSites,
	discStore *discrepancies.PostgresStore,
	subjects expenses.DemoSubjectPort,
	ref time.Time,
) error {
	// 1. Discrepancies: tolerances, supplier unit conversions, open + resolved cases.
	orgID := tenancy.MustOrg(ctx)
	wholeChickenID := inventory.DemoItemIDForOrg(orgID, "PRO-CHK-WHL")
	potatoID := inventory.DemoItemIDForOrg(orgID, "PRD-POT-RUS")
	proteinPartyID := previewExpensesSeedID("party", "supplier-protein")
	bazaarPartyID := previewExpensesSeedID("party", "supplier-bazaar")

	pct := "3.0000"
	if _, err := discStore.UpsertTolerance(ctx, discrepancies.Tolerance{
		TargetType: "item",
		TargetID:   wholeChickenID,
		Percent:    &pct,
	}); err != nil {
		return fmt.Errorf("upsert tolerance: %w", err)
	}
	if _, err := discStore.UpsertUnitConversion(ctx, discrepancies.UpsertUnitConversionInput{
		SupplierPartyID: proteinPartyID,
		ItemID:          wholeChickenID,
		SupplierUnit:    "سبد ۱۵ کیلویی",
		StockUnit:       "kg",
		Factor:          "15",
	}); err != nil {
		return fmt.Errorf("upsert protein unit conversion: %w", err)
	}
	if _, err := discStore.UpsertUnitConversion(ctx, discrepancies.UpsertUnitConversionInput{
		SupplierPartyID: bazaarPartyID,
		ItemID:          potatoID,
		SupplierUnit:    "کیسه ۲۵ کیلویی",
		StockUnit:       "kg",
		Factor:          "25",
	}); err != nil {
		return fmt.Errorf("upsert potato unit conversion: %w", err)
	}

	existingDisc, _, err := discStore.List(ctx, discrepancies.ListFilter{Page: 1, PageSize: 50})
	if err != nil {
		return fmt.Errorf("list discrepancies: %w", err)
	}
	hasDiscKind := func(kind discrepancies.Kind) bool {
		for _, d := range existingDisc {
			if d.Kind == kind {
				return true
			}
		}
		return false
	}
	dueSoon := ref.AddDate(0, 0, 2)
	if !hasDiscKind(discrepancies.KindQuantityShort) {
		det1 := ref.AddDate(0, 0, -2)
		if _, err := discStore.Open(ctx, discrepancies.OpenInput{
			SiteID:       &sites.QarenID,
			Kind:         discrepancies.KindQuantityShort,
			Expected:     "215",
			Actual:       "202",
			Difference:   "-13",
			Unit:         "کیلوگرم",
			DetectedAt:   &det1,
			AssignedRole: "site_manager",
			DueOn:        &dueSoon,
			Note:         strPtr("کسری وزن تحویلی مرغ گرم نسبت به فاکتور پروتئین پگاه"),
			SourceRefs: []refs.Ref{{
				Module: "expenses",
				Type:   "expense",
				ID:     previewExpensesSeedID("entry", "fryto|qaren|chicken-w3"),
			}},
		}); err != nil {
			return fmt.Errorf("open quantity_short discrepancy: %w", err)
		}

	}
	if !hasDiscKind(discrepancies.KindCashOverShort) {
		det2 := ref.AddDate(0, 0, -1)
		if _, err := discStore.Open(ctx, discrepancies.OpenInput{
			SiteID:       &sites.SalmanID,
			Kind:         discrepancies.KindCashOverShort,
			Expected:     "34000000",
			Actual:       "33650000",
			Difference:   "-350000",
			Unit:         "ریال",
			DetectedAt:   &det2,
			AssignedRole: "accountant",
			DueOn:        &dueSoon,
			Note:         strPtr("مغایرت صندوق نقدی بستن روز شعبه سلمان"),
			SourceRefs: []refs.Ref{{
				Module: "expenses",
				Type:   "expense",
				ID:     previewExpensesSeedID("entry", "fryto|salman|produce-void-case"),
			}},
		}); err != nil {
			return fmt.Errorf("open cash_over_short discrepancy: %w", err)
		}

	}
	if !hasDiscKind(discrepancies.KindPriceVariance) {
		det3 := ref.AddDate(0, 0, -6)
		dResolved, err := discStore.Open(ctx, discrepancies.OpenInput{
			SiteID:       &sites.QarenID,
			Kind:         discrepancies.KindPriceVariance,
			Expected:     "400000",
			Actual:       "435000",
			Difference:   "35000",
			Unit:         "ریال",
			DetectedAt:   &det3,
			AssignedRole: "owner",
			Note:         strPtr("تغییر نرخ روز فیله مرغ در بازار"),
			SourceRefs: []refs.Ref{{
				Module: "expenses",
				Type:   "expense",
				ID:     previewExpensesSeedID("entry", "fryto|qaren|chicken-open-future"),
			}},
		})
		if err != nil {
			return fmt.Errorf("open price_variance discrepancy: %w", err)
		}
		if _, err := discStore.Resolve(ctx, dResolved.ID, discrepancies.ResolveInput{
			ResolutionKind: "explained",
			ResolutionNote: strPtr("افزایش قیمت مصوب تامین‌کننده تایید شد"),
			ActorSubject:   "seed-finance",
		}); err != nil {
			return fmt.Errorf("resolve price_variance discrepancy: %w", err)
		}
	}

	// 2. Bank Statement Import Batch (imports).
	impStore := imports.NewPostgresStore(db)
	expStore := expenses.NewPostgresStore(db, subjects)
	accounts, err := expStore.MoneyAccounts(ctx, expenses.MoneyAccountListFilter{IncludeInactive: true})
	if err != nil {
		return err
	}
	var samanID uuid.UUID
	for _, a := range accounts {
		if a.Label == "حساب جاری سامان مرکزی" {
			samanID = uuid.MustParse(a.ID)
			break
		}
	}
	if samanID != uuid.Nil {
		periodStart := ref.AddDate(0, 0, -14).Format("2006-01-02")
		periodEnd := ref.Format("2006-01-02")
		res, err := impStore.CreateBatch(ctx, imports.CreateInput{
			IdempotencyKey: "seed:preview|import|saman-statement-1",
			ScopeKind:      imports.ScopeAccount,
			AccountID:      &samanID,
			SourceKey:      "bank_saman",
			PeriodStart:    periodStart,
			PeriodEnd:      periodEnd,
			CreatedBy:      "seed-finance",
			Lines: []imports.LineInput{
				{
					ExternalID: "saman-stmt-1001",
					RawValues:  mustJSON(map[string]any{"date": ref.AddDate(0, 0, -10).Format("2006-01-02"), "amount": "-85000000", "description": "انتقال وجه به پروتئین پگاه", "reference": "TRF-SPR-901"}),
				},
				{
					ExternalID: "saman-stmt-1002",
					RawValues:  mustJSON(map[string]any{"date": ref.AddDate(0, 0, -5).Format("2006-01-02"), "amount": "-45000000", "description": "عوارض صنفی و شهرداری", "reference": "TAX-401"}),
				},
				{
					ExternalID: "saman-stmt-1003",
					RawValues:  mustJSON(map[string]any{"date": ref.AddDate(0, 0, -1).Format("2006-01-02"), "amount": "-1250000", "description": "کارمزد صدور دسته چک و خدمات بانکی", "reference": "FEE-SAMAN-01"}),
				},
			},
		})
		if err != nil {
			return fmt.Errorf("create import batch: %w", err)
		}
		if !res.Replayed && len(res.Batch.Lines) >= 2 {
			matchedID := previewExpensesSeedID("payment", "fryto|spread|protein")
			if _, err := impStore.ReviewLine(ctx, res.Batch.ID, res.Batch.Lines[0].ID, imports.ReviewInput{
				Action:          imports.ActionMatch,
				MatchedRecordID: &matchedID,
				ReviewedBy:      "seed-finance",
			}); err != nil {
				return fmt.Errorf("review import line 1: %w", err)
			}
			if _, err := impStore.ReviewLine(ctx, res.Batch.ID, res.Batch.Lines[1].ID, imports.ReviewInput{
				Action:     imports.ActionSkip,
				ReviewedBy: "seed-finance",
			}); err != nil {
				return fmt.Errorf("review import line 2: %w", err)
			}
		}
	}

	// 3. Notifications for all access subjects currently in the org.
	notifStore := notifications.NewPostgresStore(db)
	org := tenancy.MustOrg(ctx)
	var recipients []string
	rows, err := db.QueryContext(ctx, `SELECT subject_id FROM identity.access_subjects WHERE org_id = $1`, org)
	if err != nil {
		return fmt.Errorf("list access subjects: %w", err)
	}
	for rows.Next() {
		var subj string
		if err := rows.Scan(&subj); err != nil {
			_ = rows.Close()
			return err
		}
		recipients = append(recipients, subj)
	}
	_ = rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	if len(recipients) > 0 {
		notifs := []struct {
			dedup, kind, titleKey string
			params                map[string]any
		}{
			{"seed:notif:cheque-due", "cheque_due", "notifications.cheque.due_today", map[string]any{"count": 1}},
			{"seed:notif:discrepancy", "discrepancy_opened", "notifications.discrepancy.opened", map[string]any{"kind": "quantity_short"}},
			{"seed:notif:day-close", "day_close_open", "notifications.sales.day_close_open", map[string]any{"site": "قارن"}},
		}
		for _, n := range notifs {
			dk := n.dedup
			if _, err := notifStore.Notify(ctx, notifications.CreateInput{
				RecipientSubjects: recipients,
				Kind:              n.kind,
				TitleKey:          n.titleKey,
				Params:            n.params,
				DedupKey:          &dk,
			}); err != nil {
				return fmt.Errorf("seed notification %s: %w", n.dedup, err)
			}
		}
	}

	return nil
}

func seedPreviewLedgerAndFiscalPeriod(ctx context.Context, db *sql.DB, ref time.Time) error {
	org := tenancy.MustOrg(ctx)
	if _, err := expenses.BackfillLedger(ctx, db, org, 200); err != nil {
		return fmt.Errorf("backfill ledger: %w", err)
	}
	prevMonth := ledger.JalaliMonthOf(ref.AddDate(0, 0, -31))
	curMonth := ledger.JalaliMonthOf(ref)
	if prevMonth.Year != curMonth.Year || prevMonth.Month != curMonth.Month {
		periodStore := ledgerstore.NewPeriodStore(db)
		if _, _, err := periodStore.Close(ctx, prevMonth, "seed-finance", ref.UTC()); err != nil {
			return fmt.Errorf("close previous fiscal period %d/%02d: %w", prevMonth.Year, prevMonth.Month, err)
		}
	}
	return nil
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return raw
}
