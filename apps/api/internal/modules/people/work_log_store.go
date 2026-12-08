package people

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

var (
	// ErrWorkLogRefused means the database refused a log or rate because it does not fit
	// its engagement (type, dates, rate in effect, or party and site). The error text
	// after the prefix is the database's reason.
	ErrWorkLogRefused = errors.New("work log refused")
	// ErrWorkLogNoRate means no engagement rate is in effect on the work log date.
	ErrWorkLogNoRate = errors.New("work log has no rate in effect")
	// ErrWorkLogWrongEngagementType means the engagement is neither hourly nor daily.
	ErrWorkLogWrongEngagementType = errors.New("engagement is not hourly or daily")
	// ErrWorkLogDayTaken means the engagement already has a log on that day.
	ErrWorkLogDayTaken = errors.New("engagement already has a work log on that day")
	// ErrEngagementRateDateTaken means the engagement already has a rate from that date.
	ErrEngagementRateDateTaken = errors.New("engagement already has a rate from that date")
	// ErrWorkLogNotFound means no log of the caller's organization has that id.
	ErrWorkLogNotFound = errors.New("work log not found")
	// ErrWorkLogAlreadyVoid means the log was voided before.
	ErrWorkLogAlreadyVoid = errors.New("work log is already void")
	// ErrWorkLogForbidden means the caller may not void this log (the permit check refused it).
	ErrWorkLogForbidden = errors.New("work log void not permitted")
)

// WorkLog is one recorded day of work under an engagement. Exactly one of Minutes
// (hourly) and Shifts (daily) is set. Logs carry hours and shifts only, never money.
// A voided log keeps its row: VoidedAt, VoidedBy and VoidReason are set together, and
// a voided log counts for no pay.
type WorkLog struct {
	ID           uuid.UUID
	EngagementID uuid.UUID
	PartyID      uuid.UUID
	SiteID       uuid.UUID
	LogDate      time.Time
	Minutes      *int64
	Shifts       *int64
	Note         *string
	RecordedBy   string
	CreatedAt    time.Time
	VoidedAt     *time.Time
	VoidedBy     *string
	VoidReason   *string
}

// EngagementRateHistory is the rate history of one engagement. History is in date order,
// empty for an engagement with no rate or of another organization. InEffect is the rate in
// effect on the day asked for, nil when none is.
type EngagementRateHistory struct {
	InEffect *WorkRate
	History  []WorkRate
}

// NewWorkLog is what a caller records.
type NewWorkLog struct {
	EngagementID uuid.UUID
	PartyID      uuid.UUID
	SiteID       uuid.UUID
	LogDate      time.Time
	Minutes      *int64
	Shifts       *int64
	Note         *string
}

// WorkLogSites is the site filter of a list: All for organization-wide access,
// otherwise only SiteIDs.
type WorkLogSites struct {
	All     bool
	SiteIDs []uuid.UUID
}

// NewEngagementRate sets the rate of an hourly or daily engagement from a date:
// Rial minor units per hour for hourly, per shift for daily.
type NewEngagementRate struct {
	EngagementID  uuid.UUID
	EffectiveFrom time.Time
	RateMinor     int64
}

// WorkLogPersister is the storage the work-log routes need. *Store implements it; a nil
// persister answers 503 so the route table stays complete without a database.
type WorkLogPersister interface {
	RecordWorkLog(ctx context.Context, in NewWorkLog, actor string) (WorkLog, error)
	ListWorkLogs(ctx context.Context, period string, sites WorkLogSites) ([]WorkLog, error)
	RecordEngagementRate(ctx context.Context, in NewEngagementRate, actor string) error
	// VoidWorkLog voids one live log with a reason. permit is asked with the locked log
	// before the void; a false answer returns ErrWorkLogForbidden and writes nothing.
	VoidWorkLog(ctx context.Context, id uuid.UUID, reason, actor string, permit func(WorkLog) bool) (WorkLog, error)
	// EngagementRates returns the rate history of an engagement and the rate in effect on
	// the civil day of on.
	EngagementRates(ctx context.Context, engagement uuid.UUID, on time.Time) (EngagementRateHistory, error)
}

var _ WorkLogPersister = (*Store)(nil)

