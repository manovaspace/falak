package mcp

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/modules/expenses"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

func runCashPosition(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	at, ref := normalizeDateArg(args, "at")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	unit := normalizeUnit(strArg(args, "unit"))
	q := url.Values{}
	q.Set("unit", unit)
	setIfNonEmpty(q, "at", at)
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/reports/cash?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("cash_position", dec, body, unit)
	attachJalaliMeta(&env, "", "", at, "")
	return env, nil, countRows(body), nil
}

func runListMoneyAccounts(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "account_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/money-accounts/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("list_money_accounts", dec, body, ""), nil, 1, nil
	}
	q := url.Values{}
	setIfNonEmpty(q, "kind", strArg(args, "kind"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	setIfNonEmpty(q, "q", strArg(args, "q"))
	if inc, ok := boolArg(args, "include_inactive"); ok && inc {
		q.Set("include_inactive", "true")
	}
	page, pageSize := clampPage(args)
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/money-accounts?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("list_money_accounts", dec, body, ""), nil, countRows(body), nil
}

func runUnpaidPurchases(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	from, ref := normalizeDateArg(args, "from")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	to, ref := normalizeDateArg(args, "to")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	page, pageSize := clampPage(args)
	buildQuery := func(status string) string {
		q := url.Values{}
		q.Set("type", "out")
		q.Set("payment_status", status)
		setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
		setIfNonEmpty(q, "counterparty_party_id", strArg(args, "counterparty_party_id"))
		setIfNonEmpty(q, "from", from)
		setIfNonEmpty(q, "to", to)
		setIfNonEmpty(q, "q", strArg(args, "q"))
		q.Set("page", strconv.Itoa(page))
		q.Set("page_size", strconv.Itoa(pageSize))
		return "/api/v1/entries?" + q.Encode()
	}
	if status := strArg(args, "payment_status"); status != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, buildQuery(status))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		env := baseEnvelope("unpaid_purchases", dec, body, "")
		attachJalaliMeta(&env, from, to, "", "")
		return env, nil, countRows(body), nil
	}

	var combined []any
	seen := make(map[string]struct{})
	for _, st := range []string{"overdue", "unpaid", "partial"} {
		_, body, refusal, err := d.GetJSON(ctx, caller, buildQuery(st))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		if m, ok := body.(map[string]any); ok {
			if items, ok := m["items"].([]any); ok {
				for _, it := range items {
					if obj, ok := it.(map[string]any); ok {
						id, _ := obj["id"].(string)
						if id != "" {
							if _, dup := seen[id]; dup {
								continue
							}
							seen[id] = struct{}{}
						}
					}
					if len(combined) < pageSize {
						combined = append(combined, it)
					}
				}
			}
		}
	}
	if combined == nil {
		combined = []any{}
	}
	data := map[string]any{"items": combined, "page": page, "page_size": pageSize}
	env := baseEnvelope("unpaid_purchases", dec, data, "")
	attachJalaliMeta(&env, from, to, "", "")
	return env, nil, len(combined), nil
}

func runSearchEntries(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "entry_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/entries/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("search_entries", dec, body, ""), nil, 1, nil
	}
	from, ref := normalizeDateArg(args, "from")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	to, ref := normalizeDateArg(args, "to")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "type", strArg(args, "type"))
	setIfNonEmpty(q, "payment_status", strArg(args, "payment_status"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	setIfNonEmpty(q, "counterparty_party_id", strArg(args, "counterparty_party_id"))
	setIfNonEmpty(q, "category_id", strArg(args, "category_id"))
	setIfNonEmpty(q, "from", from)
	setIfNonEmpty(q, "to", to)
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/entries?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("search_entries", dec, body, "")
	attachJalaliMeta(&env, from, to, "", "")
	return env, nil, countRows(body), nil
}

func runSupplierBalances(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if partyID := strArg(args, "party_id"); partyID != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/current-accounts/"+url.PathEscape(partyID))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("supplier_balances", dec, body, ""), nil, 1, nil
	}
	mode := strArg(args, "mode")
	if dec.GrantedPermission == identity.PermFinanceEntriesReadOwn || mode == "party_balances" {
		q := url.Values{}
		setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
		path := "/api/v1/expenses/party-balances"
		if enc := q.Encode(); enc != "" {
			path += "?" + enc
		}
		_, body, refusal, err := d.GetJSON(ctx, caller, path)
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("supplier_balances", dec, body, ""), nil, countRows(body), nil
	}
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "direction", strArg(args, "direction"))
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/current-accounts?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("supplier_balances", dec, body, ""), nil, countRows(body), nil
}

