package expenses

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
	"github.com/manovaspace/falak/apps/api/internal/platform/pagination"
)

const (
	CurrentAccountDirectionBusinessOwes = "business_owes"
	CurrentAccountDirectionPartyOwes    = "party_owes"
	CurrentAccountDirectionSettled      = "settled"
)

// CurrentAccountMovementKind is the closed set of movement kinds on a party's current account.
type CurrentAccountMovementKind string

const (
	MovementPaidFromPersonalAccount     CurrentAccountMovementKind = "paid_from_personal_account"
	MovementReceivedIntoPersonalAccount CurrentAccountMovementKind = "received_into_personal_account"
	MovementTransferFromPersonalAccount CurrentAccountMovementKind = "transfer_from_personal_account"
	MovementTransferToPersonalAccount   CurrentAccountMovementKind = "transfer_to_personal_account"
	MovementPersonalAccountOpening      CurrentAccountMovementKind = "personal_account_opening"
	MovementPersonalAccountAdjustment   CurrentAccountMovementKind = "personal_account_adjustment"
	MovementOwnerOrFinancingOut         CurrentAccountMovementKind = "owner_or_financing_out"
	MovementOwnerOrFinancingIn          CurrentAccountMovementKind = "owner_or_financing_in"
)

// allocatedEntryRef is the site and uploader of the entry a payment allocation names.
type allocatedEntryRef struct {
	SiteID       *uuid.UUID
	OwnerSubject string
}

// CurrentAccountRawMovement is one unsorted movement before running-balance derivation.
//
// Entry is set on every row that names an entry (Term A entry, opening and
// adjustment rows, and Term B payment allocations) and nil otherwise. Restricted
// is set by the handler when the caller cannot read Entry; Title is then omitted.
type CurrentAccountRawMovement struct {
	SortID         uuid.UUID
	OccurredAt     time.Time
	Kind           CurrentAccountMovementKind
	AmountMinor    int64
	EntryID        *uuid.UUID
	PaymentID      *uuid.UUID
	MoneyAccountID *uuid.UUID
	SiteID         *uuid.UUID
	Title          *string
	Entry          *allocatedEntryRef
	Restricted     bool
}

// CurrentAccountMovement is one movement row returned on GET /api/v1/current-accounts/:partyId.
type CurrentAccountMovement struct {
	OccurredAt               time.Time                  `json:"occurred_at"`
	Kind                     CurrentAccountMovementKind `json:"kind"`
	AmountMinorUnits         string                     `json:"amount_minor_units"`
	RunningBalanceMinorUnits string                     `json:"running_balance_minor_units"`
	EntryID                  *string                    `json:"entry_id"`
	PaymentID                *string                    `json:"payment_id"`
	MoneyAccountID           *string                    `json:"money_account_id"`
	SiteID                   *string                    `json:"site_id"`
	Title                    *string                    `json:"title"`
	Restricted               bool                       `json:"restricted"`
}

// CurrentAccountDetailResponse is the response of GET /api/v1/current-accounts/:partyId.
type CurrentAccountDetailResponse struct {
	PartyID                  string                   `json:"party_id"`
	Nature                   CategoryNature           `json:"nature"`
	BalanceMinorUnits        string                   `json:"balance_minor_units"`
	Direction                string                   `json:"direction"`
	Scope                    string                   `json:"scope"`
	OpeningBalanceMinorUnits string                   `json:"opening_balance_minor_units"`
	Movements                []CurrentAccountMovement `json:"movements"`
	Total                    int                      `json:"total"`
}

// CurrentAccountSummary is one row on GET /api/v1/current-accounts.
type CurrentAccountSummary struct {
	PartyID           string         `json:"party_id"`
	DisplayName       string         `json:"display_name"`
	Nature            CategoryNature `json:"nature"`
	BalanceMinorUnits string         `json:"balance_minor_units"`
	Direction         string         `json:"direction"`
}

// CurrentAccountListResponse is the response of GET /api/v1/current-accounts.
type CurrentAccountListResponse struct {
	Items    []CurrentAccountSummary `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"page_size"`
	Total    int                     `json:"total"`
	Scope    string                  `json:"scope"`
}

