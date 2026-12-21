package sales

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/businessday"
	"github.com/manovaspace/falak/apps/api/internal/platform/refs"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

const (
	// DayCloseStatusOpen allows edits to lines and notes.
	DayCloseStatusOpen = "open"
	// DayCloseStatusClosed locks edits and indicates Finance entries are posted.
	DayCloseStatusClosed = "closed"

	// TipSplitShared represents an unallocated ("shared") tip pool.
	TipSplitShared = "shared"
	// TipSplitPerson represents a tip slice assigned to a specific person_party_id.
	TipSplitPerson = "person"

	maxReopenReasonLen = 500
	maxDayCloseNoteLen = 2000
)

// SiteInfo is the narrow site metadata sales needs from structure (ADR-052).
type SiteInfo struct {
	ID                uuid.UUID
	Name              string
	BusinessDayCutoff time.Duration
}

// SiteReader resolves core organization sites and their business-day cut-offs
// through structure ports without reading structure SQL tables (ADR-052).
type SiteReader interface {
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
	ListSites(ctx context.Context) ([]SiteInfo, error)
	BusinessDayCutoff(ctx context.Context, siteID uuid.UUID) (time.Duration, error)
	BusinessDateForSite(ctx context.Context, siteID uuid.UUID, occurredAt time.Time) (businessday.Date, error)
}

// AccountInfo is the narrow money-account view sales needs from expenses (ADR-052).
type AccountInfo struct {
	ID       uuid.UUID
	SiteID   *uuid.UUID
	Label    string
	IsActive bool
}

// AccountReader validates money accounts and resolves display labels across
// module boundaries without querying expenses tables directly (ADR-052).
type AccountReader interface {
	AccountInfo(ctx context.Context, id uuid.UUID) (AccountInfo, error)
	AccountLabels(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error)
}

// AccountSaleTotal is the aggregated net sales amount for one money account.
type AccountSaleTotal struct {
	MoneyAccountID uuid.UUID `json:"money_account_id"`
	AmountMinor    int64     `json:"amount_minor"`
	PaymentMethod  string    `json:"payment_method"`
}

// DayCloseTipPosting is one positive tip slice posted into Finance under
// nature='held_for_others'.
type DayCloseTipPosting struct {
	MoneyAccountID uuid.UUID  `json:"money_account_id"`
	PaymentMethod  string     `json:"payment_method"`
	PersonPartyID  *uuid.UUID `json:"person_party_id,omitempty"`
	AmountMinor    int64      `json:"amount_minor"`
}

// DayCloseCashAdjustment is the over/short cash box adjustment posted on close.
type DayCloseCashAdjustment struct {
	MoneyAccountID uuid.UUID `json:"money_account_id"`
	DeltaMinor     int64     `json:"delta_minor"`
}

// PostDayCloseInput is sent to Finance when closing a day close inside tx.
type PostDayCloseInput struct {
	DayCloseID       uuid.UUID
	SiteID           uuid.UUID
	BusinessDate     businessday.Date
	Version          int
	OccurredAt       time.Time
	ActorSubject     string
	AccountTotals    []AccountSaleTotal
	TipPostings      []DayCloseTipPosting
	CashAdjustment   *DayCloseCashAdjustment
	TipBoxAdjustment *DayCloseCashAdjustment
}

// ReverseDayCloseInput is sent to Finance when reopening a closed day close inside tx.
type ReverseDayCloseInput struct {
	DayCloseID    uuid.UUID
	ClosedVersion int
	ReopenVersion int
	ActorSubject  string
	Reason        string
}

// DayCloseValuation holds one reference-unit valuation snapshot for a closed
// day close, matching the Finance valuation response shape.
type DayCloseValuation struct {
	Unit             string     `json:"unit"`
	RateQuoteID      *string    `json:"rate_quote_id,omitempty"`
	RateInIRR        *string    `json:"rate_in_irr"`
	QuotedAt         *time.Time `json:"quoted_at"`
	Source           *string    `json:"source"`
	EquivalentAmount *string    `json:"equivalent_amount"`
	IsStale          bool       `json:"is_stale"`
	Missing          bool       `json:"missing"`
	IsManualOverride bool       `json:"is_manual_override"`
}

// DayCloseArtifactKey identifies one closed day-close version whose posted
// entry IDs and valuation snapshots are requested from Finance.
type DayCloseArtifactKey struct {
	DayCloseID uuid.UUID
	Version    int
}

