package expenses

import (
	"context"
	"math/big"
	"sort"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

const (
	ActionEdit         = "edit"
	ActionVoid         = "void"
	ActionPay          = "pay"
	ActionAttach       = "attach"
	ActionPost         = "post"
	ActionRestore      = "restore"
	ActionAllocate     = "allocate"
	ActionReconcile    = "reconcile"
	ActionDelete       = "delete"
	ActionOverrideRate = "override_rate"
)

var minPaymentMinor = big.NewInt(10)

type periodClosedReader interface {
	IsPeriodClosed(ctx context.Context, at time.Time) (bool, error)
}

type sitePermKey struct {
	perm authorization.Permission
	site string
}

type cachedAmountLimit struct {
	allowed   bool
	unlimited bool
	limit     *big.Int
	err       error
}

type actionEvaluator struct {
	c fiber.Ctx
	h Handler

	sitePermCache           map[sitePermKey]bool
	amountLimitCache        map[sitePermKey]cachedAmountLimit
	contextLimitCache       map[sitePermKey]cachedAmountLimit
	periodClosedCache       map[int64]bool
	shouldPreloadCategories bool
	categoriesLoaded        bool
	categoriesByID          map[string]ExpenseCategory
	organizationOwner       *bool
}

func newActionEvaluator(c fiber.Ctx, h Handler) *actionEvaluator {
	return &actionEvaluator{
		c: c,
		h: h,
	}
}

func canonicalSiteKey(siteID *string) string {
	if siteID == nil {
		return ""
	}
	return strings.TrimSpace(*siteID)
}

func scopesCacheKey(scopes []authorization.Scope) string {
	if len(scopes) == 0 {
		return ""
	}
	if len(scopes) == 1 {
		return scopes[0].Type + ":" + scopes[0].ID
	}
	targets := make([]string, 0, len(scopes))
	for _, s := range scopes {
		targets = append(targets, s.Type+":"+s.ID)
	}
	sort.Strings(targets)
	return strings.Join(targets, ",")
}

// noPermissionChecker reports whether the request carries no permission checker.
// Allowed actions fail closed then: nothing is advertised.
func (e *actionEvaluator) noPermissionChecker() bool {
	return identity.CheckerFromCtx(e.c) == nil
}

// isOrganizationOwner reports the owner role once per request, so a list does not
// re-check it for every row.
func (e *actionEvaluator) isOrganizationOwner() bool {
	if e.organizationOwner == nil {
		owner := identity.IsOrganizationOwner(e.c)
		e.organizationOwner = &owner
	}
	return *e.organizationOwner
}

func (e *actionEvaluator) hasSitePerm(perm authorization.Permission, siteID *string) bool {
	if e.sitePermCache == nil {
		e.sitePermCache = make(map[sitePermKey]bool)
	}
	key := sitePermKey{perm: perm, site: canonicalSiteKey(siteID)}
	if cached, ok := e.sitePermCache[key]; ok {
		return cached
	}
	allowed := hasSitePermission(e.c, siteID, perm)
	e.sitePermCache[key] = allowed
	return allowed
}

func (e *actionEvaluator) hasSiteAnyPerm(siteID *string, perms ...authorization.Permission) bool {
	for _, perm := range perms {
		if e.hasSitePerm(perm, siteID) {
			return true
		}
	}
	return false
}

func (e *actionEvaluator) canAccessRecord(siteID *string, ownerSubject string, fullPerm, ownPerm authorization.Permission) bool {
	if e.hasSitePerm(fullPerm, siteID) {
		return true
	}
	return identity.CheckerFromCtx(e.c) != nil &&
		e.hasSitePerm(ownPerm, siteID) &&
		ownerSubject == identity.Subject(e.c)
}

func (e *actionEvaluator) canAccessDraftRecord(siteID *string, ownerSubject string, fullPerm, ownPerm authorization.Permission) bool {
	if identity.CheckerFromCtx(e.c) != nil {
		return e.canAccessRecord(siteID, ownerSubject, fullPerm, ownPerm)
	}
	return ownerSubject == identity.Subject(e.c) || identity.HasPermission(e.c, fullPerm)
}

func (e *actionEvaluator) canAccessTransferRecord(fromSiteID, toSiteID *string, ownerSubject string, fullPerm, ownPerm authorization.Permission) bool {
	if e.hasSitePerm(fullPerm, fromSiteID) && e.hasSitePerm(fullPerm, toSiteID) {
		return true
	}
	return identity.CheckerFromCtx(e.c) != nil &&
		e.hasSiteAnyPerm(fromSiteID, fullPerm, ownPerm) &&
		e.hasSiteAnyPerm(toSiteID, fullPerm, ownPerm) &&
		ownerSubject == identity.Subject(e.c)
}

func (e *actionEvaluator) maxAmountLimitScopes(perm authorization.Permission, scopes []authorization.Scope) cachedAmountLimit {
	if e.amountLimitCache == nil {
		e.amountLimitCache = make(map[sitePermKey]cachedAmountLimit)
	}
	key := sitePermKey{perm: perm, site: scopesCacheKey(scopes)}
	if cached, ok := e.amountLimitCache[key]; ok {
		return cached
	}
	allowed, unlimited, limit, err := identity.MaxAmountLimitOn(e.c, perm, scopes...)
	res := cachedAmountLimit{allowed: allowed, unlimited: unlimited, limit: limit, err: err}
	e.amountLimitCache[key] = res
	return res
}

func (e *actionEvaluator) contextMaxAmountLimit(perm authorization.Permission, siteID *string) cachedAmountLimit {
	if e.contextLimitCache == nil {
		e.contextLimitCache = make(map[sitePermKey]cachedAmountLimit)
	}
	key := sitePermKey{perm: perm, site: canonicalSiteKey(siteID)}
	if cached, ok := e.contextLimitCache[key]; ok {
		return cached
	}
	allowed, unlimited, limit, err := identity.ContextMaxAmountLimit(e.c.Context(), perm, siteScopesForID(siteID)...)
	res := cachedAmountLimit{allowed: allowed, unlimited: unlimited, limit: limit, err: err}
	e.contextLimitCache[key] = res
	return res
}

func (e *actionEvaluator) entryWriteWithinLimitScopes(scopes []authorization.Scope, ownerSubject string, isCreate bool, minorUnits string) bool {
	if identity.CheckerFromCtx(e.c) == nil {
		return true
	}
	amountBig, ok := new(big.Int).SetString(strings.TrimSpace(minorUnits), 10)
	if !ok {
		return true
	}
	perm := entryWriteLimitPerm(e.c, ownerSubject, isCreate)
	res := e.maxAmountLimitScopes(perm, scopes)
	if res.err != nil || !res.allowed {
		return false
	}
	return res.unlimited || res.limit == nil || amountBig.Cmp(res.limit) <= 0
}

func (e *actionEvaluator) immediatePaymentWithinLimit(siteID *string, minorUnits string) bool {
	if identity.CheckerFromCtx(e.c) == nil {
		return true
	}
	amountBig, ok := new(big.Int).SetString(strings.TrimSpace(minorUnits), 10)
	if !ok {
		return true
	}
	res := e.contextMaxAmountLimit(identity.PermFinancePaymentsRecord, siteID)
	if res.err != nil {
		return false
	}
	if !res.allowed {
		return true
	}
	return res.unlimited || res.limit == nil || amountBig.Cmp(res.limit) <= 0
}

func (e *actionEvaluator) paymentRecordAllowed(siteID *string) bool {
	if !e.hasSitePerm(identity.PermFinancePaymentsRecord, siteID) {
		return false
	}
	if identity.CheckerFromCtx(e.c) == nil {
		return true
	}
	res := e.maxAmountLimitScopes(identity.PermFinancePaymentsRecord, siteScopesForID(siteID))
	if res.err != nil || !res.allowed {
		return false
	}
	if res.unlimited || res.limit == nil {
		return true
	}
	return res.limit.Cmp(minPaymentMinor) >= 0
}

func (e *actionEvaluator) isPeriodClosed(at time.Time) bool {
	if e.h.Store == nil {
		return false
	}
	reader, ok := e.h.Store.(periodClosedReader)
	if !ok {
		return false
	}
	key := at.UTC().UnixNano()
	if e.periodClosedCache == nil {
		e.periodClosedCache = make(map[int64]bool)
	}
	if cached, hit := e.periodClosedCache[key]; hit {
		return cached
	}
	closed, err := reader.IsPeriodClosed(e.c.Context(), at)
	if err != nil {
		closed = false
	}
	e.periodClosedCache[key] = closed
	return closed
}

func (e *actionEvaluator) preloadCategories() {
	if !e.shouldPreloadCategories || e.categoriesLoaded || e.h.Store == nil {
		return
	}
	e.categoriesLoaded = true
	if _, isPG := e.h.Store.(*PostgresStore); !isPG {
		return
	}
	cats, err := e.h.Store.Categories(e.c.Context(), true)
	if err != nil {
		return
	}
	e.categoriesByID = make(map[string]ExpenseCategory, len(cats))
	for _, cat := range cats {
		e.categoriesByID[canonicalUUID(cat.ID)] = cat
	}
}

func (e *actionEvaluator) categoryAllowsAttachment(categoryID *string) bool {
	if categoryID == nil || strings.TrimSpace(*categoryID) == "" || e.h.Store == nil {
		return true
	}
	e.preloadCategories()
	catUUID, err := uuid.Parse(strings.TrimSpace(*categoryID))
	if err != nil {
		return true
	}
	key := catUUID.String()
	if e.categoriesByID != nil {
		if cat, ok := e.categoriesByID[key]; ok {
			return ValidateCategoryCoreFieldsUpdate(cat.FieldToggles, CoreFieldPresence{Attachment: true}, CoreFieldPresence{Attachment: true}) == nil
		}
	}
	cat, err := e.h.Store.Category(e.c.Context(), catUUID)
	if err != nil {
		return true
	}
	if e.categoriesByID == nil {
		e.categoriesByID = make(map[string]ExpenseCategory)
	}
	e.categoriesByID[key] = cat
	return ValidateCategoryCoreFieldsUpdate(cat.FieldToggles, CoreFieldPresence{Attachment: true}, CoreFieldPresence{Attachment: true}) == nil
}

func entrySiteScopes(item Entry) []authorization.Scope {
	return collectSiteScopes(parseUUIDPtr(item.SiteID), item.Allocations, item.Lines)
}

func entryCanEdit(e *actionEvaluator, item Entry) bool {
	if item.RecordStatus == "void" || e.isPeriodClosed(item.OccurredAt) {
		return false
	}
	if item.Type == EntryTypeTransfer {
		return e.canAccessTransferRecord(item.fromAccountSiteID, item.toAccountSiteID, item.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn) &&
			e.hasSitePerm(identity.PermFinanceTransfersRecord, item.fromAccountSiteID) &&
			e.hasSitePerm(identity.PermFinanceTransfersRecord, item.toAccountSiteID)
	}
	if !e.canAccessRecord(item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn) {
		return false
	}
	return e.entryWriteWithinLimitScopes(entrySiteScopes(item), item.UploaderSubject, false, item.AmountMinorUnits)
}

func entryCanVoid(e *actionEvaluator, item Entry) bool {
	if item.RecordStatus == "void" || isPositiveMinor(item.AmountPaidUnits) || e.isPeriodClosed(item.OccurredAt) {
		return false
	}
	if item.Type == EntryTypeTransfer {
		return e.hasSitePerm(identity.PermFinanceEntriesVoid, item.fromAccountSiteID) &&
			e.hasSitePerm(identity.PermFinanceEntriesVoid, item.toAccountSiteID) &&
			e.hasSitePerm(identity.PermFinanceTransfersRecord, item.fromAccountSiteID) &&
			e.hasSitePerm(identity.PermFinanceTransfersRecord, item.toAccountSiteID)
	}
	return e.hasSitePerm(identity.PermFinanceEntriesVoid, item.SiteID)
}

func entryCanPay(e *actionEvaluator, item Entry) bool {
	if item.RecordStatus == "void" {
		return false
	}
	if item.Type != EntryTypeOut && item.Type != EntryTypeIn {
		return false
	}
	if !isPositiveMinor(item.AmountRemainingUnits) {
		return false
	}
	return e.paymentRecordAllowed(item.SiteID)
}

func entryCanAttach(e *actionEvaluator, item Entry) bool {
	if item.RecordStatus == "void" || item.AttachmentCount >= MaxAttachmentsPerOwner {
		return false
	}
	var access bool
	if item.Type == EntryTypeTransfer {
		access = e.canAccessTransferRecord(item.fromAccountSiteID, item.toAccountSiteID, item.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
	} else {
		access = e.canAccessRecord(item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
	}
	if !access {
		return false
	}
	return e.categoryAllowsAttachment(item.CategoryID)
}

func entryCanRestore(e *actionEvaluator, item Entry) bool {
	if item.RecordStatus == "void" || e.isPeriodClosed(item.OccurredAt) {
		return false
	}
	if item.Type == EntryTypeTransfer {
		return e.hasSitePerm(identity.PermFinanceHistoryRestore, item.fromAccountSiteID) &&
			e.hasSitePerm(identity.PermFinanceHistoryRestore, item.toAccountSiteID)
	}
	if item.Type != EntryTypeOut && item.Type != EntryTypeIn {
		return false
	}
	return e.hasSitePerm(identity.PermFinanceHistoryRestore, item.SiteID)
}

func entryCanOverrideRate(e *actionEvaluator, item Entry) bool {
	if item.RecordStatus == "void" {
		return false
	}
	for _, siteID := range entryOverrideSites(item) {
		if !e.hasSitePerm(identity.PermFinanceRatesOverride, siteID) {
			return false
		}
	}
	return true
}

func computeEntryAllowedActionsWithEval(e *actionEvaluator, item Entry) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if item.RecordStatus == "void" {
		return actions
	}
	if entryCanEdit(e, item) {
		actions = append(actions, ActionEdit)
	}
	if entryCanVoid(e, item) {
		actions = append(actions, ActionVoid)
	}
	if entryCanPay(e, item) {
		actions = append(actions, ActionPay)
	}
	if entryCanAttach(e, item) {
		actions = append(actions, ActionAttach)
	}
	if entryCanRestore(e, item) {
		actions = append(actions, ActionRestore)
	}
	if entryCanOverrideRate(e, item) {
		actions = append(actions, ActionOverrideRate)
	}
	return actions
}

// ComputeEntryAllowedActions returns the server-computed permitted actions for one entry.
func (h Handler) ComputeEntryAllowedActions(c fiber.Ctx, item Entry) []string {
	return computeEntryAllowedActionsWithEval(newActionEvaluator(c, h), item)
}

func (h Handler) populateEntryAllowedActions(c fiber.Ctx, item Entry) Entry {
	eval := newActionEvaluator(c, h)
	item.AllowedActions = computeEntryAllowedActionsWithEval(eval, item)
	for i := range item.Payments {
		item.Payments[i].AllowedActions = computeEntryPaymentAllowedActionsWithEval(eval, item.SiteID, item.RecordStatus, item.Payments[i])
	}
	if isPayrollEntry(item) {
		applyPayrollEntryActions(&item)
	}
	return item
}

func (h Handler) populateEntriesAllowedActions(c fiber.Ctx, items []Entry) []Entry {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	eval.shouldPreloadCategories = true
	for i := range items {
		items[i].AllowedActions = computeEntryAllowedActionsWithEval(eval, items[i])
		for j := range items[i].Payments {
			items[i].Payments[j].AllowedActions = computeEntryPaymentAllowedActionsWithEval(eval, items[i].SiteID, items[i].RecordStatus, items[i].Payments[j])
		}
	}
	for i := range items {
		if isPayrollEntry(items[i]) {
			applyPayrollEntryActions(&items[i])
		}
	}
	return items
}

func computeExpenseAllowedActionsWithEval(e *actionEvaluator, item Expense) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if item.RecordStatus == "void" {
		return actions
	}
	canWrite := e.canAccessRecord(item.SiteID, item.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
	periodClosed := e.isPeriodClosed(item.PurchaseAt)
	if canWrite && !periodClosed {
		scopes := collectSiteScopes(parseUUIDPtr(item.SiteID), nil, item.Lines)
		if e.entryWriteWithinLimitScopes(scopes, item.UploaderSubject, false, item.AmountMinorUnits) {
			actions = append(actions, ActionEdit)
		}
	}
	if !isPositiveMinor(item.PaidMinorUnits) && !periodClosed && e.hasSitePerm(identity.PermFinanceEntriesVoid, item.SiteID) {
		actions = append(actions, ActionVoid)
	}
	if isPositiveMinor(item.RemainingMinorUnits) && e.paymentRecordAllowed(item.SiteID) {
		actions = append(actions, ActionPay)
	}
	if canWrite && item.AttachmentCount < MaxAttachmentsPerOwner {
		var catPtr *string
		if strings.TrimSpace(item.CategoryID) != "" {
			catID := item.CategoryID
			catPtr = &catID
		}
		if e.categoryAllowsAttachment(catPtr) {
			actions = append(actions, ActionAttach)
		}
	}
	if !periodClosed && e.hasSitePerm(identity.PermFinanceHistoryRestore, item.SiteID) {
		actions = append(actions, ActionRestore)
	}
	return actions
}

// ComputeExpenseAllowedActions returns the server-computed permitted actions for one expense.
func (h Handler) ComputeExpenseAllowedActions(c fiber.Ctx, item Expense) []string {
	return computeExpenseAllowedActionsWithEval(newActionEvaluator(c, h), item)
}

func (h Handler) populateExpenseAllowedActions(c fiber.Ctx, item Expense) Expense {
	eval := newActionEvaluator(c, h)
	item.AllowedActions = computeExpenseAllowedActionsWithEval(eval, item)
	for i := range item.Payments {
		item.Payments[i].AllowedActions = computePaymentAllowedActionsWithEval(eval, item.SiteID, item.RecordStatus, item.Payments[i])
	}
	if isPayrollExpense(item) {
		applyPayrollExpenseActions(&item)
	}
	return item
}

func (h Handler) populateExpensesAllowedActions(c fiber.Ctx, items []Expense) []Expense {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	eval.shouldPreloadCategories = true
	for i := range items {
		items[i].AllowedActions = computeExpenseAllowedActionsWithEval(eval, items[i])
		for j := range items[i].Payments {
			items[i].Payments[j].AllowedActions = computePaymentAllowedActionsWithEval(eval, items[i].SiteID, items[i].RecordStatus, items[i].Payments[j])
		}
	}
	for i := range items {
		if isPayrollExpense(items[i]) {
			applyPayrollExpenseActions(&items[i])
		}
	}
	return items
}

func computeDraftAllowedActionsWithEval(e *actionEvaluator, draft ExpenseDraft) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	canWrite := e.canAccessDraftRecord(draft.SiteID, draft.UploaderSubject, identity.PermFinanceEntriesWrite, identity.PermFinanceEntriesWriteOwn)
	if !canWrite {
		return actions
	}
	// An asset-sale draft is edited and attached to by no route (PUT and the
	// attachment routes answer 404); it can only be posted or deleted.
	if draft.Type != EntryTypeIn {
		actions = append(actions, ActionEdit)
		if draft.AttachmentCount < MaxAttachmentsPerOwner && e.categoryAllowsAttachment(draft.CategoryID) {
			actions = append(actions, ActionAttach)
		}
	}
	if draftCanPost(e, draft) {
		actions = append(actions, ActionPost)
	}
	actions = append(actions, ActionDelete)
	return actions
}

func draftCanPost(e *actionEvaluator, draft ExpenseDraft) bool {
	purchaseAt := time.Now().UTC()
	if draft.PurchaseAt != nil {
		purchaseAt = draft.PurchaseAt.UTC()
	}
	if e.isPeriodClosed(purchaseAt) {
		return false
	}
	if draft.AmountMinorUnits != nil && strings.TrimSpace(*draft.AmountMinorUnits) != "" {
		if !e.entryWriteWithinLimitScopes(siteScopesForID(draft.SiteID), draft.UploaderSubject, false, *draft.AmountMinorUnits) {
			return false
		}
	}
	if draft.PaidAmount != nil && strings.TrimSpace(*draft.PaidAmount) != "" && !isZeroAmount(strings.TrimSpace(*draft.PaidAmount)) {
		if paidMinor, err := toMinorUnits(strings.TrimSpace(*draft.PaidAmount)); err == nil {
			if !e.immediatePaymentWithinLimit(draft.SiteID, paidMinor) {
				return false
			}
		}
	}
	return true
}

// ComputeDraftAllowedActions returns the server-computed permitted actions for one expense draft.
func (h Handler) ComputeDraftAllowedActions(c fiber.Ctx, draft ExpenseDraft) []string {
	return computeDraftAllowedActionsWithEval(newActionEvaluator(c, h), draft)
}

func (h Handler) populateDraftAllowedActions(c fiber.Ctx, draft ExpenseDraft) ExpenseDraft {
	draft.AllowedActions = computeDraftAllowedActionsWithEval(newActionEvaluator(c, h), draft)
	return draft
}

func (h Handler) populateDraftsAllowedActions(c fiber.Ctx, items []ExpenseDraft) []ExpenseDraft {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	eval.shouldPreloadCategories = true
	for i := range items {
		items[i].AllowedActions = computeDraftAllowedActionsWithEval(eval, items[i])
	}
	return items
}

func financePaymentCanVoid(e *actionEvaluator, item FinancePayment) bool {
	if item.VoidedAt != nil || e.isPeriodClosed(item.PaidAt) {
		return false
	}
	if !e.hasSitePerm(identity.PermFinancePaymentsVoid, item.SiteID) {
		return false
	}
	for _, alloc := range item.Allocations {
		if !e.hasSitePerm(identity.PermFinancePaymentsVoid, alloc.entrySiteID) {
			return false
		}
	}
	return true
}

func computeFinancePaymentAllowedActionsWithEval(e *actionEvaluator, item FinancePayment) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if item.PayrollSourced {
		// The payslip owns a payroll payment: void and allocate are refused.
		return actions
	}
	if item.VoidedAt != nil {
		return actions
	}
	if isPositiveMinor(item.UnallocatedMinorUnits) && e.paymentRecordAllowed(item.SiteID) {
		actions = append(actions, ActionAllocate)
	}
	if financePaymentCanVoid(e, item) {
		actions = append(actions, ActionVoid)
	}
	return actions
}

