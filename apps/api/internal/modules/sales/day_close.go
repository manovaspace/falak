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
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

const (
	// DayCloseStatusOpen allows edits to lines and notes.
	DayCloseStatusOpen = "open"
	// DayCloseStatusClosed locks edits and indicates Finance entries are posted.
	DayCloseStatusClosed = "closed"

	maxReopenReasonLen = 500
	maxDayCloseNoteLen = 2000
)

// SiteReader resolves core organization sites and their business-day cut-offs
// through structure ports without reading structure SQL tables (ADR-052).
type SiteReader interface {
	SiteExists(ctx context.Context, id uuid.UUID) (bool, error)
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

// PostDayCloseInput is sent to Finance when closing a day close inside tx.
type PostDayCloseInput struct {
	DayCloseID    uuid.UUID
	SiteID        uuid.UUID
	BusinessDate  businessday.Date
	Version       int
	OccurredAt    time.Time
	ActorSubject  string
	AccountTotals []AccountSaleTotal
}

// ReverseDayCloseInput is sent to Finance when reopening a closed day close inside tx.
type ReverseDayCloseInput struct {
	DayCloseID    uuid.UUID
	ClosedVersion int
	ReopenVersion int
	ActorSubject  string
	Reason        string
}

// FinancePoster posts and reverses day-close entries inside the caller's
// database transaction (propagated via database.WithTx) without coupling sales
// to expenses SQL (ADR-052).
type FinancePoster interface {
	PostDayCloseEntries(ctx context.Context, input PostDayCloseInput) ([]uuid.UUID, error)
	ReverseDayCloseEntries(ctx context.Context, input ReverseDayCloseInput) error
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

// DayClose is the per-site, per-business-date sales close aggregate.
type DayClose struct {
	ID                uuid.UUID      `json:"id"`
	SiteID            uuid.UUID      `json:"site_id"`
	BusinessDate      string         `json:"business_date"`
	Status            string         `json:"status"`
	Version           int            `json:"version"`
	Notes             *string        `json:"notes,omitempty"`
	TotalMinor        int64          `json:"total_minor"`
	Lines             []DayCloseLine `json:"lines"`
	ClosedAt          *time.Time     `json:"closed_at,omitempty"`
	ClosedBySubject   *string        `json:"closed_by_subject,omitempty"`
	ReopenedAt        *time.Time     `json:"reopened_at,omitempty"`
	ReopenedBySubject *string        `json:"reopened_by_subject,omitempty"`
	ReopenReason      *string        `json:"reopen_reason,omitempty"`
	CreatedBySubject  string         `json:"created_by_subject"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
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
	SiteID    *uuid.UUID
	FromDate  *businessday.Date
	ToDate    *businessday.Date
	Status    *string
	SiteScope SiteScopeFilter
	Page      int
	PageSize  int
}

// CreateDayCloseInput creates a new open day close.
type CreateDayCloseInput struct {
	SiteID       uuid.UUID
	BusinessDate businessday.Date
	Notes        *string
	Lines        []DayCloseLineInput
	ActorSubject string
}

// UpdateDayCloseInput edits an open day close's notes and/or lines.
type UpdateDayCloseInput struct {
	ExpectedVersion *int
	SetNotes        bool
	Notes           *string
	SetLines        bool
	Lines           []DayCloseLineInput
	ActorSubject    string
}

// CloseDayCloseInput closes an open day close and posts Finance entries.
type CloseDayCloseInput struct {
	ExpectedVersion *int
	OccurredAt      time.Time
	ActorSubject    string
	ChannelNames    map[uuid.UUID]string
	Poster          FinancePoster
}

// ReopenDayCloseInput reopens a closed day close and reverses Finance entries.
type ReopenDayCloseInput struct {
	ExpectedVersion *int
	Reason          string
	ActorSubject    string
	Poster          FinancePoster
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