// DayCloseArtifacts holds posted entry IDs and closed valuations for one day close.
type DayCloseArtifacts struct {
	PostedEntryIDs []uuid.UUID
	Valuations     []DayCloseValuation
}

// FinancePoster posts and reverses day-close entries inside the caller's
// database transaction (propagated via database.WithTx) without coupling sales
// to expenses SQL (ADR-052).
type FinancePoster interface {
	PostDayCloseEntries(ctx context.Context, input PostDayCloseInput) ([]uuid.UUID, error)
	ReverseDayCloseEntries(ctx context.Context, input ReverseDayCloseInput) error
	DayCloseArtifacts(ctx context.Context, keys []DayCloseArtifactKey) (map[uuid.UUID]DayCloseArtifacts, error)
}

// SiteBoxSummary holds a site's resolved box account and derived movement totals
// for one business-date window.
type SiteBoxSummary struct {
	AccountID    uuid.UUID
	Currency     string
	OpeningMinor int64
	InMinor      int64
	OutMinor     int64
}

// SiteCashBoxesQuery specifies the site and business-date window for cash/tip box lookup.
type SiteCashBoxesQuery struct {
	SiteID             uuid.UUID
	PreferredCashBoxID *uuid.UUID
	WindowStart        time.Time
	WindowEnd          time.Time
	ExcludeDayCloseID  *uuid.UUID
}

// SiteCashBoxesSummary holds the resolved main cash box and tip box for a site.
type SiteCashBoxesSummary struct {
	CashBox *SiteBoxSummary
	TipBox  *SiteBoxSummary
}

// SiteCashBoxReader resolves a site's active cash box and tip box balances
// through an expenses port without touching expenses SQL (ADR-052).
type SiteCashBoxReader interface {
	SiteCashBoxesSummary(ctx context.Context, query SiteCashBoxesQuery) (SiteCashBoxesSummary, error)
}

// CashOverShortDiscrepancyInput carries the fields needed to open a cash_over_short
// discrepancy inside the day-close transaction.
type CashOverShortDiscrepancyInput struct {
	DayCloseID     uuid.UUID
	SiteID         uuid.UUID
	Version        int
	ExpectedMinor  int64
	ActualMinor    int64
	OverShortMinor int64
	Unit           string
	OccurredAt     time.Time
}

// DayCloseDiscrepancyRef identifies one discrepancy opened by a day close.
type DayCloseDiscrepancyRef struct {
	DiscrepancyID uuid.UUID
	DayCloseID    uuid.UUID
	Version       int64
}

// DiscrepancyWriter opens and auto-closes cross-module cash_over_short
// discrepancies inside the day-close transaction (via database.WithTx, ADR-052).
type DiscrepancyWriter interface {
	OpenCashOverShortDiscrepancy(ctx context.Context, input CashOverShortDiscrepancyInput) (uuid.UUID, error)
	CloseBySource(ctx context.Context, source, closingRef refs.Ref, actor, note string) (int, error)
	DiscrepanciesByDayClose(ctx context.Context, dayCloseIDs []uuid.UUID) ([]DayCloseDiscrepancyRef, error)
}