// ComputeFinancePaymentAllowedActions returns the server-computed permitted actions for one payment.
func (h Handler) ComputeFinancePaymentAllowedActions(c fiber.Ctx, item FinancePayment) []string {
	return computeFinancePaymentAllowedActionsWithEval(newActionEvaluator(c, h), item)
}

// entryReadableByEval reports whether the caller may read one entry: full read
// on the entry's site, or read.own on that site when the caller uploaded it.
// It mirrors requireSiteEntryAccess as a boolean.
func entryReadableByEval(e *actionEvaluator, siteID *string, ownerSubject string) bool {
	if e.hasSitePerm(identity.PermFinanceEntriesRead, siteID) {
		return true
	}
	return identity.CheckerFromCtx(e.c) != nil && e.hasSitePerm(identity.PermFinanceEntriesReadOwn, siteID) && ownerSubject == identity.Subject(e.c)
}

// restrictFinancePaymentAllocations hides the entry details of every allocation
// whose entry the caller cannot read. The row, its id, entry_id and amount stay,
// so the payment's totals still add up. An allocation that was not hydrated
// with its entry's site is treated as unreadable.
func restrictFinancePaymentAllocations(e *actionEvaluator, item FinancePayment) FinancePayment {
	for i := range item.Allocations {
		alloc := &item.Allocations[i]
		if alloc.entrySiteLoaded && entryReadableByEval(e, alloc.entrySiteID, alloc.entryOwnerSubject) {
			alloc.Restricted = false
			continue
		}
		alloc.Restricted = true
		alloc.EntryType = ""
		alloc.EntryTitle = nil
		alloc.CategoryID = nil
		alloc.CategoryNameFA = nil
		alloc.CategoryNameEN = nil
		alloc.EntryTotalMinorUnits = ""
	}
	return item
}

