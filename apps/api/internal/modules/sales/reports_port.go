package sales

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ReportDayCloseFilter narrows day-close summary queries for reports.
type ReportDayCloseFilter struct {
	From      *time.Time
	To        *time.Time
	SiteID    *uuid.UUID
	SiteScope SiteScopeFilter
}

// ReportChannelTotal holds closed day-close revenue per sales channel.
type ReportChannelTotal struct {
	ChannelID   *string
	ChannelName string
	ChannelKind string
	AmountMinor int64
	OrderCount  int64
}

// ReportDayCloseSummary holds closed channel totals and open day-close counts.
type ReportDayCloseSummary struct {
	ClosedCount    int
	OpenCount      int
	OpenTotalMinor int64
	ByChannel      []ReportChannelTotal
}

var salesTehranLoc = time.FixedZone("Asia/Tehran", 3*3600+30*60)

// SummarizeDayClosesForReports aggregates closed day-close revenue by channel
// and open day-close counts within the requested site/date/scope window.
func (s *PostgresStore) SummarizeDayClosesForReports(ctx context.Context, filter ReportDayCloseFilter) (*ReportDayCloseSummary, error) {
	if filter.SiteScope.Restrict && len(filter.SiteScope.SiteIDs) == 0 {
		return &ReportDayCloseSummary{ByChannel: []ReportChannelTotal{}}, nil
	}

	org := orgID(ctx)
	args := []any{org}
	conds := []string{"dc.org_id = $1"}
	if filter.SiteID != nil {
		args = append(args, *filter.SiteID)
		conds = append(conds, fmt.Sprintf("dc.site_id = $%d", len(args)))
	}
	if filter.SiteScope.Restrict {
		args = append(args, filter.SiteScope.SiteIDs)
		conds = append(conds, fmt.Sprintf("dc.site_id = ANY($%d::uuid[])", len(args)))
	}
	if filter.From != nil {
		fromDate := filter.From.In(salesTehranLoc).Format("2006-01-02")
		args = append(args, fromDate)
		conds = append(conds, fmt.Sprintf("dc.business_date >= $%d::date", len(args)))
	}
	if filter.To != nil {
		toDate := filter.To.Add(-time.Nanosecond).In(salesTehranLoc).Format("2006-01-02")
		args = append(args, toDate)
		conds = append(conds, fmt.Sprintf("dc.business_date <= $%d::date", len(args)))
	}

	where := strings.Join(conds, " AND ")
	var summary ReportDayCloseSummary

	countQuery := `
		SELECT
			COUNT(*) FILTER (WHERE dc.status = 'closed')::int,
			COUNT(*) FILTER (WHERE dc.status = 'open')::int
		FROM sales.day_closes dc
		WHERE ` + where
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&summary.ClosedCount, &summary.OpenCount); err != nil {
		return nil, err
	}

	if summary.OpenCount > 0 {
		openTotalQuery := `
			SELECT COALESCE(SUM(l.amount_minor), 0)::bigint
			FROM sales.day_close_lines l
			JOIN sales.day_closes dc ON dc.org_id = l.org_id AND dc.id = l.day_close_id
			WHERE ` + where + ` AND dc.status = 'open'`
		if err := s.db.QueryRowContext(ctx, openTotalQuery, args...).Scan(&summary.OpenTotalMinor); err != nil {
			return nil, err
		}
	}

	channelQuery := `
		SELECT
			l.channel_id::text,
			COALESCE(ch.name, 'Unassigned')::text AS channel_name,
			COALESCE(ch.kind, '')::text AS channel_kind,
			COALESCE(SUM(l.amount_minor), 0)::bigint AS amount_minor,
			COALESCE(SUM(COALESCE(l.order_count, 0)), 0)::bigint AS order_count
		FROM sales.day_close_lines l
		JOIN sales.day_closes dc ON dc.org_id = l.org_id AND dc.id = l.day_close_id
		LEFT JOIN sales.channels ch ON ch.org_id = dc.org_id AND ch.id = l.channel_id
		WHERE ` + where + ` AND dc.status = 'closed'
		GROUP BY l.channel_id, ch.name, ch.kind
		ORDER BY amount_minor DESC, channel_name ASC, l.channel_id ASC NULLS LAST`

	rows, err := s.db.QueryContext(ctx, channelQuery, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	summary.ByChannel = make([]ReportChannelTotal, 0)
	for rows.Next() {
		var (
			chID sql.NullString
			row  ReportChannelTotal
		)
		if err := rows.Scan(&chID, &row.ChannelName, &row.ChannelKind, &row.AmountMinor, &row.OrderCount); err != nil {
			return nil, err
		}
		if chID.Valid && strings.TrimSpace(chID.String) != "" {
			v := chID.String
			row.ChannelID = &v
		}
		summary.ByChannel = append(summary.ByChannel, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &summary, nil
}
