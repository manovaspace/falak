package expenses

import (
	"context"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

func canUnmaskPayrollContext(ctx context.Context) bool {
	hasPayroll, err := identity.ContextHasPermission(ctx, identity.PermPeoplePayrollRead)
	return err == nil && hasPayroll
}

func isPayrollSourceAndExtras(sourceModule string, extras map[string]any) bool {
	return strings.EqualFold(strings.TrimSpace(sourceModule), "people") || mapSignalsPayroll(extras)
}

func maskLinesForCaller(lines []ExpenseLine, rules map[string]revisions.MaskMode, redactPayroll bool) []ExpenseLine {
	if len(lines) == 0 {
		return lines
	}
	out := make([]ExpenseLine, len(lines))
	copy(out, lines)
	for i := range out {
		if out[i].Extras != nil {
			out[i].Extras = revisions.MaskMap(out[i].Extras, rules)
		}
		if redactPayroll {
			out[i].Description = revisions.RedactedPlaceholder
			out[i].Quantity = 0
			out[i].UnitPrice = 0
			out[i].TotalPrice = 0
		}
	}
	return out
}

func maskValuationsForPayroll(vals []Valuation) []Valuation {
	if len(vals) == 0 {
		return vals
	}
	out := make([]Valuation, len(vals))
	copy(out, vals)
	redacted := revisions.RedactedPlaceholder
	for i := range out {
		if out[i].EquivalentAmount != nil {
			out[i].EquivalentAmount = &redacted
		}
	}
	return out
}

// maskValuationHistoryForPayroll hides the equivalent amounts of a payroll entry's
// valuation history for a caller without payroll read.
func maskValuationHistoryForPayroll(items []ValuationHistoryItem) []ValuationHistoryItem {
	if len(items) == 0 {
		return items
	}
	out := make([]ValuationHistoryItem, len(items))
	copy(out, items)
	redacted := revisions.RedactedPlaceholder
	for i := range out {
		if out[i].EquivalentAmount != nil {
			out[i].EquivalentAmount = &redacted
		}
		out[i].OverrideReason = nil
	}
	return out
}

func maskExpenseForCaller(ctx context.Context, item Expense) Expense {
	payroll := isPayrollExpense(item)
	rules := maskRulesForCaller(ctx, payroll)
	if len(rules) == 0 {
		return item
	}
	redactPayroll := payroll && !canUnmaskPayroll(ctx)
	if item.Extras != nil {
		item.Extras = revisions.MaskMap(item.Extras, rules)
	}
	item.Lines = maskLinesForCaller(item.Lines, rules, redactPayroll)
	if !redactPayroll {
		return item
	}
	redacted := revisions.RedactedPlaceholder
	if item.Title != nil {
		item.Title = &redacted
	}
	if item.Notes != nil {
		item.Notes = &redacted
	}
	if item.Quantity != nil {
		item.Quantity = &redacted
	}
	item.EnteredAmount = redacted
	item.AmountMinorUnits = redacted
	item.PaidEnteredAmount = redacted
	item.PaidMinorUnits = redacted
	item.RemainingEnteredAmount = redacted
	item.RemainingMinorUnits = redacted
	item.Valuations = maskValuationsForPayroll(item.Valuations)
	if len(item.Payments) > 0 {
		payments := make([]Payment, len(item.Payments))
		copy(payments, item.Payments)
		for i := range payments {
			payments[i].EnteredAmount = redacted
			payments[i].AmountMinorUnits = redacted
			if payments[i].Note != nil {
				payments[i].Note = &redacted
			}
		}
		item.Payments = payments
	}
	return item
}

func maskExpensesForCaller(ctx context.Context, items []Expense) []Expense {
	if len(items) == 0 {
		return items
	}
	out := make([]Expense, len(items))
	for i, item := range items {
		out[i] = maskExpenseForCaller(ctx, item)
	}
	return out
}

func maskEntryForCaller(ctx context.Context, item Entry) Entry {
	srcMod := ""
	if item.SourceModule != nil {
		srcMod = *item.SourceModule
	}
	payroll := isPayrollSourceAndExtras(srcMod, item.Extras)
	rules := maskRulesForCaller(ctx, payroll)
	if len(rules) == 0 {
		return item
	}
	redactPayroll := payroll && !canUnmaskPayroll(ctx)
	if item.Extras != nil {
		item.Extras = revisions.MaskMap(item.Extras, rules)
	}
	item.Lines = maskLinesForCaller(item.Lines, rules, redactPayroll)
	if !redactPayroll {
		return item
	}
	redacted := revisions.RedactedPlaceholder
	if item.Title != nil {
		item.Title = &redacted
	}
	if item.Notes != nil {
		item.Notes = &redacted
	}
	if item.Quantity != nil {
		item.Quantity = &redacted
	}
	if item.PersonPartyID != nil {
		item.PersonPartyID = &redacted
	}
	if item.PersonName != nil {
		item.PersonName = &redacted
	}
	// The counterparty of a payroll entry is the employee: hide it with the person.
	if item.CounterpartyPartyID != nil {
		item.CounterpartyPartyID = &redacted
	}
	if item.CounterpartyName != nil {
		item.CounterpartyName = &redacted
	}
	item.EnteredAmount = redacted
	item.AmountMinorUnits = redacted
	item.AmountRemainingUnits = redacted
	item.AmountPaidUnits = redacted
	item.Valuations = maskValuationsForPayroll(item.Valuations)
	if len(item.Payments) > 0 {
		payments := make([]EntryPayment, len(item.Payments))
		copy(payments, item.Payments)
		for i := range payments {
			payments[i].EnteredAmount = redacted
			payments[i].AllocatedMinorUnits = redacted
			payments[i].PaymentTotalMinorUnits = redacted
			if payments[i].Note != nil {
				payments[i].Note = &redacted
			}
		}
		item.Payments = payments
	}
	return item
}

// maskFinancePaymentForCaller hides the amounts, the counterparty and the notes of
// a payment that settles a payroll entry, for a reader without payroll read.
// Allocation amounts and the entry titles of that payment are hidden too.
func maskFinancePaymentForCaller(ctx context.Context, item FinancePayment) FinancePayment {
	if !item.PayrollSourced || canUnmaskPayroll(ctx) {
		return item
	}
	redacted := revisions.RedactedPlaceholder
	item.EnteredAmount = redacted
	item.AmountMinorUnits = redacted
	item.AllocatedMinorUnits = redacted
	item.UnallocatedMinorUnits = redacted
	if item.CounterpartyPartyID != nil {
		item.CounterpartyPartyID = &redacted
	}
	if item.CounterpartyName != nil {
		item.CounterpartyName = &redacted
	}
	if item.Reference != nil {
		item.Reference = &redacted
	}
	if item.Note != nil {
		item.Note = &redacted
	}
	if len(item.Allocations) > 0 {
		allocations := make([]PaymentAllocationDetail, len(item.Allocations))
		copy(allocations, item.Allocations)
		for i := range allocations {
			allocations[i].AmountMinorUnits = redacted
			allocations[i].EntryTotalMinorUnits = redacted
			if allocations[i].EntryTitle != nil {
				allocations[i].EntryTitle = &redacted
			}
		}
		item.Allocations = allocations
	}
	item.Valuations = maskValuationsForPayroll(item.Valuations)
	return item
}

func maskEntriesForCaller(ctx context.Context, items []Entry) []Entry {
	if len(items) == 0 {
		return items
	}
	out := make([]Entry, len(items))
	for i, item := range items {
		out[i] = maskEntryForCaller(ctx, item)
	}
	return out
}

func maskDraftForCaller(ctx context.Context, item ExpenseDraft) ExpenseDraft {
	payroll := isPayrollSourceAndExtras(item.sourceModule, item.Extras)
	rules := maskRulesForCaller(ctx, payroll)
	if len(rules) == 0 {
		return item
	}
	redactPayroll := payroll && !canUnmaskPayroll(ctx)
	if item.Extras != nil {
		item.Extras = revisions.MaskMap(item.Extras, rules)
	}
	item.Lines = maskLinesForCaller(item.Lines, rules, redactPayroll)
	if !redactPayroll {
		return item
	}
	redacted := revisions.RedactedPlaceholder
	if item.Title != nil {
		item.Title = &redacted
	}
	if item.Notes != nil {
		item.Notes = &redacted
	}
	if item.Quantity != nil {
		item.Quantity = &redacted
	}
	if item.EnteredAmount != nil {
		item.EnteredAmount = &redacted
	}
	if item.AmountMinorUnits != nil {
		item.AmountMinorUnits = &redacted
	}
	if item.PaidAmount != nil {
		item.PaidAmount = &redacted
	}
	return item
}

func maskDraftsForCaller(ctx context.Context, items []ExpenseDraft) []ExpenseDraft {
	if len(items) == 0 {
		return items
	}
	out := make([]ExpenseDraft, len(items))
	for i, item := range items {
		out[i] = maskDraftForCaller(ctx, item)
	}
	return out
}