// RecordWorkLog stores one log. The database checks it against its engagement.
func (s *Store) RecordWorkLog(ctx context.Context, in NewWorkLog, actor string) (WorkLog, error) {
	org := tenancy.MustOrg(ctx)
	id := uuid.New()
	var createdAt time.Time
	err := s.withOrgTx(ctx, false, func(queries *sqlcgen.Queries) error {
		var insertErr error
		createdAt, insertErr = queries.InsertWorkLog(ctx, sqlcgen.InsertWorkLogParams{
			ID:                id,
			OrgID:             org,
			EngagementID:      in.EngagementID,
			PartyID:           in.PartyID,
			SiteID:            in.SiteID,
			LogDate:           in.LogDate,
			Minutes:           nullInt32(in.Minutes),
			Shifts:            nullInt32(in.Shifts),
			Note:              nullString(in.Note),
			RecordedBySubject: actor,
		})
		return workLogWriteError(insertErr, ErrWorkLogDayTaken)
	})
	if err != nil {
		return WorkLog{}, err
	}
	return WorkLog{
		ID:           id,
		EngagementID: in.EngagementID,
		PartyID:      in.PartyID,
		SiteID:       in.SiteID,
		LogDate:      in.LogDate,
		Minutes:      in.Minutes,
		Shifts:       in.Shifts,
		Note:         in.Note,
		RecordedBy:   actor,
		CreatedAt:    createdAt,
	}, nil
}

