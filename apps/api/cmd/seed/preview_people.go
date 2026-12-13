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
		doc := map[string]any{
			"schemaVersion": 1,
			"employees": []map[string]any{
				{
					"id":            "emp-mehdi",
					"name":          "Mehdi Karimi",
					"nameFa":        "مهدی کریمی",
					"position":      "Head Chef",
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
					"name":          "Neda Hosseini",
					"nameFa":        "ندا حسینی",
					"position":      "Cashier",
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
					"name":          "Reza Moradi",
					"nameFa":        "رضا مرادی",
					"position":      "Delivery Courier",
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
					"name":          "Hossein Sadeghi",
					"nameFa":        "حسین صادقی",
					"position":      "Line Cook",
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
			},
			"categories": []map[string]any{
				{
					"id":            "cat-quality",
					"labelEn":       "Kitchen Quality & Hygiene",
					"labelFa":       "کیفیت و بهداشت آشپزخانه",
					"maxBonusToman": 2000000,
					"metrics": []map[string]any{
						{"id": "m-temp", "labelEn": "Cold-chain & fryer temperature logs", "labelFa": "ثبت دمای سردخانه و سرخ‌کن"},
						{"id": "m-waste", "labelEn": "Waste control under target", "labelFa": "کنترل ضایعات زیر سقف مجاز"},
					},
				},
				{
					"id":            "cat-discipline",
					"labelEn":       "Shift Discipline & Speed",
					"labelFa":       "انضباط شیفت و سرعت سرویس",
					"maxBonusToman": 1500000,
					"metrics": []map[string]any{
						{"id": "m-ontime", "labelEn": "On-time shift handover", "labelFa": "تحویل به‌موقع شیفت"},
						{"id": "m-ticket", "labelEn": "Order prep time under 12 min", "labelFa": "زمان آماده‌سازی زیر ۱۲ دقیقه"},
					},
				},
			},
			"evaluations": []map[string]any{
				{
					"employeeId": "emp-mehdi",
					"period":     prevPeriod,
					"scores":     map[string]float64{"m-temp": 1, "m-waste": 1, "m-ontime": 1, "m-ticket": 0.5},
				},
				{
					"employeeId": "emp-neda",
					"period":     prevPeriod,
					"scores":     map[string]float64{"m-temp": 1, "m-waste": 0.5, "m-ontime": 1, "m-ticket": 1},
				},
				{
					"employeeId": "emp-mehdi",
					"period":     curPeriod,
					"scores":     map[string]float64{"m-temp": 1, "m-waste": 0.5, "m-ontime": 1, "m-ticket": 1},
				},
				{
					"employeeId": "emp-reza",
					"period":     curPeriod,
					"scores":     map[string]float64{"m-temp": 0.5, "m-waste": 1, "m-ontime": 0.5, "m-ticket": 1},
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
			for _, dOff := range []int{-5, -3, -1} {
				mins := int64(480)
				if dOff == -3 {
					mins = 540
				}
				wl, err := peopleStore.RecordWorkLog(ctx, people.NewWorkLog{
					EngagementID: engID,
					PartyID:      link.PartyID,
					SiteID:       sites.QarenID,
					LogDate:      ref.AddDate(0, 0, dOff),
					Minutes:      &mins,
					Note:         strPtr("شیفت پیک شعبه قارن"),
				}, "seed-demo")
				if err != nil {
					return fmt.Errorf("record work log: %w", err)
				}
				if dOff == -5 {
					if _, err := peopleStore.VoidWorkLog(ctx, wl.ID, "ثبت اشتباه تاریخ", "seed-finance", func(people.WorkLog) bool { return true }); err != nil {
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
			mins := int64(480)
			if _, err := peopleStore.RecordWorkLog(ctx, people.NewWorkLog{
				EngagementID: engID,
				PartyID:      link.PartyID,
				SiteID:       sites.SalmanID,
				LogDate:      ref.AddDate(0, 0, -2),
				Minutes:      &mins,
				Note:         strPtr("شیفت خط سرخ‌کن سلمان"),
			}, "seed-demo"); err != nil {
				return fmt.Errorf("record hossein work log: %w", err)
			}
		}
	}

	// Generate payslips for previous period (approve + pay 1st one) & current period (keep as draft).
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
			for i := 0; i < len(prevSlips) && i < 2; i++ {
				slip := prevSlips[i]
				approved, err := peopleStore.ApprovePayslip(ctx, slip.ID, slip.Version, "seed-finance")
				if err != nil {
					return fmt.Errorf("approve payslip %s: %w", slip.ID, err)
				}
				if i == 0 {
					if _, err := peopleStore.PayPayslip(ctx, approved.ID, approved.Version, samanID, "bank_transfer", "seed-finance"); err != nil {
						return fmt.Errorf("pay payslip %s: %w", approved.ID, err)
					}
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
	}

	return nil
}
