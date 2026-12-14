package mcp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

type toolDef struct {
	Descriptor        ToolDescriptor
	Module            string
	RequiredPerm      authorization.Permission
	AlternatePerm     authorization.Permission
	AcrossScopeType   string
	SensitivityChecks []identity.MCPSensitivityCheck
	AuthRequestFor    func(args map[string]any) identity.MCPAuthRequest
	Run               func(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error)
}

func buildToolCatalog() []toolDef {
	return []toolDef{
		{
			Descriptor: ToolDescriptor{
				Name:        "whoami",
				Description: "Return the authenticated caller's organization, roles, permissions, and enabled modules in Falak.",
				InputSchema: objectSchema(map[string]any{}, nil),
				Annotations: readOnlyAnnotations("Caller identity and capabilities"),
			},
			Run: runWhoami,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "cash_position",
				Description: "Read current cash balances across money accounts and sites in IRR or TOMAN.",
				InputSchema: objectSchema(map[string]any{
					"at":      strProp("Optional YYYY-MM-DD or RFC3339 instant."),
					"site_id": strProp("Optional site UUID filter."),
					"unit":    enumProp("Currency unit for balances (TOMAN or IRR).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("Cash position report"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermReportsRead,
			AcrossScopeType: "site",
			Run:             runCashPosition,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_money_accounts",
				Description: "List money accounts (bank, cash box, card reader) or inspect one account; bank/card identifiers remain masked unless parties.sensitive.read is held.",
				InputSchema: objectSchema(map[string]any{
					"account_id":       strProp("Optional money account UUID to fetch one account."),
					"kind":             enumProp("Filter by account kind.", []string{"cash", "bank", "card_reader", "petty_cash"}),
					"site_id":          strProp("Optional site UUID filter."),
					"q":                strProp("Search term."),
					"include_inactive": boolProp("Include inactive money accounts."),
					"page":             intProp("Page number starting at 1."),
					"page_size":        intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Money accounts directory"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceAccountsRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
			},
			Run: runListMoneyAccounts,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "unpaid_purchases",
				Description: "List unpaid, partially paid, or overdue outbound purchase/expense entries visible to the caller.",
				InputSchema: objectSchema(map[string]any{
					"payment_status":        enumProp("Filter to one status; omit for unpaid, partial, and overdue.", []string{"unpaid", "partial", "overdue"}),
					"site_id":               strProp("Optional site UUID filter."),
					"counterparty_party_id": strProp("Optional supplier party UUID filter."),
					"from":                  strProp("Optional start date YYYY-MM-DD."),
					"to":                    strProp("Optional end date YYYY-MM-DD."),
					"q":                     strProp("Search term."),
					"page":                  intProp("Page number starting at 1."),
					"page_size":             intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Unpaid purchase entries"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceEntriesRead,
			AlternatePerm:   identity.PermFinanceEntriesReadOwn,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			Run: runUnpaidPurchases,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "search_entries",
				Description: "Search financial entries (in, out, transfer) or fetch one entry by UUID.",
				InputSchema: objectSchema(map[string]any{
					"entry_id":              strProp("Optional entry UUID for single-entry detail."),
					"q":                     strProp("Full-text search query."),
					"type":                  enumProp("Optional entry type filter.", []string{"in", "out", "transfer", "opening", "adjustment", "reversal"}),
					"payment_status":        enumProp("Optional payment status filter.", []string{"unpaid", "partial", "paid", "overdue"}),
					"site_id":               strProp("Optional site UUID filter."),
					"counterparty_party_id": strProp("Optional counterparty UUID."),
					"category_id":           strProp("Optional expense category UUID."),
					"from":                  strProp("Optional start date YYYY-MM-DD."),
					"to":                    strProp("Optional end date YYYY-MM-DD."),
					"page":                  intProp("Page number starting at 1."),
					"page_size":             intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Search financial entries"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceEntriesRead,
			AlternatePerm:   identity.PermFinanceEntriesReadOwn,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			Run: runSearchEntries,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "supplier_balances",
				Description: "Read supplier current accounts or own-scoped counterparty balances.",
				InputSchema: objectSchema(map[string]any{
					"party_id":  strProp("Optional counterparty UUID for single-party statement (requires finance.entries.read)."),
					"direction": enumProp("Optional balance direction filter.", []string{"business_owes", "party_owes", "settled"}),
					"mode":      enumProp("Select current_accounts (default for full readers) or party_balances (for .own).", []string{"current_accounts", "party_balances"}),
					"page":      intProp("Page number starting at 1."),
					"page_size": intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Supplier balances"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceEntriesRead,
			AlternatePerm:   identity.PermFinanceEntriesReadOwn,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			AuthRequestFor: func(args map[string]any) identity.MCPAuthRequest {
				alt := identity.PermFinanceEntriesReadOwn
				if strArg(args, "party_id") != "" {
					alt = ""
				}
				return identity.MCPAuthRequest{
					ToolName:           "supplier_balances",
					RequiredPermission: identity.PermFinanceEntriesRead,
					AlternatePerm:      alt,
					Module:             "finance",
					AcrossScopeType:    "site",
					SensitivityChecks: []identity.MCPSensitivityCheck{
						{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
					},
				}
			},
			Run: runSupplierBalances,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_finance_categories",
				Description: "List finance/expense categories or read one category by UUID.",
				InputSchema: objectSchema(map[string]any{
					"category_id":      strProp("Optional category UUID."),
					"nature":           strProp("Optional category nature filter."),
					"include_inactive": boolProp("Include inactive categories."),
				}, nil),
				Annotations: readOnlyAnnotations("Finance categories"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceCategoriesRead,
			AcrossScopeType: "site",
			Run:             runListFinanceCategories,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "totals_summary",
				Description: "Summarize inflows, outflows, and net totals grouped by category, site, day, or month.",
				InputSchema: objectSchema(map[string]any{
					"group_by": enumProp("Grouping dimension.", []string{"category", "site", "day", "month"}),
					"from":     strProp("Optional start date YYYY-MM-DD."),
					"to":       strProp("Optional end date YYYY-MM-DD."),
					"site_id":  strProp("Optional site UUID filter."),
					"unit":     enumProp("Money display unit (TOMAN or IRR).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("Totals summary report"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermReportsRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			Run: runTotalsSummary,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "profit_and_loss",
				Description: "Compute the Profit and Loss report for the requested period and site in IRR or TOMAN.",
				InputSchema: objectSchema(map[string]any{
					"from":    strProp("Optional start date YYYY-MM-DD."),
					"to":      strProp("Optional end date YYYY-MM-DD."),
					"site_id": strProp("Optional site UUID filter."),
					"unit":    enumProp("Money display unit (TOMAN or IRR).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("Profit and loss report"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermReportsRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			Run: runProfitAndLoss,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "stock_levels",
				Description: "Read current inventory stock balances filtered by item, location, or stock status.",
				InputSchema: objectSchema(map[string]any{
					"q":           strProp("Search term for item name or SKU."),
					"item_id":     strProp("Optional item UUID."),
					"location_id": strProp("Optional location UUID."),
					"status":      enumProp("Optional stock threshold status.", []string{"out_of_stock", "low_stock", "in_stock"}),
					"in_stock":    boolProp("Filter to in-stock items."),
					"page":        intProp("Page number starting at 1."),
					"page_size":   intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Inventory stock levels"),
			},
			Module:          "inventory",
			RequiredPerm:    identity.PermInventoryBalanceRead,
			AlternatePerm:   identity.PermInventoryWrite,
			AcrossScopeType: "location",
			Run:             runStockLevels,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_items",
				Description: "List inventory catalog items or fetch one item; cost fields are omitted unless inventory.cost.read is held.",
				InputSchema: objectSchema(map[string]any{
					"item_id":     strProp("Optional item UUID."),
					"q":           strProp("Search term."),
					"category_id": strProp("Optional inventory category UUID."),
					"location_id": strProp("Optional location UUID."),
					"is_active":   boolProp("Filter active/inactive items."),
					"page":        intProp("Page number starting at 1."),
					"page_size":   intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Inventory items catalog"),
			},
			Module:       "inventory",
			RequiredPerm: identity.PermInventoryCatalogRead,
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "inventory_cost", Permission: identity.PermInventoryCostRead},
			},
			Run: runListItems,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "recent_movements",
				Description: "Read recent inventory stock movements and optional summary within the caller's permitted locations.",
				InputSchema: objectSchema(map[string]any{
					"q":               strProp("Search term."),
					"item_id":         strProp("Optional item UUID."),
					"location_id":     strProp("Optional location UUID."),
					"movement_type":   strProp("Optional movement type filter."),
					"from":            strProp("Optional start date YYYY-MM-DD (defaults to 30 days ago for summary)."),
					"to":              strProp("Optional end date YYYY-MM-DD (defaults to today for summary)."),
					"include_summary": boolProp("Also fetch /movements/summary."),
					"page":            intProp("Page number starting at 1."),
					"page_size":       intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Recent stock movements"),
			},
			Module:          "inventory",
			RequiredPerm:    identity.PermMovementsReadAll,
			AlternatePerm:   identity.PermMovementsReadOwn,
			AcrossScopeType: "location",
			Run:             runRecentMovements,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "find_party",
				Description: "Look up parties (suppliers, employees, owners) or inspect one party detail (with sensitive fields masked unless permitted).",
				InputSchema: objectSchema(map[string]any{
					"party_id":  strProp("Optional party UUID for full detail (requires parties.read)."),
					"q":         strProp("Name/phone search query for lookup."),
					"role":      strProp("Optional party role filter."),
					"kind":      enumProp("Optional party kind.", []string{"person", "company"}),
					"site_id":   strProp("Optional site UUID filter."),
					"page":      intProp("Page number starting at 1."),
					"page_size": intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Find party directory"),
			},
			RequiredPerm:    identity.PermPartiesNamesRead,
			AlternatePerm:   identity.PermPartiesRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
			},
			AuthRequestFor: func(args map[string]any) identity.MCPAuthRequest {
				reqPerm := identity.PermPartiesNamesRead
				alt := identity.PermPartiesRead
				if strArg(args, "party_id") != "" {
					reqPerm = identity.PermPartiesRead
					alt = ""
				}
				return identity.MCPAuthRequest{
					ToolName:           "find_party",
					RequiredPermission: reqPerm,
					AlternatePerm:      alt,
					AcrossScopeType:    "site",
					SensitivityChecks: []identity.MCPSensitivityCheck{
						{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
					},
				}
			},
			Run: runFindParty,
		},
	}
}

func (t toolDef) authRequest(args map[string]any) identity.MCPAuthRequest {
	var req identity.MCPAuthRequest
	if t.AuthRequestFor != nil {
		req = t.AuthRequestFor(args)
	} else {
		req = identity.MCPAuthRequest{
			ToolName:           t.Descriptor.Name,
			RequiredPermission: t.RequiredPerm,
			AlternatePerm:      t.AlternatePerm,
			Module:             t.Module,
			AcrossScopeType:    t.AcrossScopeType,
			SensitivityChecks:  t.SensitivityChecks,
		}
	}
	if siteID := strArg(args, "site_id"); siteID != "" && (t.AcrossScopeType == "site" || t.Module == "finance") {
		req.Scopes = append(req.Scopes, identity.SiteScope(siteID))
	}
	if locID := strArg(args, "location_id"); locID != "" && (t.AcrossScopeType == "location" || t.Module == "inventory") {
		req.Scopes = append(req.Scopes, identity.LocationScope(locID))
	}
	return req
}

func baseEnvelope(tool string, dec identity.MCPAuthDecision, data any, unit string) DataEnvelope {
	scopeDesc := "scoped"
	if dec.AllScopes {
		scopeDesc = "organization_or_all_permitted"
	} else if len(dec.AllowedScopeIDs) > 0 {
		scopeDesc = fmt.Sprintf("restricted(%d scopes)", len(dec.AllowedScopeIDs))
	}
	env := DataEnvelope{
		Tool:                tool,
		UntrustedData:       true,
		UntrustedDataNotice: UntrustedDataNotice,
		ScopeApplied:        scopeDesc,
		UnmaskedCategories:  dec.UnmaskedCategories,
		CurrencyUnit:        unit,
		Data:                data,
	}
	if unit != "" {
		env.MoneyUnitsNote = "Report display amounts are expressed in " + unit + "; raw *_minor_units fields are integer IRR (1 TOMAN = 10 IRR)."
	} else {
		env.MoneyUnitsNote = "All *_minor_units fields are integer IRR (1 TOMAN = 10 IRR)."
	}
	return env
}

func countRows(body any) int {
	m, ok := body.(map[string]any)
	if !ok {
		return 1
	}
	for _, key := range []string{"items", "accounts", "entries", "rows", "categories", "balances", "movements"} {
		if arr, ok := m[key].([]any); ok {
			return len(arr)
		}
	}
	return 1
}

func runWhoami(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, _ map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, sess, refusal, err := d.GetJSON(ctx, caller, "/api/v1/auth/session")
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	_, caps, refusal, err := d.GetJSON(ctx, caller, "/api/v1/me/capabilities")
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	data := map[string]any{
		"session":      sess,
		"capabilities": caps,
		"mcp": map[string]any{
			"client_id":     dec.ClientID,
			"connection_id": dec.ConnectionID,
			"scopes":        dec.TokenScopes,
		},
	}
	return baseEnvelope("whoami", dec, data, ""), nil, 1, nil
}

func runCashPosition(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	unit := normalizeUnit(strArg(args, "unit"))
	q := url.Values{}
	q.Set("unit", unit)
	setIfNonEmpty(q, "at", strArg(args, "at"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/reports/cash?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("cash_position", dec, body, unit), nil, countRows(body), nil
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
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	page, pageSize := clampPage(args)
	buildQuery := func(status string) string {
		q := url.Values{}
		q.Set("type", "out")
		q.Set("payment_status", status)
		setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
		setIfNonEmpty(q, "counterparty_party_id", strArg(args, "counterparty_party_id"))
		setIfNonEmpty(q, "from", strArg(args, "from"))
		setIfNonEmpty(q, "to", strArg(args, "to"))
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
		return baseEnvelope("unpaid_purchases", dec, body, ""), nil, countRows(body), nil
	}

	// Merge unpaid + partial (unpaid includes overdue when queried as unpaid/partial in expenses).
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
	return baseEnvelope("unpaid_purchases", dec, data, ""), nil, len(combined), nil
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
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "type", strArg(args, "type"))
	setIfNonEmpty(q, "payment_status", strArg(args, "payment_status"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	setIfNonEmpty(q, "counterparty_party_id", strArg(args, "counterparty_party_id"))
	setIfNonEmpty(q, "category_id", strArg(args, "category_id"))
	setIfNonEmpty(q, "from", strArg(args, "from"))
	setIfNonEmpty(q, "to", strArg(args, "to"))
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/entries?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("search_entries", dec, body, ""), nil, countRows(body), nil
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
	setIfNonEmpty(q, "nature", strArg(args, "nature"))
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
	unit := normalizeUnit(strArg(args, "unit"))
	q := url.Values{}
	q.Set("unit", unit)
	if gb := strArg(args, "group_by"); gb != "" {
		q.Set("group_by", gb)
	}
	setIfNonEmpty(q, "from", strArg(args, "from"))
	setIfNonEmpty(q, "to", strArg(args, "to"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/reports/totals?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("totals_summary", dec, body, unit), nil, countRows(body), nil
}

func runProfitAndLoss(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	unit := normalizeUnit(strArg(args, "unit"))
	q := url.Values{}
	q.Set("unit", unit)
	setIfNonEmpty(q, "from", strArg(args, "from"))
	setIfNonEmpty(q, "to", strArg(args, "to"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/reports/profit-and-loss?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("profit_and_loss", dec, body, unit), nil, countRows(body), nil
}

func runStockLevels(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "item_id", strArg(args, "item_id"))
	setIfNonEmpty(q, "location_id", strArg(args, "location_id"))
	setIfNonEmpty(q, "status", strArg(args, "status"))
	if b, ok := boolArg(args, "in_stock"); ok {
		q.Set("in_stock", strconv.FormatBool(b))
	}
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/balances?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("stock_levels", dec, body, ""), nil, countRows(body), nil
}

func runListItems(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "item_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/items/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("list_items", dec, body, ""), nil, 1, nil
	}
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "category_id", strArg(args, "category_id"))
	setIfNonEmpty(q, "location_id", strArg(args, "location_id"))
	if b, ok := boolArg(args, "is_active"); ok {
		q.Set("is_active", strconv.FormatBool(b))
	}
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/items?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("list_items", dec, body, ""), nil, countRows(body), nil
}

func runRecentMovements(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "item_id", strArg(args, "item_id"))
	setIfNonEmpty(q, "location_id", strArg(args, "location_id"))
	setIfNonEmpty(q, "movement_type", strArg(args, "movement_type"))
	setIfNonEmpty(q, "from", strArg(args, "from"))
	setIfNonEmpty(q, "to", strArg(args, "to"))
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, movements, refusal, err := d.GetJSON(ctx, caller, "/api/v1/movements?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	rows := countRows(movements)
	if inc, ok := boolArg(args, "include_summary"); ok && inc {
		sq := url.Values{}
		setIfNonEmpty(sq, "location_id", strArg(args, "location_id"))
		setIfNonEmpty(sq, "item_id", strArg(args, "item_id"))
		from := strArg(args, "from")
		to := strArg(args, "to")
		if from == "" {
			from = time.Now().UTC().AddDate(0, 0, -30).Format("2006-01-02")
		}
		if to == "" {
			to = time.Now().UTC().Format("2006-01-02")
		}
		sq.Set("from", from)
		sq.Set("to", to)
		_, summary, sumRefusal, sumErr := d.GetJSON(ctx, caller, "/api/v1/movements/summary?"+sq.Encode())
		if sumErr != nil || sumRefusal != nil {
			return DataEnvelope{}, sumRefusal, 0, sumErr
		}
		data := map[string]any{"movements": movements, "summary": summary}
		return baseEnvelope("recent_movements", dec, data, ""), nil, rows, nil
	}
	return baseEnvelope("recent_movements", dec, movements, ""), nil, rows, nil
}

func runFindParty(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "party_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/parties/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("find_party", dec, body, ""), nil, 1, nil
	}
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "role", strArg(args, "role"))
	setIfNonEmpty(q, "kind", strArg(args, "kind"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/parties/lookup?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("find_party", dec, body, ""), nil, countRows(body), nil
}

func setIfNonEmpty(q url.Values, key, val string) {
	if strings.TrimSpace(val) != "" {
		q.Set(key, strings.TrimSpace(val))
	}
}

func readOnlyAnnotations(title string) ToolAnnotations {
	return ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		DestructiveHint: false,
		IdempotentHint:  true,
		OpenWorldHint:   false,
	}
}

func objectSchema(props map[string]any, required []string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           props,
		"additionalProperties": false,
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

func boolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}

func intProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

func enumProp(desc string, values []string) map[string]any {
	return map[string]any{"type": "string", "description": desc, "enum": values}
}

// Keep unused-import guard clean.
var _ = http.MethodGet