func runListFinanceCategories(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "category_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/expense-categories/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("list_finance_categories", dec, body, ""), nil, 1, nil
	}
	q := url.Values{}
	if inc, ok := boolArg(args, "include_inactive"); ok && inc {
		q.Set("include_inactive", "true")
	}
	path := "/api/v1/expense-categories"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	_, body, refusal, err := d.GetJSON(ctx, caller, path)
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("list_finance_categories", dec, body, ""), nil, countRows(body), nil
}

func runTotalsSummary(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	from, ref := normalizeDateArg(args, "from")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	to, ref := normalizeDateArg(args, "to")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	unit := normalizeUnit(strArg(args, "unit"))
	q := url.Values{}
	q.Set("unit", unit)
	if gb := strArg(args, "group_by"); gb != "" {
		q.Set("group_by", gb)
	}
	setIfNonEmpty(q, "from", from)
	setIfNonEmpty(q, "to", to)
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/reports/totals?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("totals_summary", dec, body, unit)
	attachJalaliMeta(&env, from, to, "", "")
	return env, nil, countRows(body), nil
}

func runProfitAndLoss(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	from, ref := normalizeDateArg(args, "from")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	to, ref := normalizeDateArg(args, "to")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	unit := normalizeUnit(strArg(args, "unit"))
	q := url.Values{}
	q.Set("unit", unit)
	setIfNonEmpty(q, "from", from)
	setIfNonEmpty(q, "to", to)
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/reports/profit-and-loss?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("profit_and_loss", dec, body, unit)
	attachJalaliMeta(&env, from, to, "", "")
	return env, nil, countRows(body), nil
}

func runSalesDayCloses(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "day_close_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/sales/day-closes/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("sales_day_closes", dec, body, ""), nil, 1, nil
	}
	from, ref := normalizeDateArg(args, "from")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	to, ref := normalizeDateArg(args, "to")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	mode := strArg(args, "mode")
	q := url.Values{}
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	setIfNonEmpty(q, "from", from)
	setIfNonEmpty(q, "to", to)
	var path string
	switch mode {
	case "summary":
		path = "/api/v1/sales/day-closes/summary"
	case "tips_balances":
		path = "/api/v1/sales/tips/balances"
	default:
		page, pageSize := clampPage(args)
		setIfNonEmpty(q, "status", strArg(args, "status"))
		q.Set("page", strconv.Itoa(page))
		q.Set("page_size", strconv.Itoa(pageSize))
		path = "/api/v1/sales/day-closes"
	}
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	_, body, refusal, err := d.GetJSON(ctx, caller, path)
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("sales_day_closes", dec, body, "")
	attachJalaliMeta(&env, from, to, "", "")
	return env, nil, countRows(body), nil
}

func runListExpenseDrafts(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "draft_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/expenses/drafts/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("list_expense_drafts", dec, body, ""), nil, 1, nil
	}
	q := url.Values{}
	if strArg(args, "mode") == "bill" {
		page, pageSize := clampPage(args)
		q.Set("page", strconv.Itoa(page))
		q.Set("page_size", strconv.Itoa(pageSize))
	} else {
		q.Set("wizard", "true")
		q.Set("mine", "true")
		setIfNonEmpty(q, "entry_type", strArg(args, "entry_type"))
	}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/expenses/drafts?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	if strArg(args, "mode") != "bill" {
		if m, ok := body.(map[string]any); ok {
			if items, ok := m["items"].([]any); ok {
				base := d.TenantBaseURL(ctx, dec.OrgID)
				for _, rawItem := range items {
					if obj, ok := rawItem.(map[string]any); ok {
						if id, _ := obj["id"].(string); id != "" {
							rel := "/finance/expenses?action=expense&draft=" + id
							if base != "" {
								obj["confirmation_url"] = base + rel
							} else {
								obj["confirmation_url"] = rel
							}
						}
					}
				}
			}
		}
	}
	return baseEnvelope("list_expense_drafts", dec, body, ""), nil, countRows(body), nil
}

