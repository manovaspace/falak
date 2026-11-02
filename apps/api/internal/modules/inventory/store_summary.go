package inventory

import (
	"context"
	"time"

	"github.com/manovaspace/fryto-ops/apps/api/internal/platform/pagination"
	"github.com/manovaspace/fryto-ops/apps/api/internal/sqlcgen"
)

// MovementSummaryBucket counts the operations that started in one time bucket.
// An operation is a whole workflow (a batch), so a receipt of five items counts
// once. Adjustments are included; callers decide whether to chart them.
type MovementSummaryBucket struct {
	Start    time.Time `json:"start"`
	Intake   int       `json:"intake"`
	Transfer int       `json:"transfer"`
	Usage    int       `json:"usage"`
	Waste    int       `json:"waste"`
	Adjust   int       `json:"adjust"`
}

type MovementSummary struct {
	Interval string                  `json:"interval"`
	Timezone string                  `json:"timezone"`
	Buckets  []MovementSummaryBucket `json:"buckets"`
}

type MovementSummaryFilters struct {
	From       time.Time
	To         time.Time
	Interval   string
	Timezone   string
	OperatorID string
}

const (
	summaryIntervalDay   = "day"
	summaryIntervalHours = "3h"
)

// GetMovementSummary counts operations per kind and bucket entirely in the
// database, so reports stay correct however long the ledger grows. Buckets are
// cut on the wall clock of the requested timezone; empty buckets are omitted.
// MovementOperator is a person who has recorded ledger rows, with the name the
// ledger shows for them.
type MovementOperator struct {
	OperatorID   string `json:"operator_id"`
	OperatorName string `json:"operator_name"`
}

// GetMovementOperators lists distinct operators from the ledger. A non-empty
// operatorID narrows the list to that operator and is how staff see only
// themselves.
func (s *PostgresStore) GetMovementOperators(ctx context.Context, page pagination.Params, operatorID string) (pagination.Result[MovementOperator], error) {
	const source = ` FROM (
		SELECT DISTINCT ON (sm.operator_id) sm.operator_id,
		       COALESCE(fas.display_name, CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END, '') AS operator_name
		FROM stock_movements sm LEFT JOIN fryto_access_subjects fas ON fas.subject_id=sm.operator_id
		WHERE sm.movement_type <> 'TRANSFER_IN' AND ($1::text = '' OR sm.operator_id=$1)
		ORDER BY sm.operator_id, sm.created_at DESC, sm.id DESC
	) operators`
	rows, total, err := s.pageRows(ctx, page, `SELECT operator_id, operator_name`, source, ` ORDER BY operator_name, operator_id`, operatorID)
	if err != nil {
		return pagination.Result[MovementOperator]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]MovementOperator, 0)
	for rows.Next() {
		var item MovementOperator
		if err := rows.Scan(&item.OperatorID, &item.OperatorName); err != nil {
			return pagination.Result[MovementOperator]{}, err
		}
		list = append(list, item)
	}
	return pagination.Result[MovementOperator]{Items: list, Page: page.Page, PageSize: page.PageSize, Total: total}, rows.Err()
}

func (s *PostgresStore) GetMovementSummary(ctx context.Context, filter MovementSummaryFilters) (MovementSummary, error) {
	rows, err := s.queries.GetMovementSummary(ctx, sqlcgen.GetMovementSummaryParams{
		CreatedAt: filter.From, CreatedAt_2: filter.To, Column3: filter.Timezone,
		Column4: filter.OperatorID, Column5: filter.Interval,
	})
	if err != nil {
		return MovementSummary{}, err
	}
	summary := MovementSummary{Interval: filter.Interval, Timezone: filter.Timezone, Buckets: []MovementSummaryBucket{}}
	for _, row := range rows {
		start := row.BucketStart
		last := len(summary.Buckets) - 1
		if last < 0 || !summary.Buckets[last].Start.Equal(start) {
			summary.Buckets = append(summary.Buckets, MovementSummaryBucket{Start: start})
			last++
		}
		bucket := &summary.Buckets[last]
		switch row.Kind {
		case "intake":
			bucket.Intake = int(row.Count)
		case "transfer":
			bucket.Transfer = int(row.Count)
		case "usage":
			bucket.Usage = int(row.Count)
		case "waste":
			bucket.Waste = int(row.Count)
		case "adjust":
			bucket.Adjust = int(row.Count)
		}
	}
	return summary, nil
}