// CurrentAccountNature returns owner when the party holds the owner role, otherwise financing.
func CurrentAccountNature(roles []PartyRole) CategoryNature {
	for _, role := range roles {
		if role == PartyRoleOwner {
			return NatureOwner
		}
	}
	return NatureFinancing
}

// CurrentAccountSignedAmount returns the signed minor-unit delta for a movement kind
// (+ means business owes the party more; - means business owes less / party owes more).
func CurrentAccountSignedAmount(kind CurrentAccountMovementKind, amountMinor int64) (int64, bool) {
	switch kind {
	case MovementPaidFromPersonalAccount:
		return -AccountMovementDelta(MovementActivePayment, amountMinor), true
	case MovementReceivedIntoPersonalAccount:
		return -AccountMovementDelta(MovementIn, amountMinor), true
	case MovementTransferFromPersonalAccount:
		return -AccountMovementDelta(MovementOutgoingTransfer, amountMinor), true
	case MovementTransferToPersonalAccount:
		return -AccountMovementDelta(MovementIncomingTransfer, amountMinor), true
	case MovementPersonalAccountOpening:
		return -AccountMovementDelta(MovementOpening, amountMinor), true
	case MovementPersonalAccountAdjustment:
		return -AccountMovementDelta(MovementAdjustment, amountMinor), true
	case MovementOwnerOrFinancingOut:
		return -amountMinor, true
	case MovementOwnerOrFinancingIn:
		return amountMinor, true
	default:
		return 0, false
	}
}

// CurrentAccountDirectionForBalance maps a balance in minor units to its direction label.
func CurrentAccountDirectionForBalance(balanceMinor int64) string {
	switch {
	case balanceMinor > 0:
		return CurrentAccountDirectionBusinessOwes
	case balanceMinor < 0:
		return CurrentAccountDirectionPartyOwes
	default:
		return CurrentAccountDirectionSettled
	}
}

func mapTermAAccountMovement(accountID uuid.UUID, m AccountMovement) (CurrentAccountRawMovement, bool) {
	if m.IsDraft || m.IsVoid || m.UnclearedCheque {
		return CurrentAccountRawMovement{}, false
	}
	accPtr := &accountID
	var kind CurrentAccountMovementKind
	var siteID *uuid.UUID
	switch m.Kind {
	case MovementActivePayment:
		kind = MovementPaidFromPersonalAccount
		siteID = m.SiteID
	case MovementIn:
		kind = MovementReceivedIntoPersonalAccount
		siteID = m.SiteID
	case MovementOutgoingTransfer:
		kind = MovementTransferFromPersonalAccount
		siteID = m.ToAccountSiteID
	case MovementIncomingTransfer:
		kind = MovementTransferToPersonalAccount
		siteID = m.FromAccountSiteID
	case MovementOpening:
		kind = MovementPersonalAccountOpening
		siteID = m.SiteID
		if siteID == nil {
			siteID = m.FromAccountSiteID
		}
	case MovementAdjustment:
		kind = MovementPersonalAccountAdjustment
		siteID = m.SiteID
		if siteID == nil {
			siteID = m.FromAccountSiteID
		}
	default:
		return CurrentAccountRawMovement{}, false
	}
	return CurrentAccountRawMovement{
		SortID:         m.ID,
		OccurredAt:     m.OccurredAt.UTC(),
		Kind:           kind,
		AmountMinor:    m.AmountMinor,
		EntryID:        m.EntryID,
		PaymentID:      m.PaymentID,
		MoneyAccountID: accPtr,
		SiteID:         siteID,
		Title:          m.Title,
	}, true
}

func uuidPtrString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

// attachEntryRefs sets Entry on every movement that names an entry, using the
// entry's site and uploader from refs. An entry missing from refs gets the zero
// reference, which the read rule treats as unreadable unless the caller holds an
// organization-wide read.
func attachEntryRefs(byParty map[uuid.UUID][]CurrentAccountRawMovement, refs map[uuid.UUID]allocatedEntryRef) {
	for partyID := range byParty {
		rows := byParty[partyID]
		for i := range rows {
			if rows[i].EntryID == nil {
				continue
			}
			ref := refs[*rows[i].EntryID]
			rows[i].Entry = &ref
		}
	}
}