func runCreateExpenseDraft(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	occurredOn, ref := normalizeDateArg(args, "occurred_on")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	toman, minorIRR, err := parseDraftAmount(args)
	if err != nil {
		return DataEnvelope{}, &RefusalPayload{Code: "invalid_amount", Reason: "invalid_amount", Message: err.Error()}, 0, nil
	}
	idemKey := strings.TrimSpace(strArg(args, "idempotency_key"))
	title := strings.TrimSpace(strArg(args, "title"))
	draftID, wizardState, err := expenses.BuildMCPExpenseDraft(expenses.MCPDraftInput{
		OrgID:          dec.OrgID,
		Subject:        dec.Subject,
		IdempotencyKey: idemKey,
		DraftID:        strArg(args, "draft_id"),
		Title:          title,
		AmountToman:    toman,
		CategoryID:     strArg(args, "category_id"),
		OccurredOn:     occurredOn,
		AccountID:      strArg(args, "account_id"),
		PartyID:        strArg(args, "party_id"),
		SiteID:         strArg(args, "site_id"),
		Notes:          strArg(args, "notes"),
	})
	if err != nil {
		var verr *expenses.MCPDraftValidationError
		if errors.As(err, &verr) {
			return DataEnvelope{}, &RefusalPayload{Code: verr.Code, Reason: verr.Reason, Message: verr.Message}, 0, nil
		}
		return DataEnvelope{}, nil, 0, err
	}

	payload := map[string]any{
		"draft_id":     draftID.String(),
		"wizard_state": wizardState,
	}
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.DoJSON(ctx, caller, http.MethodPost, "/api/v1/expenses/drafts", payload)
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}

	relPath := "/finance/expenses?action=expense&draft=" + draftID.String()
	confirmationURL := relPath
	if base := d.TenantBaseURL(ctx, dec.OrgID); base != "" {
		confirmationURL = base + relPath
	}

	out := map[string]any{
		"draft_id":                    draftID.String(),
		"status":                      "draft",
		"step":                        2,
		"title":                       title,
		"amount_toman":                toman,
		"amount_irr":                  minorIRR,
		"idempotency_key":             idemKey,
		"confirmation_url":            confirmationURL,
		"requires_human_confirmation": true,
		"next_step":                   "Open confirmation_url in Falak to review and post this expense draft.",
		"draft":                       body,
	}
	unit := strings.ToUpper(strings.TrimSpace(strArg(args, "unit")))
	env := baseEnvelope("create_expense_draft", dec, out, unit)
	attachJalaliMeta(&env, "", "", occurredOn, "")
	env.Audit = &AuditMeta{
		EntityType:       "expense_draft",
		EntityID:         draftID.String(),
		IdempotencyKey:   idemKey,
		ConfirmationRef:  confirmationURL,
		AmountMinorUnits: &minorIRR,
	}
	return env, nil, 1, nil
}

func runCheques(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "cheque_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/cheques/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("cheques", dec, body, ""), nil, 1, nil
	}
	if rem, ok := boolArg(args, "reminders"); ok && rem {
		q := url.Values{}
		setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
		path := "/api/v1/cheques/reminders"
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
		_, body, refusal, err := d.GetJSON(ctx, caller, path)
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("cheques", dec, body, ""), nil, countRows(body), nil
	}
	dueFrom, ref := normalizeDateArg(args, "due_from")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	dueTo, ref := normalizeDateArg(args, "due_to")
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	q := url.Values{}
	setIfNonEmpty(q, "direction", strArg(args, "direction"))
	setIfNonEmpty(q, "status", strArg(args, "status"))
	setIfNonEmpty(q, "due_from", dueFrom)
	setIfNonEmpty(q, "due_to", dueTo)
	setIfNonEmpty(q, "q", strArg(args, "q"))
	page, pageSize := clampPage(args)
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/cheques?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("cheques", dec, body, "")
	attachJalaliMeta(&env, dueFrom, dueTo, "", "")
	return env, nil, countRows(body), nil
}
