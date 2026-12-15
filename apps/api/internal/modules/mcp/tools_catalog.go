package mcp

import (
	"context"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

type toolDef struct {
	Descriptor        ToolDescriptor
	RequiredScope     string
	IsWrite           bool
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
				Description: "Return the caller's connected organization (name, branding, org_id), roles, permissions, enabled modules, server version, and current Asia/Tehran + Jalali calendar dates (including Saturday-first week bounds). Call this first when you need today's Jalali date, week range, or organization details.",
				InputSchema: objectSchema(map[string]any{}, nil),
				Annotations: readOnlyAnnotations("Caller identity and capabilities"),
			},
			Run: runWhoami,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "cash_position",
				Description: "Read current cash and bank balances across money accounts and sites in TOMAN (تومان) or IRR (ریال). Triggers: موجودی نقد، موجودی بانک، صندوق، تنخواه.",
				InputSchema: objectSchema(map[string]any{
					"at":      strProp("Optional Gregorian or Jalali YYYY-MM-DD date (e.g. 2026-12-15 or 1405-09-24)."),
					"site_id": strProp("Optional site UUID filter."),
					"unit":    enumProp("Currency unit for balances (TOMAN or IRR; default TOMAN).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("Cash position"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceAccountsRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
			},
			Run: runCashPosition,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_money_accounts",
				Description: "List money accounts (bank, cash box, card reader / حساب بانکی، صندوق، کارت‌خوان) or inspect one account; bank/card identifiers remain masked unless parties.sensitive.read is held.",
				InputSchema: objectSchema(map[string]any{
					"account_id":       strProp("Optional money account UUID to fetch a single account."),
					"kind":             enumProp("Optional account kind filter.", []string{"bank", "cash", "pos"}),
					"site_id":          strProp("Optional site UUID filter."),
					"q":                strProp("Search term (Persian or English)."),
					"include_inactive": boolProp("Include inactive accounts when true."),
					"page":             intProp("Page number starting at 1."),
					"page_size":        intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("List money accounts"),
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
				Description: "List unpaid, partially paid, or overdue outbound purchase/expense bills (بدهی، فاکتور پرداخت‌نشده، معوق).",
				InputSchema: objectSchema(map[string]any{
					"payment_status":        enumProp("Filter to one status; omit for unpaid and partial.", []string{"unpaid", "partial", "overdue"}),
					"site_id":               strProp("Optional site UUID filter."),
					"counterparty_party_id": strProp("Optional supplier party UUID filter."),
					"from":                  strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD)."),
					"to":                    strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD)."),
					"q":                     strProp("Search term (Persian or English)."),
					"sort":                  enumProp("Optional sort order.", []string{"newest", "oldest", "amount_desc", "amount_asc", "remaining_desc", "due_asc"}),
					"unit":                  enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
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
				Description: "Search individual financial entries — expenses, purchases, inflows, transfers (تراکنش، خرج، هزینه، خرید، پرداخت، انتقال) — or fetch one entry by UUID. For aggregate spending totals, prefer totals_summary.",
				InputSchema: objectSchema(map[string]any{
					"entry_id":              strProp("Optional entry UUID for single-entry detail."),
					"q":                     strProp("Full-text search query (Persian or English)."),
					"type":                  enumProp("Optional entry type filter.", []string{"in", "out", "transfer", "opening", "adjustment", "reversal"}),
					"nature":                enumProp("Optional category nature filter.", []string{"operating", "capital", "settlement", "owner_draw", "adjustment"}),
					"payment_status":        enumProp("Optional payment status filter.", []string{"unpaid", "partial", "paid", "overdue"}),
					"record_status":         enumProp("Optional record status filter (defaults to posted).", []string{"posted", "void"}),
					"site_id":               strProp("Optional site UUID filter."),
					"counterparty_party_id": strProp("Optional counterparty UUID."),
					"party_role":            enumProp("Optional party role filter.", []string{"supplier", "staff", "customer", "landlord", "owner", "courier", "authority"}),
					"category_id":           strProp("Optional expense category UUID."),
					"from":                  strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD)."),
					"to":                    strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD)."),
					"sort":                  enumProp("Optional sort order.", []string{"newest", "oldest", "amount_desc", "amount_asc", "remaining_desc", "due_asc"}),
					"unit":                  enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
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
				Description: "Read supplier/counterparty current account balances (حساب جاری تأمین‌کننده، بدهی/طلبکار).",
				InputSchema: objectSchema(map[string]any{
					"party_id":  strProp("Optional counterparty party UUID for single account detail."),
					"mode":      enumProp("Use 'accounts' for full current accounts or 'party_balances' for own-scoped balances.", []string{"accounts", "party_balances"}),
					"direction": enumProp("Optional direction filter when listing current accounts.", []string{"business_owes", "party_owes", "settled"}),
					"site_id":   strProp("Optional site UUID when mode='party_balances'."),
					"unit":      enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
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
				{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
			},
			AuthRequestFor: func(args map[string]any) identity.MCPAuthRequest {
				req := identity.MCPAuthRequest{
					ToolName:           "supplier_balances",
					RequiredScope:      identity.MCPScopeRead,
					RequiredPermission: identity.PermFinanceEntriesRead,
					AlternatePerm:      identity.PermFinanceEntriesReadOwn,
					Module:             "finance",
					AcrossScopeType:    "site",
					SensitivityChecks: []identity.MCPSensitivityCheck{
						{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
					},
				}
				if strArg(args, "party_id") == "" && strArg(args, "mode") != "party_balances" {
					req.RequiredPermission = identity.PermFinanceAccountsRead
					req.AlternatePerm = identity.PermFinanceEntriesReadOwn
				}
				return req
			},
			Run: runSupplierBalances,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_finance_categories",
				Description: "List finance/expense categories (دسته‌بندی هزینه و درآمد) or read one category by UUID.",
				InputSchema: objectSchema(map[string]any{
					"category_id":      strProp("Optional category UUID."),
					"include_inactive": boolProp("Include inactive categories when true."),
				}, nil),
				Annotations: readOnlyAnnotations("Finance categories"),
			},
			Module:       "finance",
			RequiredPerm: identity.PermFinanceCategoriesRead,
			Run:          runListFinanceCategories,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "totals_summary",
				Description: "PREFER THIS for questions about total expenses, spending, inflows, or top-N rankings in a period (e.g. 'چقدر در این هفته خرج شده؟', 'هزینه‌های این ماه'). Summarizes spending/outflows, inflows, and net totals grouped by category, party, site, recorder, nature, month, or payment_status in TOMAN or IRR.",
				InputSchema: objectSchema(map[string]any{
					"group_by":    enumProp("Grouping dimension.", []string{"category", "party", "site", "recorder", "nature", "month", "payment_status"}),
					"type":        enumProp("Optional entry type filter.", []string{"in", "out", "transfer"}),
					"nature":      enumProp("Optional category nature filter.", []string{"operating", "capital", "settlement", "owner_draw", "adjustment"}),
					"party_role":  enumProp("Optional party role filter (e.g. supplier, landlord, staff).", []string{"supplier", "staff", "customer", "landlord", "owner", "courier", "authority"}),
					"category_id": strProp("Optional expense category UUID filter."),
					"from":        strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD, e.g. 1405-09-21)."),
					"to":          strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD, e.g. 1405-09-27)."),
					"site_id":     strProp("Optional site UUID filter."),
					"sort_by":     enumProp("Optional sort order.", []string{"total_desc", "total_asc", "count_desc"}),
					"limit":       intProp("Optional max number of groups to return (1-100, e.g. 3 for top 3)."),
					"unit":        enumProp("Money display unit (TOMAN or IRR; default TOMAN).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("Totals and spending summary"),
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
				Name:        "spend_by_party",
				Description: "PREFER THIS for questions about top suppliers, spend/inflows per party, or vendor rankings (e.g. 'پرهزینه‌ترین تامین‌کننده‌ها'). Aggregates posted finance entries by party on the server with zero LLM math; accessible with finance.entries.read.",
				InputSchema: objectSchema(map[string]any{
					"type":        enumProp("Entry type to aggregate (defaults to out).", []string{"out", "in", "transfer"}),
					"party_role":  enumProp("Optional party role filter (e.g. supplier, landlord, staff).", []string{"supplier", "staff", "customer", "landlord", "owner", "courier", "authority"}),
					"nature":      enumProp("Optional category nature filter.", []string{"operating", "capital", "settlement", "owner_draw", "adjustment"}),
					"category_id": strProp("Optional expense category UUID filter."),
					"site_id":     strProp("Optional site UUID filter."),
					"from":        strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD)."),
					"to":          strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD)."),
					"sort_by":     enumProp("Sort order (defaults to total_desc).", []string{"total_desc", "total_asc", "count_desc"}),
					"limit":       intProp("Max parties to return (1-50, default 20)."),
					"unit":        enumProp("Money display unit (TOMAN or IRR; default TOMAN).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("Spend and totals grouped by party"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceEntriesRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			Run: runSpendByParty,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "profit_and_loss",
				Description: "Compute the Profit and Loss report (سود و زیان) for a date range and site in TOMAN or IRR.",
				InputSchema: objectSchema(map[string]any{
					"from":    strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD)."),
					"to":      strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD)."),
					"site_id": strProp("Optional site UUID filter."),
					"unit":    enumProp("Money display unit (TOMAN or IRR; default TOMAN).", []string{"TOMAN", "IRR"}),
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
				Description: "Read current inventory stock balances or threshold summary (موجودی انبار و کالا) filtered by item, location, or stock status.",
				InputSchema: objectSchema(map[string]any{
					"mode":        enumProp("Use 'list' (default) for item balances or 'summary' for inventory dashboard counts.", []string{"list", "summary"}),
					"q":           strProp("Search term (item name or SKU in Persian/English)."),
					"item_id":     strProp("Optional item UUID."),
					"location_id": strProp("Optional storage location UUID."),
					"status":      enumProp("Optional stock threshold status.", []string{"critical", "approaching", "ok", "alert"}),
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
				Description: "List inventory catalog items (فهرست کالاها و اقلام) or fetch one item; cost fields are omitted unless inventory.cost.read is held.",
				InputSchema: objectSchema(map[string]any{
					"item_id":     strProp("Optional item UUID."),
					"q":           strProp("Search term (Persian or English)."),
					"category_id": strProp("Optional category UUID."),
					"location_id": strProp("Optional location UUID."),
					"is_active":   boolProp("Filter active/inactive items."),
					"page":        intProp("Page number starting at 1."),
					"page_size":   intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Inventory items"),
			},
			Module:          "inventory",
			RequiredPerm:    identity.PermInventoryCatalogRead,
			AcrossScopeType: "location",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "inventory_cost", Permission: identity.PermInventoryCostRead},
			},
			Run: runListItems,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "recent_movements",
				Description: "Read recent inventory stock movements and summary (گردش انبار، ورود و خروج کالا) within permitted locations.",
				InputSchema: objectSchema(map[string]any{
					"q":               strProp("Search term."),
					"item_id":         strProp("Optional item UUID."),
					"location_id":     strProp("Optional location UUID."),
					"movement_type":   enumProp("Optional movement type.", []string{"intake", "transfer", "usage", "waste", "adjust"}),
					"from":            strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD, defaults to 30 days ago for summary)."),
					"to":              strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD, defaults to today for summary)."),
					"include_summary": boolProp("Also fetch aggregated movement totals for the window."),
					"page":            intProp("Page number starting at 1."),
					"page_size":       intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Recent stock movements"),
			},
			Module:          "inventory",
			RequiredPerm:    identity.PermMovementsReadAll,
			AlternatePerm:   identity.PermMovementsReadOwn,
			AcrossScopeType: "location",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "inventory_cost", Permission: identity.PermInventoryCostRead},
			},
			Run: runRecentMovements,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "find_party",
				Description: "Look up parties — suppliers, employees, owners (تأمین‌کننده، طرف حساب، کارمند) — or inspect one party detail (sensitive fields masked unless permitted).",
				InputSchema: objectSchema(map[string]any{
					"party_id":  strProp("Optional party UUID for full detail."),
					"q":         strProp("Search term (name, phone, or national ID)."),
					"role":      enumProp("Optional party role filter.", []string{"supplier", "staff", "customer", "landlord", "owner", "courier", "authority"}),
					"kind":      enumProp("Optional party kind filter.", []string{"person", "company"}),
					"site_id":   strProp("Optional site UUID filter."),
					"page":      intProp("Page number starting at 1."),
					"page_size": intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Find party"),
			},
			RequiredPerm:    identity.PermPartiesNamesRead,
			AlternatePerm:   identity.PermPartiesRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
			},
			AuthRequestFor: func(args map[string]any) identity.MCPAuthRequest {
				req := identity.MCPAuthRequest{
					ToolName:           "find_party",
					RequiredScope:      identity.MCPScopeRead,
					RequiredPermission: identity.PermPartiesNamesRead,
					AlternatePerm:      identity.PermPartiesRead,
					AcrossScopeType:    "site",
					SensitivityChecks: []identity.MCPSensitivityCheck{
						{Category: "party_sensitive", Permission: identity.PermPartiesSensitiveRead},
					},
				}
				if strArg(args, "party_id") != "" {
					req.RequiredPermission = identity.PermPartiesRead
					req.AlternatePerm = ""
				}
				return req
			},
			Run: runFindParty,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_sites",
				Description: "List organization sites/branches (شعبه‌ها و سایت‌ها) permitted to the caller or inspect one site by UUID.",
				InputSchema: objectSchema(map[string]any{
					"site_id":          strProp("Optional site UUID."),
					"include_inactive": boolProp("Include inactive sites when true."),
				}, nil),
				Annotations: readOnlyAnnotations("List sites"),
			},
			RequiredPerm:    identity.PermStructureSitesRead,
			AcrossScopeType: "site",
			Run:             runListSites,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_locations",
				Description: "List inventory storage locations (انبارها و سردخانه‌ها) permitted to the caller or inspect one location by UUID.",
				InputSchema: objectSchema(map[string]any{
					"location_id": strProp("Optional location UUID."),
					"site_id":     strProp("Optional site UUID filter."),
					"q":           strProp("Search term."),
					"is_active":   boolProp("Filter active/inactive locations."),
					"page":        intProp("Page number starting at 1."),
					"page_size":   intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("List locations"),
			},
			Module:          "inventory",
			RequiredPerm:    identity.PermInventoryCatalogRead,
			AcrossScopeType: "location",
			Run:             runListLocations,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "sales_day_closes",
				Description: "Read daily sales closes, revenue summary, or tip pool balances (بستن فروش روزانه، فروش، انعام) within permitted sites.",
				InputSchema: objectSchema(map[string]any{
					"day_close_id": strProp("Optional day-close UUID for single record detail."),
					"mode":         enumProp("Use 'list' for day closes, 'summary' for totals, or 'tips_balances' for site tip pools.", []string{"list", "summary", "tips_balances"}),
					"site_id":      strProp("Optional site UUID filter (required for tips_balances)."),
					"status":       enumProp("Optional day-close status filter when mode='list'.", []string{"open", "closed"}),
					"q":            strProp("Optional search query when mode='list'."),
					"from":         strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD)."),
					"to":           strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD)."),
					"unit":         enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
					"page":         intProp("Page number starting at 1."),
					"page_size":    intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Sales day closes"),
			},
			Module:          "sales",
			RequiredPerm:    identity.PermSalesDayCloseRead,
			AcrossScopeType: "site",
			Run:             runSalesDayCloses,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "list_expense_drafts",
				Description: "List open expense drafts (پیش‌نویس هزینه‌ها) visible to the caller or fetch one draft by UUID with confirmation links.",
				InputSchema: objectSchema(map[string]any{
					"draft_id":   strProp("Optional draft UUID."),
					"mode":       enumProp("Use 'wizard' (default) for staged wizard drafts or 'bill' for finance draft bills.", []string{"wizard", "bill"}),
					"entry_type": enumProp("Optional entry type filter when mode='wizard'.", []string{"out", "in", "transfer"}),
					"site_id":    strProp("Optional site UUID filter when mode='bill'."),
					"page":       intProp("Page number starting at 1 (mode='bill')."),
					"page_size":  intProp("Page size (max 50, default 20; mode='bill')."),
				}, nil),
				Annotations: readOnlyAnnotations("Expense drafts"),
			},
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceEntriesRead,
			AlternatePerm:   identity.PermFinanceEntriesReadOwn,
			AcrossScopeType: "site",
			Run:             runListExpenseDrafts,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "discrepancies",
				Description: "Read cross-module discrepancies (مغایرت انبار، فروش، چک) or inspect one discrepancy.",
				InputSchema: objectSchema(map[string]any{
					"discrepancy_id":  strProp("Optional discrepancy UUID."),
					"site_id":         strProp("Optional site UUID filter."),
					"status":          enumProp("Optional discrepancy status filter.", []string{"open", "resolved", "dismissed", "all"}),
					"source_module":   enumProp("Optional source module filter.", []string{"inventory", "sales", "finance", "assets"}),
					"from":            strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD)."),
					"to":              strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD)."),
					"include_summary": boolProp("Also fetch discrepancy counts summary."),
					"page":            intProp("Page number starting at 1."),
					"page_size":       intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Discrepancies"),
			},
			RequiredPerm:    identity.PermDiscrepanciesRead,
			AcrossScopeType: "site",
			Run:             runDiscrepancies,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "assets",
				Description: "Read fixed assets, maintenance reminders, or asset counts (دارایی ثابت و تجهیزات) within permitted sites; cost fields masked unless assets.cost.read is held.",
				InputSchema: objectSchema(map[string]any{
					"asset_id":  strProp("Optional asset UUID for single-asset detail."),
					"mode":      enumProp("Use 'list' (default), 'reminders', 'counts', or 'summary' (counts + cost totals).", []string{"list", "reminders", "counts", "summary"}),
					"site_id":   strProp("Optional site UUID filter."),
					"status":    enumProp("Optional status filter when mode='list'.", []string{"in_service", "in_repair", "idle", "disposed", "lost"}),
					"q":         strProp("Search term when mode='list'."),
					"from":      strProp("Optional start date (Gregorian or Jalali YYYY-MM-DD) when mode='list'."),
					"to":        strProp("Optional end date (Gregorian or Jalali YYYY-MM-DD) when mode='list'."),
					"unit":      enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
					"page":      intProp("Page number starting at 1."),
					"page_size": intProp("Page size (max 50, default 20)."),
				}, nil),
				Annotations: readOnlyAnnotations("Fixed assets"),
			},
			Module:          "assets",
			RequiredPerm:    identity.PermAssetsRead,
			AcrossScopeType: "site",
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "assets_cost", Permission: identity.PermAssetsCostRead},
			},
			Run: runAssets,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "create_expense_draft",
				Description: "Stage a reversible expense wizard draft (ثبت پیش‌نویس هزینه/خرج — never posts to ledger) and return a Falak confirmation link for human review. Always pass numeric amount and explicit unit (TOMAN or IRR).",
				InputSchema: objectSchema(map[string]any{
					"idempotency_key": strProp("Required client idempotency key (1-200 chars) to make retries safe and conflict-checked."),
					"unit":            enumProp("Currency unit for amount (TOMAN or IRR).", []string{"TOMAN", "IRR"}),
					"amount":          map[string]any{"type": "number", "description": "Positive numeric expense amount in the requested unit (e.g. 250000 for ۲۵۰ هزار تومان)."},
					"title":           strProp("Short expense title (1-200 chars)."),
					"draft_id":        strProp("Optional explicit draft UUID; derived deterministically from idempotency_key when omitted."),
					"site_id":         strProp("Optional site UUID scope."),
					"account_id":      strProp("Optional money account UUID."),
					"category_id":     strProp("Optional expense category UUID."),
					"party_id":        strProp("Optional provider/party UUID."),
					"occurred_on":     strProp("Optional Gregorian or Jalali YYYY-MM-DD expense date."),
					"notes":           strProp("Optional notes/memo."),
				}, []string{"idempotency_key", "unit", "amount", "title"}),
				Annotations: writeAnnotations("Create expense draft"),
			},
			RequiredScope: identity.MCPScopeWrite,
			IsWrite:       true,
			Module:        "finance",
			RequiredPerm:  identity.PermFinanceEntriesWrite,
			AlternatePerm: identity.PermFinanceEntriesWriteOwn,
			AuthRequestFor: func(args map[string]any) identity.MCPAuthRequest {
				req := identity.MCPAuthRequest{
					ToolName:           "create_expense_draft",
					RequiredScope:      identity.MCPScopeWrite,
					IsWrite:            true,
					RequiredPermission: identity.PermFinanceEntriesWrite,
					AlternatePerm:      identity.PermFinanceEntriesWriteOwn,
					Module:             "finance",
				}
				if _, minorIRR, err := parseDraftAmount(args); err == nil {
					req.AmountMinorUnits = &minorIRR
				}
				return req
			},
			Run: runCreateExpenseDraft,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "org_plan",
				Description: "Read the organization's active subscription plan, seat/item/storage usage meters, and module states (اشتراک، پلن و محدودیت‌های سازمان).",
				InputSchema: objectSchema(map[string]any{}, nil),
				Annotations: readOnlyAnnotations("Organization plan and usage"),
			},
			RequiredScope: identity.MCPScopeRead,
			Run:           runOrgPlan,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "cheques",
				Description: "Read cheques (issued or received), inspect one cheque by UUID, or fetch due/upcoming cheque reminders (چک، صیاد، سررسید چک) within permitted sites.",
				InputSchema: objectSchema(map[string]any{
					"cheque_id": strProp("Optional cheque UUID to fetch a single cheque detail."),
					"mode":      enumProp("Use 'list' (default), 'reminders', or 'summary' (counts and totals by direction/status).", []string{"list", "reminders", "summary"}),
					"reminders": boolProp("Deprecated alias for mode='reminders'."),
					"direction": enumProp("Optional cheque direction filter.", []string{"issued", "received"}),
					"status":    enumProp("Optional cheque status filter.", []string{"drafted", "registered", "delivered", "received", "confirmed", "deposited", "cleared", "bounced", "transferred", "cancelled", "returned"}),
					"due_from":  strProp("Optional due date start (Gregorian or Jalali YYYY-MM-DD)."),
					"due_to":    strProp("Optional due date end (Gregorian or Jalali YYYY-MM-DD)."),
					"site_id":   strProp("Optional site UUID filter."),
					"q":         strProp("Optional search query (party, serial, or Sayad ID)."),
					"sort":      enumProp("Optional sort order when listing cheques.", []string{"due_asc", "due_desc", "amount_desc", "amount_asc", "newest", "oldest"}),
					"unit":      enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
					"page":      intProp("Page number (1-based)."),
					"page_size": intProp("Page size (1-50)."),
				}, nil),
				Annotations: readOnlyAnnotations("Cheques and reminders"),
			},
			RequiredScope:   identity.MCPScopeRead,
			Module:          "finance",
			RequiredPerm:    identity.PermFinanceChequesRead,
			AcrossScopeType: "site",
			Run:             runCheques,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "people_payslips",
				Description: "List payroll payslips for a Jalali month (YYYY-MM) or inspect one payslip by UUID (فیش حقوقی، حقوق و دستمزد).",
				InputSchema: objectSchema(map[string]any{
					"payslip_id": strProp("Optional payslip UUID to fetch one payslip detail."),
					"mode":       enumProp("Use 'list' (default) or 'summary' (payroll totals for the period).", []string{"list", "summary"}),
					"period":     strProp("Jalali period YYYY-MM (required when listing or summarizing payslips, e.g. 1405-09 or ۱۴۰۵-۰۹)."),
					"site_id":    strProp("Optional site UUID filter (by employee active engagement)."),
					"unit":       enumProp("Display unit for *_display amounts (default TOMAN).", []string{"TOMAN", "IRR"}),
				}, nil),
				Annotations: readOnlyAnnotations("People payslips"),
			},
			RequiredScope: identity.MCPScopeRead,
			Module:        "people",
			RequiredPerm:  identity.PermPeoplePayrollRead,
			SensitivityChecks: []identity.MCPSensitivityCheck{
				{Category: "payroll", Permission: identity.PermPeoplePayrollRead},
			},
			Run: runPeoplePayslips,
		},
		{
			Descriptor: ToolDescriptor{
				Name:        "people_work_logs",
				Description: "List staff work logs for a Jalali month (YYYY-MM) within permitted sites (کارکرد و حضور و غیاب).",
				InputSchema: objectSchema(map[string]any{
					"period": strProp("Required Jalali period YYYY-MM (e.g. 1405-09 or ۱۴۰۵-۰۹)."),
				}, []string{"period"}),
				Annotations: readOnlyAnnotations("People work logs"),
			},
			RequiredScope:   identity.MCPScopeRead,
			Module:          "people",
			RequiredPerm:    identity.PermPeopleWorkLogsRecord,
			AcrossScopeType: "site",
			Run:             runPeopleWorkLogs,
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
			RequiredScope:      t.RequiredScope,
			IsWrite:            t.IsWrite,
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

func readOnlyAnnotations(title string) ToolAnnotations {
	return ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    true,
		DestructiveHint: false,
		IdempotentHint:  true,
		OpenWorldHint:   false,
	}
}

func writeAnnotations(title string) ToolAnnotations {
	return ToolAnnotations{
		Title:           title,
		ReadOnlyHint:    false,
		DestructiveHint: false,
		IdempotentHint:  true,
		OpenWorldHint:   false,
	}
}
