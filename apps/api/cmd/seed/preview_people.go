package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/app"
	"github.com/manovaspace/falak/apps/api/internal/httpapi"
	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/ledger"
	"github.com/manovaspace/falak/apps/api/internal/modules/parties"
	"github.com/manovaspace/falak/apps/api/internal/modules/people"
	"github.com/manovaspace/falak/apps/api/internal/modules/structure"
	"github.com/manovaspace/falak/apps/api/internal/platform/rates"
	"github.com/manovaspace/orbit-auth/tenancy"
)

func seedPreviewPeople(
	ctx context.Context,
	db *sql.DB,
	sites structure.DemoSites,
	partyStore *parties.PostgresStore,
	rateStore *rates.PostgresStore,
	subjects expenses.DemoSubjectPort,
	ref time.Time,
) error {
	expStore := expenses.NewPostgresStore(db, subjects).
		WithPartyReader(seedPartyReader{store: partyStore}).
		WithRates(httpapi.NewRatePort(rateStore))
	peopleStore := people.NewStore(db).
		WithParties(app.NewPeoplePartyPort(partyStore)).
		WithFinance(app.NewPeopleFinanceLedger(expStore))

	curJM := ledger.JalaliMonthOf(ref)
	prevRef := ref.AddDate(0, 0, -31)
	prevJM := ledger.JalaliMonthOf(prevRef)
	curPeriod := fmt.Sprintf("%04d-%02d", curJM.Year, curJM.Month)
	prevPeriod := fmt.Sprintf("%04d-%02d", prevJM.Year, prevJM.Month)

	state, exists, err := peopleStore.Get(ctx)
	if err != nil {
		return fmt.Errorf("get people state: %w", err)
	}
	if !exists {
		// Link emp-neda to the existing staff-neda party from demo seed so we do
		// not create a duplicate «ندا حسینی» party in current accounts.
		orgID := tenancy.MustOrg(ctx)
		staffNedaID := previewExpensesSeedID("party", "staff-neda")
		var engID uuid.UUID
		if err := db.QueryRowContext(ctx, `SELECT id FROM parties.engagements WHERE org_id = $1 AND party_id = $2 AND type = 'full_time' ORDER BY is_active DESC, created_at ASC LIMIT 1`, orgID, staffNedaID).Scan(&engID); err == nil {
			if _, err := db.ExecContext(ctx, `INSERT INTO people.employee_parties (org_id, employee_id, party_id, engagement_id) VALUES ($1, 'emp-neda', $2, $3) ON CONFLICT DO NOTHING`, orgID, staffNedaID, engID); err != nil {
				return fmt.Errorf("link emp-neda to staff-neda: %w", err)
			}
		}

		doc := map[string]any{
			"schemaVersion": 1,
			"employees": []map[string]any{
				{
					"id":            "emp-mehdi",
					"name":          "مهدی کریمی",
					"nameFa":        "مهدی کریمی",
					"position":      "سرآشپز",
					"positionFa":    "سرآشپز",
					"level":         3,
					"baseWageToman": 18000000,
					"allowances": map[string]int{
						"food": 1500000, "housing": 1200000, "seniority": 800000,
						"overtime": 1200000, "night": 0, "holiday": 600000, "child": 0, "marriage": 500000,
					},
					"deductions": map[string]int{"insurance": 1400000, "other": 0},
					"active":     true,
				},
				{
					"id":            "emp-neda",
					"name":          "ندا حسینی",
					"nameFa":        "ندا حسینی",
					"position":      "صندوقدار",
					"positionFa":    "صندوقدار",
					"level":         2,
					"baseWageToman": 13500000,
					"allowances": map[string]int{
						"food": 1200000, "housing": 900000, "seniority": 400000,
						"overtime": 600000, "night": 0, "holiday": 400000, "child": 0, "marriage": 0,
					},
					"deductions": map[string]int{"insurance": 1050000, "other": 0},
					"active":     true,
				},
				{
					"id":            "emp-reza",
					"name":          "رضا مرادی",
					"nameFa":        "رضا مرادی",
					"position":      "پیک موتوری",
					"positionFa":    "پیک موتوری",
					"level":         1,
					"baseWageToman": 9500000,
					"allowances": map[string]int{
						"food": 1000000, "housing": 700000, "seniority": 0,
						"overtime": 900000, "night": 400000, "holiday": 0, "child": 0, "marriage": 0,
					},
					"deductions": map[string]int{"insurance": 750000, "other": 0},
					"active":     true,
				},
				{
					"id":            "emp-hossein",
					"name":          "حسین صادقی",
					"nameFa":        "حسین صادقی",
					"position":      "آشپز خط سرخ‌کن",
					"positionFa":    "آشپز خط سرخ‌کن",
					"level":         2,
					"baseWageToman": 12000000,
					"allowances": map[string]int{
						"food": 1200000, "housing": 800000, "seniority": 300000,
						"overtime": 500000, "night": 300000, "holiday": 0, "child": 0, "marriage": 0,
					},
					"deductions": map[string]int{"insurance": 950000, "other": 0},
					"active":     true,
				},
				{
					"id":            "emp-parvin",
					"name":          "پروین اکبری",
					"nameFa":        "پروین اکبری",
					"position":      "کمک آشپز (بازنشسته)",
					"positionFa":    "کمک آشپز (بازنشسته)",
					"level":         1,
					"baseWageToman": 10500000,
					"allowances": map[string]int{
						"food": 1000000, "housing": 600000, "seniority": 200000,
						"overtime": 0, "night": 0, "holiday": 0, "child": 0, "marriage": 0,
					},
					"deductions": map[string]int{"insurance": 800000, "other": 0},
					"active":     false,
				},
			},
			"categories": []map[string]any{
				{
					"id":            "attendance",
					"labelEn":       "حضور و انضباط",
					"labelFa":       "حضور و انضباط",
					"maxBonusToman": 2000000,
					"metrics": []map[string]any{
						{"id": "attendance-punctuality", "labelEn": "عدم تأخیر", "labelFa": "عدم تأخیر"},
						{"id": "attendance-absence", "labelEn": "عدم غیبت", "labelFa": "عدم غیبت"},
						{"id": "attendance-leave", "labelEn": "مرخصی برنامه‌ریزی‌شده", "labelFa": "مرخصی برنامه‌ریزی‌شده"},
						{"id": "attendance-early", "labelEn": "حضور زودهنگام", "labelFa": "حضور زودهنگام"},
						{"id": "attendance-handover", "labelEn": "تحویل شیفت", "labelFa": "تحویل شیفت"},
						{"id": "attendance-breaks", "labelEn": "رعایت زمان استراحت", "labelFa": "رعایت زمان استراحت"},
					},
				},
				{
					"id":            "quality",
					"labelEn":       "کیفیت اجرایی",
					"labelFa":       "کیفیت اجرایی",
					"maxBonusToman": 3000000,
					"metrics": []map[string]any{
						{"id": "quality-preparation", "labelEn": "کیفیت آماده‌سازی", "labelFa": "کیفیت آماده‌سازی"},
						{"id": "quality-initiative", "labelEn": "ابتکار و آمادگی", "labelFa": "ابتکار و آمادگی"},
						{"id": "quality-product", "labelEn": "کیفیت محصول نهایی", "labelFa": "کیفیت محصول نهایی"},
						{"id": "quality-recipe", "labelEn": "پایبندی به دستور پخت", "labelFa": "پایبندی به دستور پخت"},
						{"id": "quality-customer", "labelEn": "رضایت مشتری", "labelFa": "رضایت مشتری"},
						{"id": "quality-speed", "labelEn": "سرعت خدمت‌رسانی", "labelFa": "سرعت خدمت‌رسانی"},
						{"id": "quality-cleanliness", "labelEn": "تمیزی ایستگاه", "labelFa": "تمیزی ایستگاه"},
						{"id": "quality-detail", "labelEn": "توجه به جزئیات", "labelFa": "توجه به جزئیات"},
					},
				},
				{
					"id":            "responsibility",
					"labelEn":       "مسئولیت‌پذیری",
					"labelFa":       "مسئولیت‌پذیری",
					"maxBonusToman": 2000000,
					"metrics": []map[string]any{
						{"id": "responsibility-ownership", "labelEn": "پذیرش مسئولیت", "labelFa": "پذیرش مسئولیت"},
						{"id": "responsibility-extra", "labelEn": "وظایف اضافه شیفت", "labelFa": "وظایف اضافه شیفت"},
						{"id": "responsibility-crisis", "labelEn": "مدیریت بحران", "labelFa": "مدیریت بحران"},
						{"id": "responsibility-report", "labelEn": "گزارش به‌موقع مشکل", "labelFa": "گزارش به‌موقع مشکل"},
						{"id": "responsibility-followup", "labelEn": "پیگیری تا حل مسئله", "labelFa": "پیگیری تا حل مسئله"},
					},
				},
				{
					"id":            "teamwork",
					"labelEn":       "همکاری تیمی",
					"labelFa":       "همکاری تیمی",
					"maxBonusToman": 1000000,
					"metrics": []map[string]any{
						{"id": "teamwork-respect", "labelEn": "احترام", "labelFa": "احترام"},
						{"id": "teamwork-training", "labelEn": "انتقال دانش", "labelFa": "انتقال دانش"},
						{"id": "teamwork-helping", "labelEn": "کمک به همکاران", "labelFa": "کمک به همکاران"},
						{"id": "teamwork-participation", "labelEn": "مشارکت تیمی", "labelFa": "مشارکت تیمی"},
						{"id": "teamwork-conflict", "labelEn": "مدیریت اختلاف", "labelFa": "مدیریت اختلاف"},
					},
				},
				{
					"id":            "profitability",
					"labelEn":       "سودآوری و فروش",
					"labelFa":       "سودآوری و فروش",
					"maxBonusToman": 1000000,
					"metrics": []map[string]any{
						{"id": "profitability-station", "labelEn": "عملکرد ایستگاه", "labelFa": "عملکرد ایستگاه"},
					},
				},
				{
					"id":            "learning",
					"labelEn":       "یادگیری",
					"labelFa":       "یادگیری",
					"maxBonusToman": 500000,
					"metrics": []map[string]any{
						{"id": "learning-progress", "labelEn": "پیشرفت یادگیری", "labelFa": "پیشرفت یادگیری"},
					},
				},
			},
			"evaluations": []map[string]any{
				{
					"employeeId": "emp-mehdi",
					"period":     prevPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 1, "attendance-absence": 1, "attendance-leave": 1,
						"attendance-early": 1, "attendance-handover": 1, "attendance-breaks": 0.5,
						"quality-preparation": 1, "quality-initiative": 1, "quality-product": 1,
						"quality-recipe": 1, "quality-customer": 1, "quality-speed": 0.5,
						"quality-cleanliness": 1, "quality-detail": 1,
						"responsibility-ownership": 1, "responsibility-extra": 1, "responsibility-crisis": 1,
						"responsibility-report": 1, "responsibility-followup": 1,
						"teamwork-respect": 1, "teamwork-training": 1, "teamwork-helping": 1,
						"teamwork-participation": 1, "teamwork-conflict": 1,
						"profitability-station": 1, "learning-progress": 0.5,
					},
				},
				{
					"employeeId": "emp-neda",
					"period":     prevPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 1, "attendance-absence": 1, "attendance-leave": 1,
						"attendance-early": 0.5, "attendance-handover": 1, "attendance-breaks": 1,
						"quality-preparation": 1, "quality-initiative": 0.5, "quality-product": 1,
						"quality-recipe": 1, "quality-customer": 1, "quality-speed": 1,
						"quality-cleanliness": 1, "quality-detail": 1,
						"responsibility-ownership": 1, "responsibility-extra": 0.5, "responsibility-crisis": 1,
						"responsibility-report": 1, "responsibility-followup": 1,
						"teamwork-respect": 1, "teamwork-training": 0.5, "teamwork-helping": 1,
						"teamwork-participation": 1, "teamwork-conflict": 1,
						"profitability-station": 1, "learning-progress": 1,
					},
				},
				{
					"employeeId": "emp-reza",
					"period":     prevPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 0.5, "attendance-absence": 1, "attendance-leave": 1,
						"attendance-early": 0.5, "attendance-handover": 0.5, "attendance-breaks": 1,
						"quality-preparation": 1, "quality-initiative": 1, "quality-product": 1,
						"quality-recipe": 0.5, "quality-customer": 1, "quality-speed": 1,
						"quality-cleanliness": 0.5, "quality-detail": 1,
						"responsibility-ownership": 1, "responsibility-extra": 1, "responsibility-crisis": 0.5,
						"responsibility-report": 0.5, "responsibility-followup": 1,
						"teamwork-respect": 1, "teamwork-training": 0.5, "teamwork-helping": 1,
						"teamwork-participation": 0.5, "teamwork-conflict": 0.5,
						"profitability-station": 0.5, "learning-progress": 0.5,
					},
				},
				{
					"employeeId": "emp-hossein",
					"period":     prevPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 1, "attendance-absence": 1, "attendance-leave": 1,
						"attendance-early": 1, "attendance-handover": 1, "attendance-breaks": 1,
						"quality-preparation": 1, "quality-initiative": 0.5, "quality-product": 1,
						"quality-recipe": 1, "quality-customer": 0.5, "quality-speed": 1,
						"quality-cleanliness": 1, "quality-detail": 0.5,
						"responsibility-ownership": 1, "responsibility-extra": 0.5, "responsibility-crisis": 1,
						"responsibility-report": 1, "responsibility-followup": 1,
						"teamwork-respect": 1, "teamwork-training": 1, "teamwork-helping": 1,
						"teamwork-participation": 0.5, "teamwork-conflict": 1,
						"profitability-station": 0.5, "learning-progress": 1,
					},
				},
				{
					"employeeId": "emp-mehdi",
					"period":     curPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 1, "attendance-absence": 1, "attendance-leave": 1,
						"attendance-early": 1, "attendance-handover": 1, "attendance-breaks": 1,
						"quality-preparation": 1, "quality-initiative": 1, "quality-product": 1,
						"quality-recipe": 1, "quality-customer": 1, "quality-speed": 1,
						"quality-cleanliness": 1, "quality-detail": 0.5,
						"responsibility-ownership": 1, "responsibility-extra": 1, "responsibility-crisis": 1,
						"responsibility-report": 1, "responsibility-followup": 0.5,
						"teamwork-respect": 1, "teamwork-training": 1, "teamwork-helping": 1,
						"teamwork-participation": 1, "teamwork-conflict": 1,
						"profitability-station": 1, "learning-progress": 1,
					},
				},
				{
					"employeeId": "emp-reza",
					"period":     curPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 1, "attendance-absence": 0.5, "attendance-leave": 1,
						"attendance-early": 1, "attendance-handover": 0.5, "attendance-breaks": 1,
						"quality-preparation": 1, "quality-initiative": 1, "quality-product": 1,
						"quality-recipe": 1, "quality-customer": 1, "quality-speed": 1,
						"quality-cleanliness": 1, "quality-detail": 1,
						"responsibility-ownership": 1, "responsibility-extra": 1, "responsibility-crisis": 1,
						"responsibility-report": 1, "responsibility-followup": 1,
						"teamwork-respect": 1, "teamwork-training": 0.5, "teamwork-helping": 1,
						"teamwork-participation": 1, "teamwork-conflict": 1,
						"profitability-station": 1, "learning-progress": 1,
					},
				},
				{
					"employeeId": "emp-hossein",
					"period":     curPeriod,
					"scores": map[string]float64{
						"attendance-punctuality": 1, "attendance-absence": 1, "attendance-leave": 1,
						"attendance-early": 1, "attendance-handover": 1, "attendance-breaks": 0.5,
						"quality-preparation": 1, "quality-initiative": 1, "quality-product": 1,
						"quality-recipe": 1, "quality-customer": 1, "quality-speed": 0.5,
						"quality-cleanliness": 1, "quality-detail": 1,
						"responsibility-ownership": 1, "responsibility-extra": 1, "responsibility-crisis": 1,
						"responsibility-report": 1, "responsibility-followup": 1,
						"teamwork-respect": 1, "teamwork-training": 1, "teamwork-helping": 1,
						"teamwork-participation": 1, "teamwork-conflict": 0.5,
						"profitability-station": 1, "learning-progress": 0.5,
					},
				},
			},
		}
		raw, err := json.Marshal(doc)
		if err != nil {
			return err
		}
		state, err = peopleStore.Put(ctx, 0, raw, "seed-finance")
		if err != nil {
			return fmt.Errorf("put people state: %w", err)
		}
	}

	// Seed hourly engagements, rates, and work logs for Reza and Hossein if none exist for current period.
	existingLogs, err := peopleStore.ListWorkLogs(ctx, curPeriod, people.WorkLogSites{All: true})
	if err != nil {
		return fmt.Errorf("list work logs: %w", err)
	}
	if len(existingLogs) == 0 {
		addHourlyEngagement := func(partyID, siteID uuid.UUID, rateMinor int64) (uuid.UUID, error) {
			eg, err := partyStore.AddEngagement(ctx, partyID, parties.EngagementInput{
				SiteID:       &siteID,
				Type:         parties.EngagementHourly,
				ActorSubject: "seed-finance",
			})
			if err != nil {
				return uuid.Nil, fmt.Errorf("add hourly engagement: %w", err)
			}
			if err := peopleStore.RecordEngagementRate(ctx, people.NewEngagementRate{
				EngagementID:  eg.ID,
				EffectiveFrom: ref.AddDate(0, -1, 0),
				RateMinor:     rateMinor,
			}, "seed-finance"); err != nil {
				return uuid.Nil, fmt.Errorf("record engagement rate: %w", err)
			}
			return eg.ID, nil
		}

		if link, ok := state.Links["emp-reza"]; ok {
			engID, err := addHourlyEngagement(link.PartyID, sites.QarenID, 1_200_000) // 120,000 Toman/hour
			if err != nil {
				return err
			}
			logSpecs := []struct {
				daysAgo int
				mins    int64
				note    string
				void    bool
				reason  string
			}{
				{-1, 480, "شیفت روز پیک شعبه قارن", false, ""},
				{-3, 540, "شیفت عصر و تحویل سفارش‌های اسنپ‌فود", false, ""},
				{-4, 420, "شیفت کوتاه ظهر پیک قارن", false, ""},
				{-5, 480, "ثبت اشتباه تاریخ شیفت", true, "ثبت اشتباه تاریخ"},
				{-6, 600, "شیفت روز جمعه و پیک تقاضای بالا", false, ""},
			}
			for _, ls := range logSpecs {
				mins := ls.mins
				wl, err := peopleStore.RecordWorkLog(ctx, people.NewWorkLog{
					EngagementID: engID,
					PartyID:      link.PartyID,
					SiteID:       sites.QarenID,
					LogDate:      ref.AddDate(0, 0, ls.daysAgo),
					Minutes:      &mins,
					Note:         strPtr(ls.note),
				}, "seed-demo")
				if err != nil {
					return fmt.Errorf("record work log: %w", err)
				}
				if ls.void {
					if _, err := peopleStore.VoidWorkLog(ctx, wl.ID, ls.reason, "seed-finance", func(people.WorkLog) bool { return true }); err != nil {
						return fmt.Errorf("void sample work log: %w", err)
					}
				}
			}
		}
		if link, ok := state.Links["emp-hossein"]; ok {
			engID, err := addHourlyEngagement(link.PartyID, sites.SalmanID, 1_000_000) // 100,000 Toman/hour
			if err != nil {
				return err
			}
			for _, ls := range []struct {
				daysAgo int
				mins    int64
				note    string
			}{
				{-1, 480, "شیفت خط سرخ‌کن سلمان"},
				{-2, 450, "شیفت روز سرخ‌کن سلمان"},
				{-5, 510, "شیفت شب و آماده‌سازی فردا"},
			} {
				mins := ls.mins
				if _, err := peopleStore.RecordWorkLog(ctx, people.NewWorkLog{
					EngagementID: engID,
					PartyID:      link.PartyID,
					SiteID:       sites.SalmanID,
					LogDate:      ref.AddDate(0, 0, ls.daysAgo),
					Minutes:      &mins,
					Note:         strPtr(ls.note),
				}, "seed-demo"); err != nil {
					return fmt.Errorf("record hossein work log: %w", err)
				}
			}
		}
	}

	// Generate payslips for previous period (paid, approved and voided) & current period (draft).
	prevSlips, err := peopleStore.ListPayslips(ctx, prevPeriod)
	if err != nil {
		return fmt.Errorf("list prev payslips: %w", err)
	}
	if len(prevSlips) == 0 {
		if _, err := peopleStore.GeneratePayslips(ctx, prevPeriod, "seed-finance"); err != nil {
			return fmt.Errorf("generate prev payslips: %w", err)
		}
		prevSlips, err = peopleStore.ListPayslips(ctx, prevPeriod)
		if err != nil {
			return err
		}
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
		if samanID != uuid.Nil && len(prevSlips) > 0 {
			var approved []people.Payslip
			for i := 0; i < len(prevSlips) && i < 2; i++ {
				slip := prevSlips[i]
				ap, err := peopleStore.ApprovePayslip(ctx, slip.ID, slip.Version, "seed-finance")
				if err != nil {
					return fmt.Errorf("approve payslip %s: %w", slip.ID, err)
				}
				approved = append(approved, ap)
			}
			if len(approved) > 0 {
				if _, err := peopleStore.PayPayslip(ctx, approved[0].ID, approved[0].Version, samanID, "bank_transfer", "seed-finance"); err != nil {
					return fmt.Errorf("pay payslip %s: %w", approved[0].ID, err)
				}
			}
			if len(prevSlips) > 2 {
				slip := prevSlips[2]
				if _, err := peopleStore.VoidPayslip(ctx, slip.ID, slip.Version, "محاسبه مجدد دستمزد دوره", "seed-finance"); err != nil {
					return fmt.Errorf("void payslip %s: %w", slip.ID, err)
				}
			}
		}
	}

	curSlips, err := peopleStore.ListPayslips(ctx, curPeriod)
	if err != nil {
		return fmt.Errorf("list current payslips: %w", err)
	}
	if len(curSlips) == 0 {
		if _, err := peopleStore.GeneratePayslips(ctx, curPeriod, "seed-finance"); err != nil {
			return fmt.Errorf("generate current payslips: %w", err)
		}
		curSlips, err = peopleStore.ListPayslips(ctx, curPeriod)
		if err != nil {
			return err
		}
	}

	// Seed a staff advance for Neda and an advance settlement on her current draft.
	if link, ok := state.Links["emp-neda"]; ok {
		org := tenancy.MustOrg(ctx)
		var hasAdvance bool
		if err := db.QueryRowContext(ctx, `SELECT EXISTS (
			SELECT 1 FROM expenses.expenses
			WHERE org_id = $1 AND person_party_id = $2 AND type = 'out' AND title = 'مساعده پرسنل'
		)`, org, link.PartyID).Scan(&hasAdvance); err != nil {
			return fmt.Errorf("check existing staff advance: %w", err)
		}
		if !hasAdvance {
			accounts, err := expStore.MoneyAccounts(ctx, expenses.MoneyAccountListFilter{IncludeInactive: true})
			if err != nil {
				return err
			}
			var cashID uuid.UUID
			for _, a := range accounts {
				if a.Label == "صندوق نقدی سلمان" {
					cashID = uuid.MustParse(a.ID)
					break
				}
			}
			if cashID == uuid.Nil {
				return fmt.Errorf("staff advance: salman cash account not found")
			}
			if _, err := peopleStore.RecordAdvance(ctx, people.NewAdvance{
				PartyID:        link.PartyID,
				AmountMinor:    20_000_000,
				MoneyAccountID: cashID,
				Method:         "cash",
				PaidAt:         ref.AddDate(0, 0, -3),
				Note:           strPtr("مساعده پیش از تعطیلات پرسنل"),
			}, "seed-finance"); err != nil {
				return fmt.Errorf("record staff advance: %w", err)
			}
		}
		for _, slip := range curSlips {
			if slip.EmployeeID != "emp-neda" {
				continue
			}
			settled, err := peopleStore.AdvanceSettlementMinor(ctx, slip.ID)
			if err != nil {
				return fmt.Errorf("read advance settlement: %w", err)
			}
			if settled == 0 && slip.Status == people.PayslipDraft && slip.NetMinor > 15_000_000 {
				if _, err := peopleStore.SetAdvanceSettlement(ctx, slip.ID, slip.Version, 15_000_000, "seed-finance"); err != nil {
					return fmt.Errorf("set advance settlement: %w", err)
				}
			}
			break
		}
	}

	return nil
}
