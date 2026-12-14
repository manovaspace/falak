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
	"github.com/manovaspace/orbit-auth/tenancy"
)

func seedPreviewAssets(
	ctx context.Context,
	db *sql.DB,
	sites structure.DemoSites,
	discStore *discrepancies.PostgresStore,
	ref time.Time,
) error {
	store := assets.NewPostgresStore(db)
	org := tenancy.MustOrg(ctx)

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
	courierHosseinID := previewExpensesSeedID("party", "courier-hossein")

	acquiredDate := ref.AddDate(0, -6, 0).Format("2006-01-02")
	recentDate := ref.AddDate(0, 0, -21).Format("2006-01-02")
	olderDate := ref.AddDate(-2, 0, 0).Format("2006-01-02")
	openingDate := ref.AddDate(-1, -6, 0).Format("2006-01-02")
	foundDate := ref.AddDate(0, 0, -40).Format("2006-01-02")
	warrantyDate := ref.AddDate(1, 6, 0).Format("2006-01-02")
	saleKind := assets.DisposalSale
	scrapKind := assets.DisposalScrap

	type assetSpec struct {
		code         string
		classID      uuid.UUID
		name         string
		brand        string
		model        string
		serial       string
		siteID       uuid.UUID
		locLabel     string
		initialLoc   string
		custodian    *uuid.UUID
		assignOnMove bool
		ownership    string
		acquisition  string
		acquired     string
		costMinor    *int64
		insuredUntil string
		insuranceRef string
		targetStatus assets.Status
		disposalKind *assets.DisposalKind
		statusNote   string
		warranty     *string
		note         string
	}
	cost := func(v int64) *int64 { return &v }
	specs := []assetSpec{
		{
			code:         "FRY-EQ-001",
			classID:      kitchenClass.ID,
			name:         "سرخ‌کن صنعتی دو لگن قارن",
			brand:        "Pitco",
			model:        "SG14-2",
			serial:       "PTC-2024-1187",
			siteID:       sites.QarenID,
			locLabel:     "خط سرخ‌کن آشپزخانه",
			custodian:    &staffMehdiID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     acquiredDate,
			costMinor:    cost(680_000_000),
			targetStatus: assets.StatusInService,
			warranty:     &warrantyDate,
			note:         "سرویس دوره‌ای هر ۹۰ روز",
		},
		{
			code:         "FRY-EQ-002",
			classID:      kitchenClass.ID,
			name:         "سرخ‌کن رومیزی شعبه سلمان",
			brand:        "Arta",
			model:        "AT-FRY-40",
			serial:       "AT-40-09231",
			siteID:       sites.SalmanID,
			locLabel:     "آشپزخانه شعبه سلمان",
			initialLoc:   "انبار موقت سلمان",
			custodian:    &staffNedaID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     recentDate,
			costMinor:    cost(320_000_000),
			targetStatus: assets.StatusInService,
			warranty:     &warrantyDate,
			note:         "خریداری‌شده از آرتا تجهیزات",
		},
		{
			code:         "FRY-CLD-001",
			classID:      coldClass.ID,
			name:         "کمپرسور سردخانه مرکزی قارن",
			brand:        "Bitzer",
			model:        "4TCS-8.2",
			serial:       "BZ-82-55104",
			siteID:       sites.QarenID,
			locLabel:     "سردخانه مرکزی",
			custodian:    &staffMehdiID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     acquiredDate,
			costMinor:    cost(950_000_000),
			insuredUntil: ref.AddDate(0, 9, 0).Format("2006-01-02"),
			insuranceRef: "بیمه آتش‌سوزی و شکست ۱۴۰۵/۰۰۴۲۱",
			targetStatus: assets.StatusInService,
			note:         "مجهز به سنسور دمای دیجیتال",
		},
		{
			code:         "FRY-POS-001",
			classID:      posClass.ID,
			name:         "صندوق فروشگاهی و چاپگر حرارتی قارن",
			brand:        "Sunmi",
			model:        "T2s",
			serial:       "SM-T2S-77412",
			siteID:       sites.QarenID,
			locLabel:     "کانتر پذیرش قارن",
			initialLoc:   "انبار موقت قارن",
			custodian:    &staffNedaID,
			assignOnMove: true,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     acquiredDate,
			costMinor:    cost(145_000_000),
			targetStatus: assets.StatusInService,
			warranty:     &warrantyDate,
		},
		{
			code:         "FRY-EQ-003",
			classID:      kitchenClass.ID,
			name:         "هود و سانتریفیوژ صنعتی سلمان",
			brand:        "Arta",
			model:        "HD-300",
			siteID:       sites.SalmanID,
			locLabel:     "خط گریل سلمان",
			custodian:    &staffNedaID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     acquiredDate,
			costMinor:    cost(420_000_000),
			targetStatus: assets.StatusInRepair,
			statusNote:   "ارسال به تعمیرگاه برای تعویض تسمه فن",
			note:         "در حال تعویض تسمه فن",
		},
		{
			code:         "FRY-POS-002",
			classID:      posClass.ID,
			name:         "تبلت ثبت سفارش پیک موتوری",
			brand:        "Samsung",
			model:        "Tab A9",
			serial:       "SM-A9-33910",
			siteID:       sites.QarenID,
			locLabel:     "ایستگاه پیک قارن",
			custodian:    &courierRezaID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     acquiredDate,
			costMinor:    cost(75_000_000),
			targetStatus: assets.StatusInService,
		},
		{
			code:         "FRY-EQ-004",
			classID:      kitchenClass.ID,
			name:         "گریل برقی رومیزی رزرو قارن",
			brand:        "Arta",
			model:        "GR-200",
			siteID:       sites.QarenID,
			locLabel:     "انبار تجهیزات قارن",
			ownership:    assets.OwnershipOwnerLent,
			acquisition:  assets.AcquisitionOwnerContribution,
			acquired:     recentDate,
			costMinor:    cost(110_000_000),
			targetStatus: assets.StatusIdle,
			statusNote:   "کنار گذاشته شد تا زمان راه‌اندازی منوی پیک آخر هفته",
			note:         "آورده‌شده از سوی مالک برای پیک شلوغی",
		},
		{
			code:         "FRY-CLD-002",
			classID:      coldClass.ID,
			name:         "فریزر افقی دو دریچه سلمان",
			brand:        "Snowa",
			model:        "SN-FZ-480",
			siteID:       sites.SalmanID,
			locLabel:     "آشپزخانه شعبه سلمان",
			custodian:    &courierHosseinID,
			ownership:    assets.OwnershipLeased,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     acquiredDate,
			costMinor:    cost(290_000_000),
			insuredUntil: ref.AddDate(0, 4, 0).Format("2006-01-02"),
			insuranceRef: "بیمه اموال شعبه سلمان ۱۴۰۵/۰۰۱۸۸",
			targetStatus: assets.StatusInService,
			warranty:     &warrantyDate,
			note:         "لیزینگ از شرکت سردسازان پارس، سررسید اجاره سالانه",
		},
		{
			code:         "FRY-EQ-005",
			classID:      kitchenClass.ID,
			name:         "میکسر خمیر صنعتی ۴۰ لیتری قارن",
			brand:        "Arta",
			model:        "MX-40",
			siteID:       sites.QarenID,
			locLabel:     "آشپزخانه قارن",
			custodian:    &staffMehdiID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionOpening,
			acquired:     openingDate,
			costMinor:    cost(280_000_000),
			targetStatus: assets.StatusInService,
			statusNote:   "ثبت اولیه دارایی در شروع بهره‌برداری",
		},
		{
			code:         "FRY-EQ-006",
			classID:      kitchenClass.ID,
			name:         "سرخ‌کن تک‌لگن قدیمی سلمان",
			brand:        "Arta",
			model:        "AT-FRY-20",
			siteID:       sites.SalmanID,
			locLabel:     "انبار تجهیزات سلمان",
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     olderDate,
			costMinor:    cost(120_000_000),
			targetStatus: assets.StatusDisposed,
			disposalKind: &saleKind,
			statusNote:   "فروش دستگاه قدیمی به خریدار دست‌دوم پس از راه‌اندازی سرخ‌کن جدید",
			note:         "فروخته شد؛ سند فروش در دفاتر ثبت شد",
		},
		{
			code:         "FRY-POS-003",
			classID:      posClass.ID,
			name:         "کیوسک سفارش‌گیری لمسی سلمان",
			brand:        "Sunmi",
			model:        "K2",
			siteID:       sites.SalmanID,
			locLabel:     "کانتر پذیرش سلمان",
			custodian:    &staffNedaID,
			ownership:    assets.OwnershipLandlord,
			acquisition:  assets.AcquisitionOpening,
			acquired:     openingDate,
			costMinor:    cost(95_000_000),
			targetStatus: assets.StatusInService,
			note:         "در اختیار مالک ملک؛ صرفاً امانت بهره‌برداری",
		},
		{
			code:         "FRY-POS-004",
			classID:      posClass.ID,
			name:         "کارتخوان سیار پرتابل قارن",
			brand:        "Pax",
			model:        "A920",
			serial:       "PX-A920-60421",
			siteID:       sites.QarenID,
			locLabel:     "کانتر پذیرش قارن",
			custodian:    &staffNedaID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionDonation,
			acquired:     acquiredDate,
			costMinor:    cost(18_000_000),
			targetStatus: assets.StatusLost,
			statusNote:   "در مسیر انتقال بین شعبه و پیک گم شد",
			note:         "اهدا شده از سوی بانک عامل؛ پرونده مفقودی ثبت شد",
		},
		{
			code:         "FRY-EQ-007",
			classID:      kitchenClass.ID,
			name:         "ترازوی دیجیتال ۳۰ کیلویی آشپزخانه",
			brand:        "Kern",
			model:        "FC-30K",
			siteID:       sites.QarenID,
			locLabel:     "ایستگاه توزین آشپزخانه",
			custodian:    &staffMehdiID,
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionFound,
			acquired:     foundDate,
			targetStatus: assets.StatusInService,
			statusNote:   "پیدا شده در انبار قدیمی و ثبت در دارایی‌ها",
			note:         "در انبار قدیمی پیدا شد و پس از کالیبراسیون ثبت گردید",
		},
		{
			code:         "FRY-EQ-008",
			classID:      kitchenClass.ID,
			name:         "جرثقیل دستی بالابر بشکه سلمان",
			brand:        "Arta",
			model:        "HL-100",
			siteID:       sites.SalmanID,
			locLabel:     "انبار تجهیزات سلمان",
			ownership:    assets.OwnershipOwned,
			acquisition:  assets.AcquisitionPurchase,
			acquired:     olderDate,
			costMinor:    cost(35_000_000),
			targetStatus: assets.StatusDisposed,
			disposalKind: &scrapKind,
			statusNote:   "اسقاط به دلیل فرسودگی و نبود قطعه یدکی",
			note:         "اسقاط و از سامانه خارج شد",
		},
	}

	seededAssets := make([]assets.Asset, 0, len(specs))
	for _, sp := range specs {
		var current assets.Asset
		existing, err := store.GetAssetByCode(ctx, sp.code)
		if err == nil {
			current = existing
		} else if !errors.Is(err, assets.ErrNotFound) {
			return fmt.Errorf("lookup asset %s: %w", sp.code, err)
		} else {
			locLabel := sp.locLabel
			if sp.initialLoc != "" {
				locLabel = sp.initialLoc
			}
			brand := sp.brand
			model := sp.model
			loc := locLabel
			var serial *string
			if sp.serial != "" {
				s := sp.serial
				serial = &s
			}
			var insured *string
			if sp.insuredUntil != "" {
				v := sp.insuredUntil
				insured = &v
			}
			var insuranceRef *string
			if sp.insuranceRef != "" {
				v := sp.insuranceRef
				insuranceRef = &v
			}
			var note *string
			if sp.note != "" {
				n := sp.note
				note = &n
			}
			custodian := sp.custodian
			if sp.assignOnMove {
				custodian = nil
			}
			created, err := store.CreateAsset(ctx, assets.Asset{
				ID:               previewSeedID("asset", sp.code),
				ClassID:          sp.classID,
				Code:             sp.code,
				Name:             sp.name,
				Brand:            &brand,
				Model:            &model,
				Serial:           serial,
				SiteID:           sp.siteID,
				LocationLabel:    &loc,
				CustodianPartyID: custodian,
				Ownership:        sp.ownership,
				AcquiredOn:       sp.acquired,
				Acquisition:      sp.acquisition,
				CostMinorUnits:   sp.costMinor,
				Quantity:         1,
				WarrantyUntil:    sp.warranty,
				InsuredUntil:     insured,
				InsuranceRef:     insuranceRef,
				Status:           assets.StatusInService,
				Notes:            note,
			}, "seed-finance", note)
			if err != nil {
				return fmt.Errorf("create asset %s: %w", sp.code, err)
			}
			current = created
		}

		if sp.initialLoc != "" {
			curLoc := ""
			if current.LocationLabel != nil {
				curLoc = *current.LocationLabel
			}
			if curLoc == sp.initialLoc {
				targetLoc := sp.locLabel
				note := strPtr("انتقال به محل بهره‌برداری")
				updated, err := store.UpdateAsset(ctx, current.ID, assets.Mutation{
					Actor: "seed-finance",
					Note:  note,
					Apply: func(a *assets.Asset) error {
						a.LocationLabel = &targetLoc
						if sp.assignOnMove && a.CustodianPartyID == nil {
							a.CustodianPartyID = sp.custodian
						}
						return nil
					},
				})
				if err != nil {
					return fmt.Errorf("move asset %s: %w", sp.code, err)
				}
				current = updated
			}
		}
		if sp.assignOnMove && current.CustodianPartyID == nil {
			updated, err := store.UpdateAsset(ctx, current.ID, assets.Mutation{
				Actor: "seed-finance",
				Note:  strPtr("تحویل به مسئول صندوق"),
				Apply: func(a *assets.Asset) error {
					a.CustodianPartyID = sp.custodian
					return nil
				},
			})
			if err != nil {
				return fmt.Errorf("assign asset %s: %w", sp.code, err)
			}
			current = updated
		}
		if sp.targetStatus != assets.StatusInService && current.Status != sp.targetStatus {
			noteText := sp.statusNote
			if noteText == "" {
				noteText = sp.note
			}
			updated, err := store.UpdateAsset(ctx, current.ID, assets.Mutation{
				Actor: "seed-finance",
				Note:  strPtr(noteText),
				Apply: func(a *assets.Asset) error {
					a.Status = sp.targetStatus
					if sp.disposalKind != nil {
						k := *sp.disposalKind
						a.DisposalKind = &k
					}
					return nil
				},
			})
			if err != nil {
				return fmt.Errorf("transition asset %s to %s: %w", sp.code, sp.targetStatus, err)
			}
			current = updated
		}
		seededAssets = append(seededAssets, current)
	}

	// 3. Asset Drafts from expense bill lines: one still open and one completed.
	if err := seedAssetDraft(ctx, db, store, "open",
		org, sites.SalmanID, "خرید ظروف نگهدارنده استیل از فروشگاه تجهیزات", 45_000_000,
		ref.AddDate(0, 0, -4), kitchenClass.ID, "", "", "", "", nil, false); err != nil {
		return err
	}
	if err := seedAssetDraft(ctx, db, store, "completed",
		org, sites.QarenID, "خرید میز کار استیل آشپزخانه قارن", 38_000_000,
		ref.AddDate(0, 0, -12), kitchenClass.ID,
		"میز کار استیل آماده‌سازی قارن", "استیل پارس", "TBL-180",
		"آشپزخانه قارن", &staffMehdiID, true); err != nil {
		return err
	}

	// 4. Asset counts.
	// Qaren has one closed count covering all five line results.
	existingQarenCounts, err := store.ListCounts(ctx, assets.SiteScopeFilter{}, &sites.QarenID)
	if err != nil {
		return fmt.Errorf("list qaren asset counts: %w", err)
	}
	if len(existingQarenCounts) == 0 {
		cnt, err := store.OpenCount(ctx, sites.QarenID, "seed-demo")
		if err != nil {
			return fmt.Errorf("open qaren asset count: %w", err)
		}
		qarenAssets, total, err := store.ListAssets(ctx, assets.ListFilter{
			SiteID:   &sites.QarenID,
			Page:     1,
			PageSize: 100,
		})
		if err != nil {
			return fmt.Errorf("list qaren assets for count: %w", err)
		}
		if total > len(qarenAssets) {
			return fmt.Errorf("qaren assets exceed one count page: total=%d got=%d", total, len(qarenAssets))
		}
		wrongLocLabel := "سردخانه فرعی آشپزخانه"
		for _, a := range qarenAssets {
			if a.Status == assets.StatusDisposed || a.Status == assets.StatusLost {
				continue
			}
			res := assets.ResultFound
			var note *string
			var foundLabel *string
			switch a.Code {
			case "FRY-POS-002":
				res = assets.ResultMissing
				note = strPtr("در ایستگاه پیک مشاهده نشد (احتمالاً همراه پیک است)")
			case "FRY-POS-001":
				res = assets.ResultDamaged
				note = strPtr("شکستگی قاب نمایشگر و نیاز به تعمیر")
			case "FRY-EQ-001":
				res = assets.ResultWrongLocation
				note = strPtr("در سردخانه فرعی مشاهده شد")
				foundLabel = &wrongLocLabel
			}
			if _, err := store.RecordCountLine(ctx, cnt.ID, "seed-demo", assets.LineInput{
				AssetID:            a.ID,
				Result:             res,
				Note:               note,
				FoundLocationLabel: foundLabel,
			}); err != nil {
				return fmt.Errorf("record qaren count line %s: %w", a.Code, err)
			}
		}
		// A Salman asset physically seen at Qaren is an unexpected find.
		if salmanAsset, err := store.GetAssetByCode(ctx, "FRY-EQ-002"); err == nil {
			if _, err := store.RecordCountLine(ctx, cnt.ID, "seed-demo", assets.LineInput{
				AssetID: salmanAsset.ID,
				Result:  assets.ResultUnexpected,
				Note:    strPtr("در انبار قارن به‌صورت اشتباه مشاهده شد"),
			}); err != nil {
				return fmt.Errorf("record unexpected qaren count line: %w", err)
			}
		} else if !errors.Is(err, assets.ErrNotFound) {
			return fmt.Errorf("lookup salman asset for unexpected count line: %w", err)
		}
		if _, _, err := store.CloseCount(ctx, cnt.ID, "seed-finance", seedAssetCountDiscrepancies{store: discStore}); err != nil {
			return fmt.Errorf("close qaren asset count: %w", err)
		}
	}

	// Salman has one open count with mixed lines so staff can continue counting.
	existingSalmanCounts, err := store.ListCounts(ctx, assets.SiteScopeFilter{}, &sites.SalmanID)
	if err != nil {
		return fmt.Errorf("list salman asset counts: %w", err)
	}
	if len(existingSalmanCounts) == 0 {
		cnt, err := store.OpenCount(ctx, sites.SalmanID, "seed-demo")
		if err != nil {
			return fmt.Errorf("open salman asset count: %w", err)
		}
		recordByCode := func(code, result string, note *string, foundLabel *string) error {
			a, err := store.GetAssetByCode(ctx, code)
			if errors.Is(err, assets.ErrNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			_, err = store.RecordCountLine(ctx, cnt.ID, "seed-demo", assets.LineInput{
				AssetID:            a.ID,
				Result:             result,
				Note:               note,
				FoundLocationLabel: foundLabel,
			})
			return err
		}
		wrongLoc := "انبار نوشیدنی سلمان"
		if err := recordByCode("FRY-CLD-002", assets.ResultFound, nil, nil); err != nil {
			return fmt.Errorf("record salman count found: %w", err)
		}
		if err := recordByCode("FRY-EQ-003", assets.ResultMissing,
			strPtr("برای تعمیر از سایت خارج شده"), nil); err != nil {
			return fmt.Errorf("record salman count missing: %w", err)
		}
		if err := recordByCode("FRY-EQ-002", assets.ResultWrongLocation,
			strPtr("در انبار نوشیدنی قرار دارد"), &wrongLoc); err != nil {
			return fmt.Errorf("record salman count wrong_location: %w", err)
		}
		if err := recordByCode("FRY-CLD-001", assets.ResultUnexpected,
			strPtr("کمپرسور قارن در سردخانه سلمان رؤیت شد"), nil); err != nil {
			return fmt.Errorf("record salman count unexpected: %w", err)
		}
	}

	return nil
}

func seedAssetDraft(
	ctx context.Context,
	db *sql.DB,
	store *assets.PostgresStore,
	key string,
	org uuid.UUID,
	siteID uuid.UUID,
	description string,
	costMinor int64,
	acquired time.Time,
	classID uuid.UUID,
	completeName, completeBrand, completeModel, completeLoc string,
	completeCustodian *uuid.UUID,
	complete bool,
) error {
	draftID := previewSeedID("asset-draft", key)
	lineID := previewSeedID("asset-draft-line", key)
	expenseID := previewSeedID("asset-draft-expense", key)
	acquiredDate := acquired.Format("2006-01-02")
	if _, err := db.ExecContext(ctx, `INSERT INTO assets.asset_drafts
		(id, org_id, source_expense_id, source_line_id, unit_index, site_id, description, quantity, split,
		 cost_minor_units, currency_code, acquired_on, seller_party_id)
		VALUES ($1, $2, $3, $4, 1, $5, $6, 1, 'per_unit', $7, 'IRR', $8::date, NULL)
		ON CONFLICT DO NOTHING`,
		draftID, org, expenseID, lineID, siteID, description, costMinor, acquiredDate); err != nil {
		return fmt.Errorf("insert asset draft %s: %w", key, err)
	}
	if !complete {
		return nil
	}
	draft, err := store.GetDraft(ctx, draftID)
	if err != nil {
		return fmt.Errorf("get asset draft %s: %w", key, err)
	}
	if draft.Status != assets.DraftOpen {
		return nil
	}
	var name, brand, model, loc *string
	if completeName != "" {
		name = strPtr(completeName)
	}
	if completeBrand != "" {
		brand = strPtr(completeBrand)
	}
	if completeModel != "" {
		model = strPtr(completeModel)
	}
	if completeLoc != "" {
		loc = strPtr(completeLoc)
	}
	if _, err := store.CompleteDraft(ctx, draftID, assets.CompleteInput{
		ClassID:          classID,
		Name:             name,
		Brand:            brand,
		Model:            model,
		LocationLabel:    loc,
		CustodianPartyID: completeCustodian,
	}, "seed-finance"); err != nil {
		return fmt.Errorf("complete asset draft %s: %w", key, err)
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
		Unit:       "عدد",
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
