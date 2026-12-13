package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/assets"
	"github.com/manovaspace/falak/apps/api/internal/modules/discrepancies"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
)

func seedPreviewAssets(
	ctx context.Context,
	db *sql.DB,
	sites structure.DemoSites,
	discStore *discrepancies.PostgresStore,
	ref time.Time,
) error {
	store := assets.NewPostgresStore(db)

	// 1. Asset Classes.
	existingClasses, err := store.ListClasses(ctx, true)
	if err != nil {
		return fmt.Errorf("list asset classes: %w", err)
	}
	classByName := make(map[string]assets.Class, len(existingClasses))
	for _, c := range existingClasses {
		classByName[c.Name] = c
	}

	ensureClass := func(name string, lifeMonths, residualPct, serviceDays int32) (assets.Class, error) {
		if existing, ok := classByName[name]; ok {
			return existing, nil
		}
		created, err := store.CreateClass(ctx, assets.Class{
			Name:                name,
			UsefulLifeMonths:    &lifeMonths,
			DepreciationMethod:  "straight_line",
			ResidualPercent:     &residualPct,
			ServiceIntervalDays: &serviceDays,
			IsActive:            true,
		})
		if err != nil {
			return assets.Class{}, err
		}
		classByName[name] = created
		return created, nil
	}

	kitchenClass, err := ensureClass("تجهیزات آشپزخانه صنعتی", 60, 10, 90)
	if err != nil {
		return fmt.Errorf("create kitchen asset class: %w", err)
	}
	coldClass, err := ensureClass("سرمایش و سردخانه", 84, 15, 180)
	if err != nil {
		return fmt.Errorf("create cold asset class: %w", err)
	}
	posClass, err := ensureClass("تجهیزات فروش و صندوق", 36, 5, 365)
	if err != nil {
		return fmt.Errorf("create pos asset class: %w", err)
	}

	// 2. Tagged Assets across Qaren and Salman.
	staffMehdiID := previewExpensesSeedID("party", "staff-mehdi")
	staffNedaID := previewExpensesSeedID("party", "staff-neda")
	courierRezaID := previewExpensesSeedID("party", "courier-reza")

	acquiredDate := ref.AddDate(0, -6, 0).Format("2006-01-02")
	recentDate := ref.AddDate(0, 0, -21).Format("2006-01-02")
	warrantyDate := ref.AddDate(1, 6, 0).Format("2006-01-02")

	type assetSpec struct {
		code      string
		classID   uuid.UUID
		name      string
		brand     string
		model     string
		siteID    uuid.UUID
		locLabel  string
		custodian *uuid.UUID
		acquired  string
		costMinor int64
		status    assets.Status
		warranty  *string
		note      string
	}
	specs := []assetSpec{
		{
			code:      "FRY-EQ-001",
			classID:   kitchenClass.ID,
			name:      "سرخ‌کن صنعتی دو لگن قارن",
			brand:     "Pitco",
			model:     "SG14-2",
			siteID:    sites.QarenID,
			locLabel:  "خط سرخ‌کن آشپزخانه",
			custodian: &staffMehdiID,
			acquired:  acquiredDate,
			costMinor: 680_000_000,
			status:    assets.StatusInService,
			warranty:  &warrantyDate,
			note:      "سرویس دوره‌ای هر ۹۰ روز",
		},
		{
			code:      "FRY-EQ-002",
			classID:   kitchenClass.ID,
			name:      "سرخ‌کن رومیزی شعبه سلمان",
			brand:     "Arta",
			model:     "AT-FRY-40",
			siteID:    sites.SalmanID,
			locLabel:  "آشپزخانه شعبه سلمان",
			custodian: &staffNedaID,
			acquired:  recentDate,
			costMinor: 320_000_000,
			status:    assets.StatusInService,
			warranty:  &warrantyDate,
			note:      "خریداری‌شده از آرتا تجهیزات",
		},
		{
			code:      "FRY-CLD-001",
			classID:   coldClass.ID,
			name:      "کمپرسور سردخانه مرکزی قارن",
			brand:     "Bitzer",
			model:     "4TCS-8.2",
			siteID:    sites.QarenID,
			locLabel:  "سردخانه مرکزی",
			custodian: &staffMehdiID,
			acquired:  acquiredDate,
			costMinor: 950_000_000,
			status:    assets.StatusInService,
			note:      "مجهز به سنسور دمای دیجیتال",
		},
		{
			code:      "FRY-POS-001",
			classID:   posClass.ID,
			name:      "صندوق فروشگاهی و چاپگر حرارتی قارن",
			brand:     "Sunmi",
			model:     "T2s",
			siteID:    sites.QarenID,
			locLabel:  "کانتر پذیرش قارن",
			custodian: &staffNedaID,
			acquired:  acquiredDate,
			costMinor: 145_000_000,
			status:    assets.StatusInService,
			warranty:  &warrantyDate,
		},
		{
			code:      "FRY-EQ-003",
			classID:   kitchenClass.ID,
			name:      "هود و سانتریفیوژ صنعتی سلمان",
			brand:     "Arta",
			model:     "HD-300",
			siteID:    sites.SalmanID,
			locLabel:  "خط گریل سلمان",
			custodian: &staffNedaID,
			acquired:  acquiredDate,
			costMinor: 420_000_000,
			status:    assets.StatusInRepair,
			note:      "در حال تعویض تسمه فن",
		},
		{
			code:      "FRY-POS-002",
			classID:   posClass.ID,
			name:      "تبلت ثبت سفارش پیک موتوری",
			brand:     "Samsung",
			model:     "Tab A9",
			siteID:    sites.QarenID,
			locLabel:  "ایستگاه پیک قارن",
			custodian: &courierRezaID,
			acquired:  acquiredDate,
			costMinor: 75_000_000,
			status:    assets.StatusInService,
		},
	}

	seededAssets := make([]assets.Asset, 0, len(specs))
	for _, sp := range specs {
		existing, err := store.GetAssetByCode(ctx, sp.code)
		if err == nil {
			seededAssets = append(seededAssets, existing)
			continue
		}
		if !errors.Is(err, assets.ErrNotFound) {
			return fmt.Errorf("lookup asset %s: %w", sp.code, err)
		}
		cost := sp.costMinor
		brand := sp.brand
		model := sp.model
		locLabel := sp.locLabel
		var note *string
		if sp.note != "" {
			n := sp.note
			note = &n
		}
		created, err := store.CreateAsset(ctx, assets.Asset{
			ID:               previewSeedID("asset", sp.code),
			ClassID:          sp.classID,
			Code:             sp.code,
			Name:             sp.name,
			Brand:            &brand,
			Model:            &model,
			SiteID:           sp.siteID,
			LocationLabel:    &locLabel,
			CustodianPartyID: sp.custodian,
			Ownership:        "owned",
			AcquiredOn:       sp.acquired,
			Acquisition:      "purchase",
			CostMinorUnits:   &cost,
			Quantity:         1,
			WarrantyUntil:    sp.warranty,
			Status:           sp.status,
			Notes:            note,
		}, "seed-finance", note)
		if err != nil {
			return fmt.Errorf("create asset %s: %w", sp.code, err)
		}
		seededAssets = append(seededAssets, created)
	}

	// 3. Seed 1 closed Asset Count at Qaren with 1 missing asset (opens an asset_count_difference discrepancy!).
	existingCounts, err := store.ListCounts(ctx, assets.SiteScopeFilter{}, &sites.QarenID)
	if err != nil {
		return fmt.Errorf("list asset counts: %w", err)
	}
	if len(existingCounts) == 0 {
		cnt, err := store.OpenCount(ctx, sites.QarenID, "seed-demo")
		if err != nil {
			return fmt.Errorf("open asset count: %w", err)
		}
		for _, a := range seededAssets {
			if a.SiteID != sites.QarenID {
				continue
			}
			res := "found"
			var note *string
			if a.Code == "FRY-POS-002" {
				res = "missing"
				note = strPtr("در ایستگاه پیک مشاهده نشد (احتمالاً همراه پیک است)")
			}
			if _, err := store.RecordCountLine(ctx, cnt.ID, "seed-demo", assets.LineInput{
				AssetID: a.ID,
				Result:  res,
				Note:    note,
			}); err != nil {
				return fmt.Errorf("record count line %s: %w", a.Code, err)
			}
		}
		if _, _, err := store.CloseCount(ctx, cnt.ID, "seed-finance", seedAssetCountDiscrepancies{store: discStore}); err != nil {
			return fmt.Errorf("close asset count: %w", err)
		}
	}

	return nil
}

type seedAssetCountDiscrepancies struct{ store *discrepancies.PostgresStore }

func (d seedAssetCountDiscrepancies) OpenCountDiscrepancyTx(ctx context.Context, tx *sql.Tx, in assets.CountDiscrepancy) (uuid.UUID, error) {
	created, err := d.store.OpenTx(ctx, tx, discrepancies.OpenInput{
		SiteID:     &in.SiteID,
		Kind:       discrepancies.KindAssetCountDifference,
		Expected:   fmt.Sprintf("%d", in.Expected),
		Actual:     fmt.Sprintf("%d", in.Actual),
		Difference: fmt.Sprintf("%d", in.Actual-in.Expected),
		Unit:       "unit",
		DetectedAt: &in.DetectedAt,
		SourceRefs: []refs.Ref{{
			Module: "assets",
			Type:   "asset_count_line",
			ID:     in.LineID,
		}},
		AssignedRole: "site_manager",
	})
	if err != nil {
		return uuid.Nil, err
	}
	return created.ID, nil
}

func (d seedAssetCountDiscrepancies) LineDiscrepancies(ctx context.Context, lineIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error) {
	return map[uuid.UUID]uuid.UUID{}, nil
}