// ListWorkLogs returns the logs of one YYYY-MM period that the site filter allows.
func (s *Store) ListWorkLogs(ctx context.Context, period string, sites WorkLogSites) ([]WorkLog, error) {
	org := tenancy.MustOrg(ctx)
	month, ok := jalali.ParseKey(period)
	if !ok {
		return nil, ErrPayslipPeriod
	}
	ids := make([]string, 0, len(sites.SiteIDs))
	for _, id := range sites.SiteIDs {
		ids = append(ids, id.String())
	}
	var out []WorkLog
	err := s.withOrgTx(ctx, true, func(queries *sqlcgen.Queries) error {
		rows, listErr := queries.ListWorkLogsForPeriod(ctx, sqlcgen.ListWorkLogsForPeriodParams{
			OrgID:      org,
			FromDate:   month.Start(),
			ToDate:     month.EndExclusive(),
			AllSites:   sites.All,
			SiteIdsCsv: strings.Join(ids, ","),
		})
		if listErr != nil {
			return listErr
		}
		out = make([]WorkLog, 0, len(rows))
		for _, row := range rows {
			out = append(out, WorkLog{
				ID:           row.ID,
				EngagementID: row.EngagementID,
				PartyID:      row.PartyID,
				SiteID:       row.SiteID,
				LogDate:      row.LogDate,
				Minutes:      int64Ptr(row.Minutes),
				Shifts:       int64Ptr(row.Shifts),
				Note:         stringPtr(row.Note),
				RecordedBy:   row.RecordedBySubject,
				CreatedAt:    row.CreatedAt,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RecordEngagementRate stores one rate row. The database checks the engagement is
// hourly or daily.
func (s *Store) RecordEngagementRate(ctx context.Context, in NewEngagementRate, actor string) error {
	org := tenancy.MustOrg(ctx)
	return s.withOrgTx(ctx, false, func(queries *sqlcgen.Queries) error {
		err := queries.InsertEngagementRate(ctx, sqlcgen.InsertEngagementRateParams{
			ID:               uuid.New(),
			OrgID:            org,
			EngagementID:     in.EngagementID,
			EffectiveFrom:    in.EffectiveFrom,
			RateMinorUnits:   strconv.FormatInt(in.RateMinor, 10),
			CreatedBySubject: actor,
		})
		return workLogWriteError(err, ErrEngagementRateDateTaken)
	})
}

// VoidWorkLog voids one live log. The row is locked first, so the permit check and the
// void see the same log. The void sets three columns and nothing else changes.
func (s *Store) VoidWorkLog(ctx context.Context, id uuid.UUID, reason, actor string, permit func(WorkLog) bool) (WorkLog, error) {
	org := tenancy.MustOrg(ctx)
	var out WorkLog
	err := s.withOrgTx(ctx, false, func(queries *sqlcgen.Queries) error {
		row, err := queries.GetWorkLogForVoid(ctx, sqlcgen.GetWorkLogForVoidParams{OrgID: org, ID: id})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkLogNotFound
		}
		if err != nil {
			return err
		}
		current := workLogFromVoidRow(row)
		if !permit(current) {
			return ErrWorkLogForbidden
		}
		if current.VoidedAt != nil {
			return ErrWorkLogAlreadyVoid
		}
		voidedAt, err := queries.VoidWorkLog(ctx, sqlcgen.VoidWorkLogParams{
			OrgID:           org,
			ID:              id,
			VoidedBySubject: sql.NullString{String: actor, Valid: true},
			VoidReason:      sql.NullString{String: reason, Valid: true},
		})
		if errors.Is(err, sql.ErrNoRows) {
			return ErrWorkLogAlreadyVoid
		}
		if err != nil {
			return err
		}
		at := voidedAt.Time
		current.VoidedAt = &at
		current.VoidedBy = &actor
		current.VoidReason = &reason
		out = current
		return nil
	})
	if err != nil {
		return WorkLog{}, err
	}
	return out, nil
}

// EngagementRates reads the rate rows of one engagement and the rate in effect on the
// civil day of on (Tehran).
func (s *Store) EngagementRates(ctx context.Context, engagement uuid.UUID, on time.Time) (EngagementRateHistory, error) {
	org := tenancy.MustOrg(ctx)
	var out EngagementRateHistory
	err := s.withOrgTx(ctx, true, func(queries *sqlcgen.Queries) error {
		rows, err := queries.ListRatesOfEngagement(ctx, sqlcgen.ListRatesOfEngagementParams{OrgID: org, EngagementID: engagement})
		if err != nil {
			return err
		}
		out.History = make([]WorkRate, 0, len(rows))
		for _, row := range rows {
			rate, parseErr := strconv.ParseInt(row.RateMinorUnits, 10, 64)
			if parseErr != nil {
				return fmt.Errorf("stored rate of engagement %s is not a number: %w", engagement, parseErr)
			}
			out.History = append(out.History, WorkRate{EffectiveFrom: row.EffectiveFrom, RateMinor: rate})
		}
		if rate, ok := rateEntryOn(out.History, civilDay(on)); ok {
			out.InEffect = &rate
		}
		return nil
	})
	if err != nil {
		return EngagementRateHistory{}, err
	}
	return out, nil
}

func workLogFromVoidRow(row sqlcgen.GetWorkLogForVoidRow) WorkLog {
	log := WorkLog{
		ID:           row.ID,
		EngagementID: row.EngagementID,
		PartyID:      row.PartyID,
		SiteID:       row.SiteID,
		LogDate:      row.LogDate,
		Minutes:      int64Ptr(row.Minutes),
		Shifts:       int64Ptr(row.Shifts),
		Note:         stringPtr(row.Note),
		RecordedBy:   row.RecordedBySubject,
		CreatedAt:    row.CreatedAt,
	}
	if row.VoidedAt.Valid {
		at := row.VoidedAt.Time
		log.VoidedAt = &at
		log.VoidedBy = stringPtr(row.VoidedBySubject)
		log.VoidReason = stringPtr(row.VoidReason)
	}
	return log
}

// withOrgTx runs fn in a transaction scoped to the caller's organization.
func (s *Store) withOrgTx(ctx context.Context, readOnly bool, fn func(*sqlcgen.Queries) error) error {
	opts := &sql.TxOptions{ReadOnly: readOnly}
	tx, err := database.BeginTx(ctx, s.db, opts)
	if err != nil {
		return err
	}
	if err := fn(sqlcgen.New(tx)); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// workLogWriteError maps a write refusal to the errors the handler answers. A unique
// violation means taken (the caller's sentinel); a trigger refusal means the row does not
// fit its engagement; a foreign-key refusal means no matching record exists.
func workLogWriteError(err error, taken error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case "23505":
		return taken
	case "P0001":
		// The trigger's message is this package's own text and names the rule refused.
		switch {
		case strings.Contains(pgErr.Message, "no rate is in effect"):
			return fmt.Errorf("%w: %s", ErrWorkLogNoRate, pgErr.Message)
		case strings.Contains(pgErr.Message, "is outside engagement"):
			return fmt.Errorf("%w: %s", ErrWorkLogOutsideEngagement, pgErr.Message)
		case strings.Contains(pgErr.Message, "is not hourly or daily"):
			return fmt.Errorf("%w: %s", ErrWorkLogWrongEngagementType, pgErr.Message)
		}
		return fmt.Errorf("%w: %s", ErrWorkLogRefused, pgErr.Message)
	case "23503":
		// The constraint and table names stay in the database; the client gets a fixed text.
		return fmt.Errorf("%w: engagement, party and site must match a record in this organization", ErrWorkLogRefused)
	}
	return err
}

func nullInt32(value *int64) sql.NullInt32 {
	if value == nil {
		return sql.NullInt32{}
	}
	return sql.NullInt32{Int32: int32(*value), Valid: true}
}

func nullString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func int64Ptr(value sql.NullInt32) *int64 {
	if !value.Valid {
		return nil
	}
	converted := int64(value.Int32)
	return &converted
}

func stringPtr(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	converted := value.String
	return &converted
}
