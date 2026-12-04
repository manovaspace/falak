package expenses

import (
	"context"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/apierr"
)

// This file is the one place that decides which finance rows People owns. A
// payroll entry is an entry posted by People (source_module = 'people'); a payroll
// payment is one that settles such an entry. Every finance read path that can
// return an entry, a payment, an allocation, a movement or a balance applies
// these rules, so a reader without people.payroll.read cannot isolate one
// employee's pay. The classification of every route is in
// app/payroll_read_paths_integration_test.go.

// payrollRowsHidden reports whether the caller must not see payroll rows.
func payrollRowsHidden(ctx context.Context) bool {
	return !canUnmaskPayrollContext(ctx)
}

// payrollSourceIDs holds the entries and payments that People posted among the
// ids a read path looked at.
type payrollSourceIDs struct {
	entries  map[uuid.UUID]struct{}
	payments map[uuid.UUID]struct{}
}

func (p payrollSourceIDs) hides(entryID, paymentID *uuid.UUID) bool {
	if entryID != nil {
		if _, ok := p.entries[*entryID]; ok {
			return true
		}
	}
	if paymentID != nil {
		if _, ok := p.payments[*paymentID]; ok {
			return true
		}
	}
	return false
}

// loadPayrollSourceIDs reports which of the given entries and payments are payroll.
func (s *PostgresStore) loadPayrollSourceIDs(ctx context.Context, orgID uuid.UUID, entryIDs, paymentIDs []uuid.UUID) (payrollSourceIDs, error) {
	out := payrollSourceIDs{entries: map[uuid.UUID]struct{}{}, payments: map[uuid.UUID]struct{}{}}
	if len(entryIDs) > 0 {
		rows, err := s.db.QueryContext(ctx, `SELECT e.id FROM expenses.expenses e
			WHERE e.org_id = $1 AND `+sqlPayrollRowPredicate("e")+` AND e.id = ANY($2::uuid[])`, orgID, entryIDs)
		if err != nil {
			return out, err
		}
		if err := collectUUIDs(rows, out.entries); err != nil {
			return out, err
		}
	}
	if len(paymentIDs) > 0 {
		rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT pa.payment_id
			FROM expenses.payment_allocations pa
			JOIN expenses.expenses e ON e.org_id = pa.org_id AND e.id = pa.entry_id
			WHERE pa.org_id = $1 AND `+sqlPayrollRowPredicate("e")+` AND pa.payment_id = ANY($2::uuid[])`, orgID, paymentIDs)
		if err != nil {
			return out, err
		}
		if err := collectUUIDs(rows, out.payments); err != nil {
			return out, err
		}
	}
	return out, nil
}

type uuidRows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
}

func collectUUIDs(rows uuidRows, into map[uuid.UUID]struct{}) error {
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return err
		}
		into[id] = struct{}{}
	}
	return rows.Err()
}

// hideCurrentAccountPayroll removes payroll movements from a party's current account.
func (s *PostgresStore) hideCurrentAccountPayroll(ctx context.Context, orgID uuid.UUID, byParty map[uuid.UUID][]CurrentAccountRawMovement) (map[uuid.UUID][]CurrentAccountRawMovement, error) {
	var entryIDs, paymentIDs []uuid.UUID
	for _, movements := range byParty {
		for _, m := range movements {
			if m.EntryID != nil {
				entryIDs = append(entryIDs, *m.EntryID)
			}
			if m.PaymentID != nil {
				paymentIDs = append(paymentIDs, *m.PaymentID)
			}
		}
	}
	src, err := s.loadPayrollSourceIDs(ctx, orgID, entryIDs, paymentIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID][]CurrentAccountRawMovement, len(byParty))
	for partyID, movements := range byParty {
		kept := make([]CurrentAccountRawMovement, 0, len(movements))
		for _, m := range movements {
			if !src.hides(m.EntryID, m.PaymentID) {
				kept = append(kept, m)
			}
		}
		out[partyID] = kept
	}
	return out, nil
}

// sqlPayrollRowPredicate matches the same payroll rule as isPayrollSourceAndExtras /
// mapSignalsPayroll so SQL filters and Go masking treat the exact same rows as payroll.
func sqlPayrollRowPredicate(alias string) string {
	return fmt.Sprintf(`(
		lower(btrim(COALESCE(%s.source_module, ''))) = 'people'
		OR (COALESCE(jsonb_typeof(COALESCE(%s.extras, '{}'::jsonb)->'source_module'), '') = 'string' AND lower(btrim(COALESCE(%s.extras->>'source_module', ''))) = 'people')
		OR COALESCE(COALESCE(%s.extras, '{}'::jsonb)->'is_payroll' = 'true'::jsonb, false)
		OR (COALESCE(%s.extras, '{}'::jsonb) ? 'payroll_run_id' AND %s.extras->'payroll_run_id' IS DISTINCT FROM 'null'::jsonb)
	)`, alias, alias, alias, alias, alias, alias)
}

func sqlNonPayrollRowPredicate(alias string) string {
	return "NOT " + sqlPayrollRowPredicate(alias)
}

// payrollExcludedCondition keeps payroll rows out of a listing for a reader without
// payroll read.
var payrollExcludedCondition = sqlNonPayrollRowPredicate("r")

// listingIsNarrowed reports whether a listing request selects rows by a party,
// a provider or a search term, or orders them by amount. Only those can reveal one
// employee's pay: a reader without payroll read keeps payroll rows out of them.
// Dates, sites, categories, accounts, statuses, types, natures and source modules
// keep the payroll rows, masked, as every other row.
func listingIsNarrowed(c fiber.Ctx) bool {
	if strings.TrimSpace(c.Query("q")) != "" {
		return true
	}
	if amountSorts[strings.TrimSpace(c.Query("sort"))] {
		return true
	}
	for key, value := range c.Queries() {
		if strings.TrimSpace(value) == "" {
			continue
		}
		lower := strings.ToLower(key)
		for _, word := range []string{"party", "person", "counterparty", "provider", "receiver", "payee"} {
			if strings.Contains(lower, word) {
				return true
			}
		}
	}
	return false
}

// amountSorts are the entry orders that rank rows by amount.
var amountSorts = map[string]bool{"amount_desc": true, "amount_asc": true, "remaining_desc": true}

// refusePayrollEntryRead answers 403 when the caller may not read the payroll entry
// behind an attachment or a file. Payroll entries carry no files of their own, but
// the check stays with the entry so a file attached later cannot be read around it.
func refusePayrollEntryRead(c fiber.Ctx, item Entry) error {
	if !isPayrollEntry(item) || canUnmaskPayroll(c) {
		return nil
	}
	return identity.ForbiddenError(c, identity.PermPeoplePayrollRead)
}

// applyPayrollEntryActions clears the actions of a payroll entry and its payments:
// every write on them is refused by the API (the payslip owns them), so none is
// offered to anyone, including readers with payroll read.
func applyPayrollEntryActions(item *Entry) {
	item.AllowedActions = []string{}
	for i := range item.Payments {
		item.Payments[i].AllowedActions = []string{}
	}
}

// applyPayrollExpenseActions is applyPayrollEntryActions for the expenses routes.
func applyPayrollExpenseActions(item *Expense) {
	item.AllowedActions = []string{}
	for i := range item.Payments {
		item.Payments[i].AllowedActions = []string{}
	}
}

// refusePayrollEntryWrite answers 409 for a write on a payroll entry, whatever the
// caller's permissions.
func refusePayrollEntryWrite(item Entry) error {
	if !isPayrollEntry(item) {
		return nil
	}
	return apierr.New(fiber.StatusConflict, apierr.PayrollEntryManaged, ErrPayrollEntryManaged.Error())
}
