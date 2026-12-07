package people

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// WorkPayByParty is the work-log pay of one period, per party: one entry per hourly or
// daily engagement that has logs in the period. Empty for a period with no logs.
type WorkPayByParty map[uuid.UUID][]EngagementPay

// ErrWorkPayBlocked means the work logs of a period cannot be priced: a log has no rate in
// effect, falls outside its engagement dates, or breaks a quantity rule. Generation stops
// rather than pay the party short; the wrapped error names the rule.
var ErrWorkPayBlocked = errors.New("work logs of the period cannot be priced")

// loadWorkPay reads the period's work logs and the rate history of their engagements, and
// prices them with CalculateWorkPay. Logs are read for every site: pay is per party. A rate
// that is not a whole Toman is returned as an item and nothing is priced, so the caller can
// list it with the other fractions. Only the rates of engagements with logs in the period
// are checked.
func loadWorkPay(ctx context.Context, queries *sqlcgen.Queries, org uuid.UUID, period string) (WorkPayByParty, []FractionalItem, error) {
	month, ok := jalali.ParseKey(period)
	if !ok {
		return nil, nil, ErrPayslipPeriod
	}
	logRows, err := queries.ListWorkLogsForPeriod(ctx, sqlcgen.ListWorkLogsForPeriodParams{
		OrgID: org, FromDate: month.Start(), ToDate: month.EndExclusive(), AllSites: true, SiteIdsCsv: "",
	})
	if err != nil {
		return nil, nil, err
	}
	if len(logRows) == 0 {
		return WorkPayByParty{}, nil, nil
	}
	rateRows, err := queries.ListEngagementRates(ctx, org)
	if err != nil {
		return nil, nil, err
	}

	// One engagement per log group. Its type comes from the log's quantity; the database
	// checked the quantity against the engagement when the log was written.
	engagements := map[uuid.UUID]*WorkLogEngagement{}
	days := make([]WorkDay, 0, len(logRows))
	for _, row := range logRows {
		if _, ok := engagements[row.EngagementID]; !ok {
			engagement := &WorkLogEngagement{ID: row.EngagementID, PartyID: row.PartyID, SiteID: row.SiteID, Type: WorkEngagementDaily}
			if row.Minutes.Valid {
				engagement.Type = WorkEngagementHourly
			}
			engagements[row.EngagementID] = engagement
		}
		day := WorkDay{EngagementID: row.EngagementID, Date: row.LogDate}
		if row.Minutes.Valid {
			day.Minutes = int64(row.Minutes.Int32)
		}
		if row.Shifts.Valid {
			day.Shifts = int64(row.Shifts.Int32)
		}
		days = append(days, day)
	}
	for _, row := range rateRows {
		engagement, ok := engagements[row.EngagementID]
		if !ok {
			continue
		}
		rate, err := parseRateText(row.RateMinorUnits)
		if err != nil {
			return nil, nil, fmt.Errorf("%w: rate of engagement %s: %v", ErrWorkPayBlocked, row.EngagementID, err)
		}
		engagement.Rates = append(engagement.Rates, WorkRate{EffectiveFrom: row.EffectiveFrom, RateMinor: rate})
	}
	list := make([]WorkLogEngagement, 0, len(engagements))
	for _, engagement := range engagements {
		list = append(list, *engagement)
	}
	if items := fractionalRates(list); len(items) > 0 {
		return nil, items, nil
	}
	pays, err := CalculateWorkPay(period, list, days)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %w", ErrWorkPayBlocked, err)
	}
	out := WorkPayByParty{}
	for _, pay := range pays {
		out[pay.PartyID] = append(out[pay.PartyID], pay)
	}
	return out, nil, nil
}

// parseRateText reads a rate stored as text (Rial minor units, zero or more).
func parseRateText(text string) (int64, error) {
	rate, err := strconv.ParseInt(text, 10, 64)
	if err != nil || rate < 0 {
		return 0, fmt.Errorf("rate %q is not a whole number of Rial minor units", text)
	}
	return rate, nil
}