// populateFinancePaymentAllowedActions is the single response path for one
// finance payment: it restricts allocations the caller cannot read, then
// computes the allowed actions.
func (h Handler) populateFinancePaymentAllowedActions(c fiber.Ctx, item FinancePayment) FinancePayment {
	eval := newActionEvaluator(c, h)
	item = restrictFinancePaymentAllocations(eval, item)
	item.AllowedActions = computeFinancePaymentAllowedActionsWithEval(eval, item)
	return item
}

// populateFinancePaymentsAllowedActions is the list counterpart of
// populateFinancePaymentAllowedActions.
func (h Handler) populateFinancePaymentsAllowedActions(c fiber.Ctx, items []FinancePayment) []FinancePayment {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	for i := range items {
		items[i] = restrictFinancePaymentAllocations(eval, items[i])
		items[i].AllowedActions = computeFinancePaymentAllowedActionsWithEval(eval, items[i])
	}
	return items
}

func computePaymentAllowedActionsWithEval(e *actionEvaluator, parentSiteID *string, parentStatus string, item Payment) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if item.VoidedAt != nil || parentStatus == "void" || e.isPeriodClosed(item.PaidAt) {
		return actions
	}
	if !e.hasSitePerm(identity.PermFinancePaymentsVoid, parentSiteID) {
		return actions
	}
	if !sameOptionalUUID(item.SiteID, parentSiteID) && !e.hasSitePerm(identity.PermFinancePaymentsVoid, item.SiteID) {
		return actions
	}
	return append(actions, ActionVoid)
}