// restrictCurrentAccountTitles hides the title of each row whose entry the caller
// cannot read, as decided by canRead(entry site, entry uploader). The row keeps its
// entry_id, payment, amount and running balance, so the statement still adds up.
// Rows that name no entry are left unchanged.
func restrictCurrentAccountTitles(rows []CurrentAccountRawMovement, canRead func(siteID *uuid.UUID, ownerSubject string) bool) {
	for i := range rows {
		m := &rows[i]
		if m.Entry == nil {
			continue
		}
		if canRead(m.Entry.SiteID, m.Entry.OwnerSubject) {
			continue
		}
		m.Restricted = true
		m.Title = nil
	}
}

// restrictCurrentAccountMovements applies restrictCurrentAccountTitles with the
// caller's entry read rule.
func restrictCurrentAccountMovements(c fiber.Ctx, h Handler, rows []CurrentAccountRawMovement) {
	eval := newActionEvaluator(c.Context(), h)
	restrictCurrentAccountTitles(rows, func(siteID *uuid.UUID, ownerSubject string) bool {
		return entryReadableByEval(eval, uuidPtrString(siteID), ownerSubject)
	})
}

// BuildCurrentAccountStatement builds a sorted, windowed, paginated statement from movements.
func BuildCurrentAccountStatement(
	partyID uuid.UUID,
	nature CategoryNature,
	scope string,
	movements []CurrentAccountRawMovement,
	from, to *time.Time,
	limit, offset int,
) CurrentAccountDetailResponse {
	ordered := make([]CurrentAccountRawMovement, len(movements))
	copy(ordered, movements)
	sort.Slice(ordered, func(i, j int) bool {
		if !ordered[i].OccurredAt.Equal(ordered[j].OccurredAt) {
			return ordered[i].OccurredAt.Before(ordered[j].OccurredAt)
		}
		return ordered[i].SortID.String() < ordered[j].SortID.String()
	})

	var totalBalance, openingBalance int64
	windowed := make([]CurrentAccountRawMovement, 0, len(ordered))
	for _, m := range ordered {
		signed, ok := CurrentAccountSignedAmount(m.Kind, m.AmountMinor)
		if !ok {
			continue
		}
		totalBalance += signed
		if from != nil && m.OccurredAt.Before(*from) {
			openingBalance += signed
			continue
		}
		if to != nil && !m.OccurredAt.Before(*to) {
			continue
		}
		windowed = append(windowed, m)
	}

	running := openingBalance
	allItems := make([]CurrentAccountMovement, 0, len(windowed))
	for _, m := range windowed {
		signed, _ := CurrentAccountSignedAmount(m.Kind, m.AmountMinor)
		running += signed
		allItems = append(allItems, CurrentAccountMovement{
			OccurredAt:               m.OccurredAt.UTC(),
			Kind:                     m.Kind,
			AmountMinorUnits:         strconv.FormatInt(signed, 10),
			RunningBalanceMinorUnits: strconv.FormatInt(running, 10),
			EntryID:                  uuidPtrString(m.EntryID),
			PaymentID:                uuidPtrString(m.PaymentID),
			MoneyAccountID:           uuidPtrString(m.MoneyAccountID),
			SiteID:                   uuidPtrString(m.SiteID),
			Title:                    m.Title,
			Restricted:               m.Restricted,
		})
	}

	total := len(allItems)
	if limit <= 0 {
		limit = pagination.DefaultPageSize
	}
	if offset < 0 {
		offset = 0
	}
	paged := make([]CurrentAccountMovement, 0)
	if offset < total {
		end := offset + limit
		if end > total {
			end = total
		}
		paged = allItems[offset:end]
	}

	return CurrentAccountDetailResponse{
		PartyID:                  partyID.String(),
		Nature:                   nature,
		BalanceMinorUnits:        strconv.FormatInt(totalBalance, 10),
		Direction:                CurrentAccountDirectionForBalance(totalBalance),
		Scope:                    scope,
		OpeningBalanceMinorUnits: strconv.FormatInt(openingBalance, 10),
		Movements:                paged,
		Total:                    total,
	}
}

