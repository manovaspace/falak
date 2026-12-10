package store

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/reports"
	"github.com/manovaspace/falak/apps/api/internal/platform/database"
	"github.com/manovaspace/falak/apps/api/internal/sqlcgen"
	"github.com/manovaspace/orbit-auth/tenancy"
)

// ErrInvalidReportSource is returned when report_source is not "entries" or "ledger".
var ErrInvalidReportSource = errors.New("ledger store: report_source must be entries or ledger")

// ValidateReportSource trims whitespace and verifies that source is either
// "entries" or "ledger".
func ValidateReportSource(source string) (string, error) {
	trimmed := strings.TrimSpace(source)
	switch trimmed {
	case reports.ReportSourceEntries, reports.ReportSourceLedger:
		return trimmed, nil
	default:
		return "", ErrInvalidReportSource
	}
}

// SetReportSource updates ledger.report_settings.report_source for orgID.
// Valid values are "entries" and "ledger".
func (r *ReportReader) SetReportSource(ctx context.Context, orgID uuid.UUID, source string) (string, error) {
	if orgID == uuid.Nil {
		return "", ErrNoOrganization
	}
	validSource, err := ValidateReportSource(source)
	if err != nil {
		return "", err
	}
	orgCtx := tenancy.WithOrg(ctx, orgID)
	tx, err := database.BeginTx(orgCtx, r.db, nil)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback() }()
	stored, err := sqlcgen.New(tx).UpsertLedgerReportSource(orgCtx, sqlcgen.UpsertLedgerReportSourceParams{
		OrgID:        orgID,
		ReportSource: validSource,
	})
	if err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return stored, nil
}