// PaymentMethodAccount maps a site's payment method (and optional channel) to a
// target money account.
type PaymentMethodAccount struct {
	ID               uuid.UUID  `json:"id"`
	SiteID           uuid.UUID  `json:"site_id"`
	PaymentMethod    string     `json:"payment_method"`
	ChannelID        *uuid.UUID `json:"channel_id,omitempty"`
	MoneyAccountID   uuid.UUID  `json:"money_account_id"`
	MoneyAccountName *string    `json:"money_account_name,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// PaymentMethodAccountInput specifies one mapping entry in a site's mapping config.
type PaymentMethodAccountInput struct {
	PaymentMethod  string
	ChannelID      *uuid.UUID
	MoneyAccountID uuid.UUID
}

// DayCloseLine is one sales breakdown row on a day close.
type DayCloseLine struct {
	ID            uuid.UUID  `json:"id"`
	ChannelID     *uuid.UUID `json:"channel_id,omitempty"`
	ChannelName   *string    `json:"channel_name,omitempty"`
	PaymentMethod string     `json:"payment_method"`
	AmountMinor   int64      `json:"amount_minor"`
	OrderCount    *int32     `json:"order_count,omitempty"`
	Position      int32      `json:"position"`
}

// DayCloseLineInput creates or replaces one line on a day close.
type DayCloseLineInput struct {
	ChannelID     *uuid.UUID
	PaymentMethod string
	AmountMinor   int64
	OrderCount    *int32
}

// DayCloseTip is one recorded tip row on a day close, optionally attributed to
// a person_party_id or left nil for the "shared" pool.
type DayCloseTip struct {
	ID            uuid.UUID  `json:"id"`
	PaymentMethod string     `json:"payment_method"`
	PersonPartyID *uuid.UUID `json:"person_party_id,omitempty"`
	PersonName    *string    `json:"person_name,omitempty"`
	SplitMode     string     `json:"split_mode"`
	AmountMinor   int64      `json:"amount_minor"`
	Position      int32      `json:"position"`
}

// DayCloseTipInput creates or replaces one tip row on a day close.
type DayCloseTipInput struct {
	PaymentMethod string
	PersonPartyID *uuid.UUID
	SplitMode     string
	AmountMinor   int64
}

// DayClose is the per-site, per-business-date sales close aggregate.
type DayClose struct {
	ID                   uuid.UUID           `json:"id"`
	SiteID               uuid.UUID           `json:"site_id"`
	BusinessDate         string              `json:"business_date"`
	Status               string              `json:"status"`
	Version              int                 `json:"version"`
	Notes                *string             `json:"notes,omitempty"`
	DifferenceNote       *string             `json:"difference_note,omitempty"`
	TotalMinor           int64               `json:"total_minor"`
	TipsTotalMinor       int64               `json:"tips_total_minor"`
	Lines                []DayCloseLine      `json:"lines"`
	Tips                 []DayCloseTip       `json:"tips"`
	OpeningCashMinor     *int64              `json:"opening_cash_minor,omitempty"`
	CashSalesMinor       *int64              `json:"cash_sales_minor,omitempty"`
	CashInMinor          *int64              `json:"cash_in_minor,omitempty"`
	CashOutMinor         *int64              `json:"cash_out_minor,omitempty"`
	CountedCashMinor     *int64              `json:"counted_cash_minor,omitempty"`
	ExpectedCashMinor    *int64              `json:"expected_cash_minor,omitempty"`
	OverShortMinor       *int64              `json:"over_short_minor,omitempty"`
	CashBoxID            *uuid.UUID          `json:"cash_box_id,omitempty"`
	TipBoxOpeningMinor   *int64              `json:"tip_box_opening_minor,omitempty"`
	TipBoxCountedMinor   *int64              `json:"tip_box_counted_minor,omitempty"`
	TipBoxExpectedMinor  *int64              `json:"tip_box_expected_minor,omitempty"`
	TipBoxOverShortMinor *int64              `json:"tip_box_over_short_minor,omitempty"`
	TipBoxID             *uuid.UUID          `json:"tip_box_id,omitempty"`
	DiscrepancyID        *uuid.UUID          `json:"discrepancy_id,omitempty"`
	TipBoxDiscrepancyID  *uuid.UUID          `json:"tip_box_discrepancy_id,omitempty"`
	PostedEntryIDs       []uuid.UUID         `json:"posted_entry_ids"`
	Valuations           []DayCloseValuation `json:"valuations"`
	AllowedActions       []string            `json:"allowed_actions"`
	ClosedAt             *time.Time          `json:"closed_at,omitempty"`
	ClosedBySubject      *string             `json:"closed_by_subject,omitempty"`
	ReopenedAt           *time.Time          `json:"reopened_at,omitempty"`
	ReopenedBySubject    *string             `json:"reopened_by_subject,omitempty"`
	ReopenReason         *string             `json:"reopen_reason,omitempty"`
	CreatedBySubject     string              `json:"created_by_subject"`
	CreatedAt            time.Time           `json:"created_at"`
	UpdatedAt            time.Time           `json:"updated_at"`
}

// DayCloseSiteSummary reports unclosed previous-day day closes for one site.
type DayCloseSiteSummary struct {
	SiteID                uuid.UUID `json:"site_id"`
	SiteName              string    `json:"site_name"`
	CurrentBusinessDate   string    `json:"current_business_date"`
	UnclosedPreviousCount int       `json:"unclosed_previous_count"`
}

// DayCloseSummary reports site-scoped unclosed previous-day day closes.
type DayCloseSummary struct {
	UnclosedPreviousCount int                   `json:"unclosed_previous_count"`
	BySite                []DayCloseSiteSummary `json:"by_site"`
}

// DayCloseRevision is one immutable entry in a day close's audit trail.
type DayCloseRevision struct {
	Revision       int                `json:"revision"`
	ParentRevision *int               `json:"parent_revision,omitempty"`
	RestoredFrom   *int               `json:"restored_from,omitempty"`
	Action         string             `json:"action"`
	ActorSubject   string             `json:"actor_subject"`
	CreatedAt      time.Time          `json:"created_at"`
	Snapshot       json.RawMessage    `json:"snapshot"`
	Changes        []revisions.Change `json:"changes"`
	Details        json.RawMessage    `json:"details,omitempty"`
}

// SiteScopeFilter restricts list queries to the caller's allowed sites.
type SiteScopeFilter struct {
	Restrict bool
	SiteIDs  []uuid.UUID
}

// DayCloseListFilter narrows day-close list queries.
type DayCloseListFilter struct {
	SiteID          *uuid.UUID
	FromDate        *businessday.Date
	ToDate          *businessday.Date
	Status          *string
	Search          string
	MatchingSiteIDs []uuid.UUID
	SiteScope       SiteScopeFilter
	Page            int
	PageSize        int
}

// CreateDayCloseInput creates a new open day close.
type CreateDayCloseInput struct {
	SiteID             uuid.UUID
	BusinessDate       businessday.Date
	Notes              *string
	Lines              []DayCloseLineInput
	OpeningCashMinor   *int64
	CountedCashMinor   *int64
	TipBoxOpeningMinor *int64
	TipBoxCountedMinor *int64
	Tips               []DayCloseTipInput
	ActorSubject       string
}

// UpdateDayCloseInput edits an open day close's notes, lines, cash counts, and/or tips.
type UpdateDayCloseInput struct {
	ExpectedVersion    *int
	SetNotes           bool
	Notes              *string
	SetLines           bool
	Lines              []DayCloseLineInput
	SetOpeningCash     bool
	OpeningCashMinor   *int64
	SetCountedCash     bool
	CountedCashMinor   *int64
	SetTipBoxOpening   bool
	TipBoxOpeningMinor *int64
	SetTipBoxCounted   bool
	TipBoxCountedMinor *int64
	SetTips            bool
	Tips               []DayCloseTipInput
	ActorSubject       string
}

// CloseDayCloseInput closes an open day close and posts Finance entries.
type CloseDayCloseInput struct {
	ExpectedVersion    *int
	DifferenceNote     *string
	OccurredAt         time.Time
	WindowStart        time.Time
	WindowEnd          time.Time
	ActorSubject       string
	ChannelNames       map[uuid.UUID]string
	SetOpeningCash     bool
	OpeningCashMinor   *int64
	SetCountedCash     bool
	CountedCashMinor   *int64
	SetTipBoxOpening   bool
	TipBoxOpeningMinor *int64
	SetTipBoxCounted   bool
	TipBoxCountedMinor *int64
	SetTips            bool
	Tips               []DayCloseTipInput
	Boxes              SiteCashBoxReader
	Poster             FinancePoster
	Discrepancies      DiscrepancyWriter
}

// ReopenDayCloseInput reopens a closed day close and reverses Finance entries.
type ReopenDayCloseInput struct {
	ExpectedVersion *int
	Reason          string
	ActorSubject    string
	Poster          FinancePoster
	Discrepancies   DiscrepancyWriter
}

// DayCloseStore persists per-site payment-method account mappings and day closes.
type DayCloseStore interface {
	ListPaymentMethodAccounts(ctx context.Context, siteID uuid.UUID) ([]PaymentMethodAccount, error)
	ReplacePaymentMethodAccounts(ctx context.Context, siteID uuid.UUID, items []PaymentMethodAccountInput) ([]PaymentMethodAccount, error)
	ListDayCloses(ctx context.Context, filter DayCloseListFilter) ([]DayClose, int, error)
	GetDayClose(ctx context.Context, id uuid.UUID) (DayClose, error)
	CreateDayClose(ctx context.Context, input CreateDayCloseInput) (DayClose, error)
	UpdateDayClose(ctx context.Context, id uuid.UUID, input UpdateDayCloseInput) (DayClose, error)
	CloseDayClose(ctx context.Context, id uuid.UUID, input CloseDayCloseInput) (DayClose, error)
	ReopenDayClose(ctx context.Context, id uuid.UUID, input ReopenDayCloseInput) (DayClose, error)
	ListDayCloseRevisions(ctx context.Context, dayCloseID uuid.UUID) ([]DayCloseRevision, error)
	SummaryUnclosedPrevious(ctx context.Context, siteDates map[uuid.UUID]businessday.Date) (map[uuid.UUID]int, error)
}

type channelMethodKey struct {
	hasChannel bool
	channelID  uuid.UUID
	method     string
}

// AggregateDayCloseByAccount resolves each line's payment method (and optional
// channel) against site mappings and computes deterministic per-money-account
// sales totals. Every line must resolve to a mapping; lines with AmountMinor == 0
// are validated for mapping coverage but omitted from the returned posting totals.
func AggregateDayCloseByAccount(
	lines []DayCloseLine,
	mappings []PaymentMethodAccount,
	channelNames map[uuid.UUID]string,
) ([]AccountSaleTotal, error) {
	byChannel := make(map[channelMethodKey]uuid.UUID, len(mappings))
	byDefault := make(map[string]uuid.UUID, len(mappings))

	for _, m := range mappings {
		method := strings.TrimSpace(m.PaymentMethod)
		if m.ChannelID != nil && *m.ChannelID != uuid.Nil {
			byChannel[channelMethodKey{hasChannel: true, channelID: *m.ChannelID, method: method}] = m.MoneyAccountID
		} else {
			byDefault[method] = m.MoneyAccountID
		}
	}

	type accAccum struct {
		amount  int64
		methods map[string]struct{}
		first   string
	}
	accums := make(map[uuid.UUID]*accAccum)

	for _, line := range lines {
		method := strings.TrimSpace(line.PaymentMethod)
		var (
			accountID uuid.UUID
			ok        bool
		)
		if line.ChannelID != nil && *line.ChannelID != uuid.Nil {
			accountID, ok = byChannel[channelMethodKey{hasChannel: true, channelID: *line.ChannelID, method: method}]
			if !ok {
				accountID, ok = byDefault[method]
			}
		} else {
			accountID, ok = byDefault[method]
		}
		if !ok || accountID == uuid.Nil {
			var chName string
			if line.ChannelName != nil {
				chName = *line.ChannelName
			} else if line.ChannelID != nil {
				chName = channelNames[*line.ChannelID]
			}
			return nil, &UnmappedPaymentMethodError{
				PaymentMethod: method,
				ChannelID:     line.ChannelID,
				ChannelName:   chName,
			}
		}

		if line.AmountMinor <= 0 {
			continue
		}
		acc, exists := accums[accountID]
		if !exists {
			acc = &accAccum{
				methods: make(map[string]struct{}, 2),
				first:   method,
			}
			accums[accountID] = acc
		}
		acc.amount += line.AmountMinor
		acc.methods[method] = struct{}{}
	}

	out := make([]AccountSaleTotal, 0, len(accums))
	for accountID, acc := range accums {
		if acc.amount <= 0 {
			continue
		}
		method := acc.first
		if len(acc.methods) > 1 {
			method = "other"
		}
		out = append(out, AccountSaleTotal{
			MoneyAccountID: accountID,
			AmountMinor:    acc.amount,
			PaymentMethod:  method,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].MoneyAccountID.String() < out[j].MoneyAccountID.String()
	})
	return out, nil
}

func normalizeAndValidateMappings(items []PaymentMethodAccountInput, allowedMethods map[string]struct{}) ([]PaymentMethodAccountInput, error) {
	seen := make(map[channelMethodKey]struct{}, len(items))
	out := make([]PaymentMethodAccountInput, 0, len(items))
	for _, item := range items {
		method := strings.TrimSpace(item.PaymentMethod)
		if _, ok := allowedMethods[method]; !ok {
			return nil, invalidError(apierr.SalesDayCloseInvalidPaymentMethod, fmt.Sprintf("invalid payment_method %q", method))
		}
		if item.MoneyAccountID == uuid.Nil {
			return nil, invalidError(apierr.InvalidID, "money_account_id is required")
		}
		var chID *uuid.UUID
		key := channelMethodKey{method: method}
		if item.ChannelID != nil {
			if *item.ChannelID == uuid.Nil {
				return nil, invalidError(apierr.InvalidID, "channel_id must be a valid UUID")
			}
			id := *item.ChannelID
			chID = &id
			key.hasChannel = true
			key.channelID = id
		}
		if _, dup := seen[key]; dup {
			return nil, invalidError(apierr.InvalidBody, "duplicate payment_method and channel_id mapping")
		}
		seen[key] = struct{}{}
		out = append(out, PaymentMethodAccountInput{
			PaymentMethod:  method,
			ChannelID:      chID,
			MoneyAccountID: item.MoneyAccountID,
		})
	}
	return out, nil
}

func normalizeAndValidateDayCloseLines(lines []DayCloseLineInput, allowedMethods map[string]struct{}) ([]DayCloseLineInput, error) {
	seen := make(map[channelMethodKey]struct{}, len(lines))
	out := make([]DayCloseLineInput, 0, len(lines))
	for _, line := range lines {
		method := strings.TrimSpace(line.PaymentMethod)
		if _, ok := allowedMethods[method]; !ok {
			return nil, invalidError(apierr.SalesDayCloseInvalidPaymentMethod, fmt.Sprintf("invalid payment_method %q", method))
		}
		if line.AmountMinor < 0 {
			return nil, invalidError(apierr.InvalidAmount, "amount_minor must be zero or positive")
		}
		if line.OrderCount != nil && *line.OrderCount < 0 {
			return nil, invalidError(apierr.InvalidQuantity, "order_count must be zero or positive")
		}
		var chID *uuid.UUID
		key := channelMethodKey{method: method}
		if line.ChannelID != nil {
			if *line.ChannelID == uuid.Nil {
				return nil, invalidError(apierr.InvalidID, "channel_id must be a valid UUID")
			}
			id := *line.ChannelID
			chID = &id
			key.hasChannel = true
			key.channelID = id
		}
		if _, dup := seen[key]; dup {
			return nil, invalidError(apierr.InvalidBody, "duplicate payment_method and channel_id line")
		}
		seen[key] = struct{}{}
		out = append(out, DayCloseLineInput{
			ChannelID:     chID,
			PaymentMethod: method,
			AmountMinor:   line.AmountMinor,
			OrderCount:    line.OrderCount,
		})
	}
	return out, nil
}

func normalizeNotes(notes *string) (*string, error) {
	if notes == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*notes)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > maxDayCloseNoteLen {
		return nil, invalidError(apierr.InvalidRequest, "notes must be 2000 characters or fewer")
	}
	return &trimmed, nil
}

// ExpectedCash computes expected drawer/box cash in minor units from opening,
// cash sales, cash inflows, and cash outflows.
func ExpectedCash(opening, cashSales, cashIn, cashOut int64) int64 {
	return opening + cashSales + cashIn - cashOut
}

// OverOrShort computes counted minus expected cash in minor units (positive = over, negative = short).
func OverOrShort(counted, expected int64) int64 {
	return counted - expected
}

// CashSalesMinor sums the amount_minor across day close lines with payment_method == "cash".
func CashSalesMinor(lines []DayCloseLine) int64 {
	var total int64
	for _, l := range lines {
		if strings.TrimSpace(l.PaymentMethod) == "cash" {
			total += l.AmountMinor
		}
	}
	return total
}

// CashTipsMinor sums the amount_minor across day close tips with payment_method == "cash".
func CashTipsMinor(tips []DayCloseTip) int64 {
	var total int64
	for _, t := range tips {
		if strings.TrimSpace(t.PaymentMethod) == "cash" {
			total += t.AmountMinor
		}
	}
	return total
}

// PreferredCashAccountFromMappings returns the site's default mapped cash
// money_account_id if configured.
func PreferredCashAccountFromMappings(mappings []PaymentMethodAccount) *uuid.UUID {
	for _, m := range mappings {
		if strings.TrimSpace(m.PaymentMethod) == "cash" && m.ChannelID == nil && m.MoneyAccountID != uuid.Nil {
			id := m.MoneyAccountID
			return &id
		}
	}
	return nil
}

type tipSplitKey struct {
	method   string
	hasParty bool
	partyID  uuid.UUID
}

// NormalizeAndValidateDayCloseTips validates payment methods, amounts, and
// shared/person split invariants, returning normalized DayCloseTipInput items.
func NormalizeAndValidateDayCloseTips(tips []DayCloseTipInput, allowedMethods map[string]struct{}) ([]DayCloseTipInput, error) {
	seen := make(map[tipSplitKey]struct{}, len(tips))
	out := make([]DayCloseTipInput, 0, len(tips))
	for _, tip := range tips {
		method := strings.TrimSpace(tip.PaymentMethod)
		if _, ok := allowedMethods[method]; !ok {
			return nil, invalidError(apierr.SalesDayCloseInvalidPaymentMethod, fmt.Sprintf("invalid payment_method %q", method))
		}
		if tip.AmountMinor < 0 {
			return nil, invalidError(apierr.InvalidAmount, "tip amount_minor must be zero or positive")
		}
		var personID *uuid.UUID
		key := tipSplitKey{method: method}
		if tip.PersonPartyID != nil {
			if *tip.PersonPartyID == uuid.Nil {
				return nil, invalidError(apierr.InvalidID, "person_party_id must be a valid UUID")
			}
			id := *tip.PersonPartyID
			personID = &id
			key.hasParty = true
			key.partyID = id
		}

		mode := strings.TrimSpace(tip.SplitMode)
		switch mode {
		case "":
			if personID == nil {
				mode = TipSplitShared
			} else {
				mode = TipSplitPerson
			}
		case TipSplitShared:
			if personID != nil {
				return nil, invalidError(apierr.InvalidBody, "split_mode 'shared' cannot specify person_party_id")
			}
		case TipSplitPerson:
			if personID == nil {
				return nil, invalidError(apierr.InvalidBody, "split_mode 'person' requires person_party_id")
			}
		default:
			return nil, invalidError(apierr.InvalidBody, "split_mode must be 'shared' or 'person'")
		}

		if _, dup := seen[key]; dup {
			return nil, invalidError(apierr.InvalidBody, "duplicate tip payment_method and person_party_id")
		}
		seen[key] = struct{}{}
		out = append(out, DayCloseTipInput{
			PaymentMethod: method,
			PersonPartyID: personID,
			SplitMode:     mode,
			AmountMinor:   tip.AmountMinor,
		})
	}
	return out, nil
}

// AggregateDayCloseTips resolves each positive tip slice to its target Finance
// money account: cash tips go to tipBoxID, and non-cash tips go to that method's
// mapped receiving account. Zero-amount tips are skipped.
func AggregateDayCloseTips(tips []DayCloseTip, mappings []PaymentMethodAccount, tipBoxID *uuid.UUID) ([]DayCloseTipPosting, error) {
	byDefault := make(map[string]uuid.UUID, len(mappings))
	byAnyMethod := make(map[string]uuid.UUID, len(mappings))
	for _, m := range mappings {
		method := strings.TrimSpace(m.PaymentMethod)
		if m.ChannelID == nil {
			byDefault[method] = m.MoneyAccountID
		} else if _, exists := byAnyMethod[method]; !exists {
			byAnyMethod[method] = m.MoneyAccountID
		}
	}

	out := make([]DayCloseTipPosting, 0, len(tips))
	for _, tip := range tips {
		if tip.AmountMinor <= 0 {
			continue
		}
		method := strings.TrimSpace(tip.PaymentMethod)
		var targetAccountID uuid.UUID
		if method == "cash" {
			if tipBoxID == nil || *tipBoxID == uuid.Nil {
				return nil, invalidError(apierr.SalesTipBoxNotFound, "no active tip box configured for site")
			}
			targetAccountID = *tipBoxID
		} else {
			accID, ok := byDefault[method]
			if !ok {
				accID, ok = byAnyMethod[method]
			}
			if !ok || accID == uuid.Nil {
				return nil, &UnmappedPaymentMethodError{PaymentMethod: method}
			}
			targetAccountID = accID
		}
		var personCopy *uuid.UUID
		if tip.PersonPartyID != nil {
			id := *tip.PersonPartyID
			personCopy = &id
		}
		out = append(out, DayCloseTipPosting{
			MoneyAccountID: targetAccountID,
			PaymentMethod:  method,
			PersonPartyID:  personCopy,
			AmountMinor:    tip.AmountMinor,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].MoneyAccountID.String() != out[j].MoneyAccountID.String() {
			return out[i].MoneyAccountID.String() < out[j].MoneyAccountID.String()
		}
		if out[i].PaymentMethod != out[j].PaymentMethod {
			return out[i].PaymentMethod < out[j].PaymentMethod
		}
		pi, pj := "", ""
		if out[i].PersonPartyID != nil {
			pi = out[i].PersonPartyID.String()
		}
		if out[j].PersonPartyID != nil {
			pj = out[j].PersonPartyID.String()
		}
		return pi < pj
	})
	return out, nil
}