func parseLimitOffset(c fiber.Ctx) (limit, offset int, err error) {
	limit = pagination.DefaultPageSize
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil || v < 1 || v > pagination.MaxPageSize {
			return 0, 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, "limit must be between 1 and 100")
		}
		limit = v
	}
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil || v < 0 {
			return 0, 0, apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, "offset must be a non-negative integer")
		}
		offset = v
	}
	return limit, offset, nil
}

func (h Handler) getCurrentAccount(c fiber.Ctx) error {
	partyID, err := uuid.Parse(strings.TrimSpace(c.Params("partyId")))
	if err != nil || partyID == uuid.Nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidID, "invalid party ID")
	}
	if h.Parties == nil {
		return apierr.New(fiber.StatusServiceUnavailable, apierr.ServiceUnavailable, "party lookup unavailable")
	}
	exists, err := h.Parties.PartyExists(c.Context(), partyID)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify party")
	}
	if !exists {
		return apierr.New(fiber.StatusNotFound, apierr.PartyNotFound, "party not found")
	}

	var fromPtr, toPtr *time.Time
	if rawFrom := strings.TrimSpace(c.Query("from")); rawFrom != "" {
		from, parseErr := parseFilterTime(rawFrom, false)
		if parseErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "from must be YYYY-MM-DD or an ISO-8601 instant")
		}
		fromPtr = &from
	}
	if rawTo := strings.TrimSpace(c.Query("to")); rawTo != "" {
		to, parseErr := parseFilterTime(rawTo, true)
		if parseErr != nil {
			return apierr.New(fiber.StatusBadRequest, apierr.InvalidDate, "to must be YYYY-MM-DD or an ISO-8601 instant")
		}
		toPtr = &to
	}
	limit, offset, err := parseLimitOffset(c)
	if err != nil {
		return err
	}

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
	if err != nil {
		return err
	}
	scopeName := "org"
	if scope.Restrict {
		scopeName = "sites"
	}

	rolesByParty, err := h.Parties.PartyRoles(c.Context(), []uuid.UUID{partyID})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load party roles")
	}
	nature := CurrentAccountNature(rolesByParty[partyID])

	byParty, err := h.Store.ListCurrentAccountMovements(c.Context(), &partyID, scope)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load current account movements")
	}
	restrictCurrentAccountMovements(c, h, byParty[partyID])

	return c.JSON(BuildCurrentAccountStatement(partyID, nature, scopeName, byParty[partyID], fromPtr, toPtr, limit, offset))
}

func matchesCurrentAccountQuery(displayName, query string) bool {
	if query == "" {
		return true
	}
	return strings.Contains(strings.ToLower(displayName), strings.ToLower(query))
}

