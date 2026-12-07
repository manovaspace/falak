package inventory

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
)

// MovementSummaryBucket counts the operations that started in one time bucket.
// An operation is a whole workflow (a batch), so an expense of five items counts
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
	Visibility MovementVisibility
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
// themselves. Names come from the identity port; ordering and paging happen
// after the names are resolved because the name is part of the sort key. A
// non-empty q keeps the operators whose resolved name contains it, case
// insensitively, before paging, so the total counts the matches only.
func uuidCSV(ids []uuid.UUID) string {
	if len(ids) == 0 {
		return ""
	}
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = id.String()
	}
	return strings.Join(parts, ",")
}

func uuidSliceOrNil(ids []uuid.UUID) []uuid.UUID {
	if len(ids) == 0 {
		return nil
	}
	return ids
}

func (s *PostgresStore) GetMovementOperators(ctx context.Context, page pagination.Params, operatorID, q string, visibility MovementVisibility) (pagination.Result[MovementOperator], error) {
	const source = `SELECT DISTINCT ON (sm.operator_id) sm.operator_id,
		       COALESCE(CASE WHEN sm.operator_name <> sm.operator_id THEN sm.operator_name END, '')
		FROM inventory.stock_movements sm
		WHERE sm.org_id=$1 AND sm.movement_type <> 'TRANSFER_IN' AND ($2::text = '' OR sm.operator_id=$2)
		  AND (NOT $3::boolean OR (
		    ($4::uuid[] IS NOT NULL AND (
		      sm.location_id = ANY($4::uuid[]) OR (sm.movement_type = 'TRANSFER_OUT' AND EXISTS (
		        SELECT 1 FROM inventory.stock_movements incoming
		        WHERE incoming.org_id=$1 AND incoming.movement_type='TRANSFER_IN'
		          AND incoming.location_id = ANY($4::uuid[]) AND incoming.item_id=sm.item_id
		          AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		            OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))
		      ))
		    ))
		    OR
		    (sm.operator_id = $5::text AND (
		      $6::boolean OR ($7::uuid[] IS NOT NULL AND (
		        sm.location_id = ANY($7::uuid[]) OR (sm.movement_type = 'TRANSFER_OUT' AND EXISTS (
		          SELECT 1 FROM inventory.stock_movements incoming
		          WHERE incoming.org_id=$1 AND incoming.movement_type='TRANSFER_IN'
		            AND incoming.location_id = ANY($7::uuid[]) AND incoming.item_id=sm.item_id
		            AND ((sm.batch_id IS NOT NULL AND incoming.batch_id=sm.batch_id)
		              OR (sm.batch_id IS NULL AND sm.reference_id IS NOT NULL AND incoming.reference_id=sm.reference_id))
		        ))
		      ))
		    ))
		  ))
		ORDER BY sm.operator_id, sm.created_at DESC, sm.id DESC`
	restrict := visibility.Restrict && !visibility.AllLocationsAll
	rows, err := s.db.QueryContext(ctx, source, orgID(ctx), operatorID,
		restrict,
		uuidSliceOrNil(visibility.ReadAllLocs),
		visibility.CallerSubject,
		visibility.AllLocationsOwn,
		uuidSliceOrNil(visibility.ReadOwnLocs),
	)
	if err != nil {
		return pagination.Result[MovementOperator]{}, err
	}
	defer func() { _ = rows.Close() }()
	list := make([]MovementOperator, 0)
	subjects := make([]string, 0)
	for rows.Next() {
		var item MovementOperator
		if err := rows.Scan(&item.OperatorID, &item.OperatorName); err != nil {
			return pagination.Result[MovementOperator]{}, err
		}
		list = append(list, item)
		subjects = append(subjects, item.OperatorID)
	}
	if err := rows.Err(); err != nil {
		return pagination.Result[MovementOperator]{}, err
	}
	if err := rows.Close(); err != nil {
		return pagination.Result[MovementOperator]{}, err
	}
	if s.identity != nil && len(subjects) > 0 {
		names, err := s.identity.DisplayNames(ctx, subjects)
		if err != nil {
			return pagination.Result[MovementOperator]{}, err
		}
		for i := range list {
			if name := names[list[i].OperatorID]; name != "" {
				list[i].OperatorName = name
			}
		}
	}
	if needle := strings.ToLower(strings.TrimSpace(q)); needle != "" {
		matched := list[:0]
		for _, item := range list {
			if strings.Contains(strings.ToLower(item.OperatorName), needle) {
				matched = append(matched, item)
			}
		}
		list = matched
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].OperatorName != list[j].OperatorName {
			return list[i].OperatorName < list[j].OperatorName
		}
		return list[i].OperatorID < list[j].OperatorID
	})
	total := len(list)
	start := page.Offset()
	if start > total {
		start = total
	}
	end := start + page.PageSize
	if end > total {
		end = total
	}
	return pagination.Result[MovementOperator]{Items: list[start:end], Page: page.Page, PageSize: page.PageSize, Total: total}, nil
}

func (s *PostgresStore) GetMovementSummary(ctx context.Context, filter MovementSummaryFilters) (MovementSummary, error) {
	restrict := filter.Visibility.Restrict && !filter.Visibility.AllLocationsAll
	rows, err := s.queries.GetMovementSummary(ctx, sqlcgen.GetMovementSummaryParams{
		CreatedAt:          filter.From,
		CreatedAt_2:        filter.To,
		Column3:            filter.Timezone,
		Column4:            filter.OperatorID,
		Column5:            filter.Interval,
		OrgID:              orgArg(ctx),
		RestrictVisibility: restrict,
		ReadAllLocsCsv:     uuidCSV(filter.Visibility.ReadAllLocs),
		CallerSubject:      filter.Visibility.CallerSubject,
		AllOwn:             filter.Visibility.AllLocationsOwn,
		ReadOwnLocsCsv:     uuidCSV(filter.Visibility.ReadOwnLocs),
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