func (h Handler) populatePaymentAllowedActions(c fiber.Ctx, parentSiteID *string, parentStatus string, item Payment) Payment {
	item.AllowedActions = computePaymentAllowedActionsWithEval(newActionEvaluator(c, h), parentSiteID, parentStatus, item)
	return item
}

func computeEntryPaymentAllowedActionsWithEval(e *actionEvaluator, entrySiteID *string, entryStatus string, item EntryPayment) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if item.VoidedAt != nil || entryStatus == "void" || e.isPeriodClosed(item.PaidAt) {
		return actions
	}
	if !e.hasSitePerm(identity.PermFinancePaymentsVoid, entrySiteID) {
		return actions
	}
	if !sameOptionalUUID(item.siteID, entrySiteID) && !e.hasSitePerm(identity.PermFinancePaymentsVoid, item.siteID) {
		return actions
	}
	return append(actions, ActionVoid)
}

func computeMoneyAccountAllowedActionsWithEval(e *actionEvaluator, acc MoneyAccount) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if e.hasSitePerm(identity.PermFinanceAccountsManage, acc.SiteID) {
		actions = append(actions, ActionEdit)
	}
	if !acc.IsTipBox && e.hasSitePerm(identity.PermFinanceAccountsReconcile, acc.SiteID) {
		actions = append(actions, ActionReconcile)
	}
	return actions
}