func (h Handler) listCurrentAccounts(c fiber.Ctx) error {
	page, err := pagination.Parse(c.Query("page"), c.Query("page_size"))
	if err != nil {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidPagination, err.Error())
	}
	directionFilter := strings.TrimSpace(c.Query("direction"))
	if directionFilter != "" &&
		directionFilter != CurrentAccountDirectionBusinessOwes &&
		directionFilter != CurrentAccountDirectionPartyOwes &&
		directionFilter != CurrentAccountDirectionSettled {
		return apierr.New(fiber.StatusBadRequest, apierr.InvalidFilter, "direction must be business_owes, party_owes, or settled")
	}
	query := strings.TrimSpace(c.Query("q"))

	scope, err := siteScopeFor(c.Context(), identity.PermFinanceEntriesRead)
	if err != nil {
		return err
	}
	scopeName := "org"
	if scope.Restrict {
		scopeName = "sites"
	}

	byParty, err := h.Store.ListCurrentAccountMovements(c.Context(), nil, scope)
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load current accounts")
	}

	type rawBalance struct {
		partyID uuid.UUID
		balance int64
		abs     int64
		dir     string
	}
	nonZero := make([]rawBalance, 0, len(byParty))
	for pid, movements := range byParty {
		var bal int64
		for _, m := range movements {
			if signed, ok := CurrentAccountSignedAmount(m.Kind, m.AmountMinor); ok {
				bal += signed
			}
		}
		if bal == 0 {
			continue
		}
		dir := CurrentAccountDirectionForBalance(bal)
		if directionFilter != "" && dir != directionFilter {
			continue
		}
		abs := bal
		if abs < 0 {
			abs = -abs
		}
		nonZero = append(nonZero, rawBalance{
			partyID: pid,
			balance: bal,
			abs:     abs,
			dir:     dir,
		})
	}

	names := make(map[uuid.UUID]string)
	if query != "" && len(nonZero) > 0 {
		if h.Parties != nil {
			allIDs := make([]uuid.UUID, len(nonZero))
			for i, item := range nonZero {
				allIDs[i] = item.partyID
			}
			names, err = h.Parties.PartyNames(c.Context(), allIDs)
			if err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load party names")
			}
		}
		filtered := nonZero[:0]
		for _, item := range nonZero {
			if matchesCurrentAccountQuery(names[item.partyID], query) {
				filtered = append(filtered, item)
			}
		}
		nonZero = filtered
	}

	sort.Slice(nonZero, func(i, j int) bool {
		if nonZero[i].abs != nonZero[j].abs {
			return nonZero[i].abs > nonZero[j].abs
		}
		return nonZero[i].partyID.String() < nonZero[j].partyID.String()
	})

	total := len(nonZero)
	offset := page.Offset()
	var paged []rawBalance
	if offset < total {
		end := offset + page.PageSize
		if end > total {
			end = total
		}
		paged = nonZero[offset:end]
	}

	pagedIDs := make([]uuid.UUID, len(paged))
	for i, item := range paged {
		pagedIDs[i] = item.partyID
	}
	roles := make(map[uuid.UUID][]PartyRole)
	if h.Parties != nil && len(pagedIDs) > 0 {
		if query == "" {
			names, err = h.Parties.PartyNames(c.Context(), pagedIDs)
			if err != nil {
				return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load party names")
			}
		}
		roles, err = h.Parties.PartyRoles(c.Context(), pagedIDs)
		if err != nil {
			return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to load party roles")
		}
	}

	items := make([]CurrentAccountSummary, 0, len(paged))
	for _, row := range paged {
		items = append(items, CurrentAccountSummary{
			PartyID:           row.partyID.String(),
			DisplayName:       names[row.partyID],
			Nature:            CurrentAccountNature(roles[row.partyID]),
			BalanceMinorUnits: strconv.FormatInt(row.balance, 10),
			Direction:         row.dir,
		})
	}

	return c.JSON(CurrentAccountListResponse{
		Items:    items,
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    total,
		Scope:    scopeName,
	})
}

func parseUUIDPtr(raw *string) *uuid.UUID {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil
	}
	id, err := uuid.Parse(strings.TrimSpace(*raw))
	if err != nil || id == uuid.Nil {
		return nil
	}
	return &id
}

func (h Handler) validateOwnerEntryParty(ctx context.Context, nature CategoryNature, personID, counterpartyID *uuid.UUID) error {
	if nature != NatureOwner {
		return nil
	}
	partyID := personID
	if partyID == nil {
		partyID = counterpartyID
	}
	if partyID == nil || h.Parties == nil {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryOwnerPartyRequired, "owner category requires a party with the owner role")
	}
	rolesByParty, err := h.Parties.PartyRoles(ctx, []uuid.UUID{*partyID})
	if err != nil {
		return apierr.New(fiber.StatusInternalServerError, apierr.InternalError, "unable to verify party roles")
	}
	if CurrentAccountNature(rolesByParty[*partyID]) != NatureOwner {
		return apierr.New(fiber.StatusBadRequest, apierr.EntryOwnerPartyRequired, "owner category requires a party with the owner role")
	}
	return nil
}
