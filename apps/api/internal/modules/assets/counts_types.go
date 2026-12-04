package assets

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

// Count statuses (asset_counts.status).
const (
	CountOpen   = "open"
	CountClosed = "closed"
)

// Line results (asset_count_lines.result). missing is written by the close
// for every expected asset that has no line; staff may also record it.
const (
	ResultFound         = "found"
	ResultMissing       = "missing"
	ResultDamaged       = "damaged"
	ResultWrongLocation = "wrong_location"
	ResultUnexpected    = "unexpected"
)

// Resolution kinds the assets applier reads. Other kinds change nothing.
const resolutionCorrected = "corrected"

var (
	// ErrCountNotFound reports a count missing in the caller's organization.
	ErrCountNotFound = errors.New("assets: count not found")
	// ErrCountNotOpen reports a line write or resolution against a closed count.
	ErrCountNotOpen = errors.New("assets: count is closed")
	// ErrCountAlreadyOpen reports a second open count for one site.
	ErrCountAlreadyOpen = errors.New("assets: count already open for site")
	// ErrCountLineInvalid reports a result that does not fit the asset's site.
	ErrCountLineInvalid = errors.New("assets: count line invalid")
	// ErrCountLineNotFound reports a count line missing in the organization.
	ErrCountLineNotFound = errors.New("assets: count line not found")
	// ErrCountResolutionForbidden reports a resolution the caller may not make.
	ErrCountResolutionForbidden = errors.New("assets: count resolution forbidden")
	// ErrCountResolutionRefused reports a correction the asset state does not allow.
	ErrCountResolutionRefused = errors.New("assets: count resolution refused")
)

// AssetCount is one asset count («اموال‌گردانی») of a site.
type AssetCount struct {
	ID        uuid.UUID  `json:"id"`
	SiteID    uuid.UUID  `json:"site_id"`
	Status    string     `json:"status"`
	OpenedBy  string     `json:"opened_by"`
	OpenedAt  time.Time  `json:"opened_at"`
	ClosedBy  *string    `json:"closed_by"`
	ClosedAt  *time.Time `json:"closed_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// AssetCountLine is the result recorded for one asset in one count.
type AssetCountLine struct {
	ID                 uuid.UUID `json:"id"`
	CountID            uuid.UUID `json:"count_id"`
	AssetID            uuid.UUID `json:"asset_id"`
	Result             string    `json:"result"`
	Note               *string   `json:"note"`
	FoundLocationLabel *string   `json:"found_location_label"`
	RecordedBy         string    `json:"recorded_by"`
	RecordedAt         time.Time `json:"recorded_at"`
}

// ProposedResolution names the change a discrepancy for this result proposes.
// Nothing changes until a manager resolves it with a corrected resolution.
func ProposedResolution(result string) string {
	switch result {
	case ResultMissing:
		return "lost"
	case ResultDamaged:
		return "in_repair"
	case ResultWrongLocation:
		return "moved"
	case ResultUnexpected:
		return "none"
	default:
		return ""
	}
}

// LineInput is one recorded count line.
type LineInput struct {
	AssetID            uuid.UUID
	Result             string
	Note               *string
	FoundLocationLabel *string
}

// CountDiscrepancy describes the discrepancy a closed count line opens. The
// composition root adapts it to the discrepancies port.
type CountDiscrepancy struct {
	LineID     uuid.UUID
	SiteID     uuid.UUID
	Result     string
	Expected   int64
	Actual     int64
	DetectedAt time.Time
}

// CountDiscrepancies is the discrepancies port the close uses. Opening runs
// inside the close transaction. LineDiscrepancies maps line ids to the
// discrepancy each one opened.
type CountDiscrepancies interface {
	OpenCountDiscrepancyTx(ctx context.Context, tx *sql.Tx, in CountDiscrepancy) (uuid.UUID, error)
	LineDiscrepancies(ctx context.Context, lineIDs []uuid.UUID) (map[uuid.UUID]uuid.UUID, error)
}

// CountResolution is what the discrepancies applier hands the assets module
// for one asset-count discrepancy.
type CountResolution struct {
	LineID         uuid.UUID
	ResolutionKind string
	Note           *string
	Actor          string
}