// ComputeMoneyAccountAllowedActions returns the server-computed permitted actions for one money account.
func (h Handler) ComputeMoneyAccountAllowedActions(c fiber.Ctx, acc MoneyAccount) []string {
	return computeMoneyAccountAllowedActionsWithEval(newActionEvaluator(c, h), acc)
}

func (h Handler) populateMoneyAccountAllowedActions(c fiber.Ctx, acc MoneyAccount) MoneyAccount {
	acc.AllowedActions = computeMoneyAccountAllowedActionsWithEval(newActionEvaluator(c, h), acc)
	return acc
}

func (h Handler) populateMoneyAccountsAllowedActions(c fiber.Ctx, items []MoneyAccount) []MoneyAccount {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	for i := range items {
		items[i].AllowedActions = computeMoneyAccountAllowedActionsWithEval(eval, items[i])
	}
	return items
}

// Shared guard helpers used by both route handlers and allowed_actions so they stay aligned.

func entryWriteLimitPerm(c fiber.Ctx, ownerSubject string, isCreate bool) authorization.Permission {
	if isCreate || (ownerSubject != "" && ownerSubject == identity.Subject(c)) {
		// PermFinanceEntriesWrite implies PermFinanceEntriesWriteOwn, so checking
		// WriteOwn resolves the maximum limit across both Write and WriteOwn grants.
		return identity.PermFinanceEntriesWriteOwn
	}
	return identity.PermFinanceEntriesWrite
}

func requireVoidEntryPermissions(c fiber.Ctx, item Entry) error {
	if item.Type == EntryTypeTransfer {
		for _, pair := range []struct {
			site *string
			perm authorization.Permission
		}{
			{item.fromAccountSiteID, identity.PermFinanceEntriesVoid},
			{item.toAccountSiteID, identity.PermFinanceEntriesVoid},
			{item.fromAccountSiteID, identity.PermFinanceTransfersRecord},
			{item.toAccountSiteID, identity.PermFinanceTransfersRecord},
		} {
			if err := requireSitePermission(c, pair.site, pair.perm); err != nil {
				return err
			}
		}
		return nil
	}
	return requireSitePermission(c, item.SiteID, identity.PermFinanceEntriesVoid)
}

func requireOverrideEntryRatePermissions(c fiber.Ctx, item Entry) error {
	for _, siteID := range entryOverrideSites(item) {
		if err := requireSitePermission(c, siteID, identity.PermFinanceRatesOverride); err != nil {
			return err
		}
	}
	return nil
}

func requireVoidFinancePaymentPermissions(c fiber.Ctx, h Handler, existing FinancePayment) error {
	if err := requireSitePermission(c, existing.SiteID, identity.PermFinancePaymentsVoid); err != nil {
		return err
	}
	if len(existing.Allocations) == 0 {
		return nil
	}
	var missingSiteIDs []uuid.UUID
	for _, alloc := range existing.Allocations {
		if alloc.entrySiteLoaded {
			if err := requireSitePermission(c, alloc.entrySiteID, identity.PermFinancePaymentsVoid); err != nil {
				return err
			}
			continue
		}
		if id, err := uuid.Parse(alloc.EntryID); err == nil {
			missingSiteIDs = append(missingSiteIDs, id)
		}
	}
	if len(missingSiteIDs) > 0 {
		return h.requireEntrySitesPermission(c, missingSiteIDs, identity.PermFinancePaymentsVoid)
	}
	return nil
}

// computeChequeAllowedActionsWithEval lists the cheque transitions the state
// machine allows from the cheque's status and direction, and that the caller may
// run on the cheque's site. Each action is named after its transition kind. The
// owner-only reverse bounce is listed only for the organization owner.
func computeChequeAllowedActionsWithEval(e *actionEvaluator, item Cheque) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if item.Purpose != ChequePurposePayment || !ValidChequeDirection(item.Direction) {
		return actions
	}
	for _, kind := range chequeTransitionKindsFrom(item.Direction, item.Status) {
		perm, ok := TransitionRequiredPermission(kind)
		if !ok || !e.hasSitePerm(perm, item.SiteID) {
			continue
		}
		actions = append(actions, string(kind))
	}
	if ChequeReverseBounceAllowed(item.Direction, item.Status) &&
		e.hasSitePerm(identity.PermFinanceChequesSettle, item.SiteID) &&
		e.isOrganizationOwner() {
		actions = append(actions, string(ChequeEventReverseBounce))
	}
	return actions
}

func (h Handler) populateChequeAllowedActions(c fiber.Ctx, item Cheque) Cheque {
	item.AllowedActions = computeChequeAllowedActionsWithEval(newActionEvaluator(c, h), item)
	return item
}

func (h Handler) populateChequesAllowedActions(c fiber.Ctx, items []Cheque) []Cheque {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	for i := range items {
		items[i].AllowedActions = computeChequeAllowedActionsWithEval(eval, items[i])
	}
	return items
}

// computeGuaranteeAllowedActionsWithEval lists the guarantee transitions (return,
// enforce) the state machine allows from the guarantee's status, when the caller
// may manage guarantees on the guarantee's site.
func computeGuaranteeAllowedActionsWithEval(e *actionEvaluator, item Guarantee) []string {
	if e.noPermissionChecker() {
		return []string{}
	}
	actions := []string{}
	if !e.hasSitePerm(identity.PermFinanceGuaranteesManage, item.SiteID) {
		return actions
	}
	for _, kind := range []ChequeEventKind{ChequeEventReturn, ChequeEventEnforce} {
		if _, err := ApplyGuaranteeTransition(GuaranteeTransitionSpecInput{FromStatus: item.Status, Kind: kind}); err == nil {
			actions = append(actions, string(kind))
		}
	}
	return actions
}

func (h Handler) populateGuaranteeAllowedActions(c fiber.Ctx, item Guarantee) Guarantee {
	item.AllowedActions = computeGuaranteeAllowedActionsWithEval(newActionEvaluator(c, h), item)
	return item
}

func (h Handler) populateGuaranteesAllowedActions(c fiber.Ctx, items []Guarantee) []Guarantee {
	if len(items) == 0 {
		return items
	}
	eval := newActionEvaluator(c, h)
	for i := range items {
		items[i].AllowedActions = computeGuaranteeAllowedActionsWithEval(eval, items[i])
	}
	return items
}
