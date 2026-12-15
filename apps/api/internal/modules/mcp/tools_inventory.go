package mcp

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

func runStockLevels(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if strArg(args, "mode") == "summary" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/dashboard-summary")
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("stock_levels", dec, body, ""), nil, countRows(body), nil
	}
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "item_id", strArg(args, "item_id"))
	setIfNonEmpty(q, "location_id", strArg(args, "location_id"))
	setIfNonEmpty(q, "status", strArg(args, "status"))
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/balances?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("stock_levels", dec, body, "")
	attachPaginationMeta(&env, body, page, pageSize)
	return env, nil, countRows(body), nil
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
	env := baseEnvelope("list_items", dec, body, "")
	attachPaginationMeta(&env, body, page, pageSize)
	return env, nil, countRows(body), nil
}

func runRecentMovements(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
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
	setIfNonEmpty(q, "item_id", strArg(args, "item_id"))
	setIfNonEmpty(q, "location_id", strArg(args, "location_id"))
	setIfNonEmpty(q, "movement_type", strArg(args, "movement_type"))
	setIfNonEmpty(q, "from", from)
	setIfNonEmpty(q, "to", to)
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
		sFrom, sTo := from, to
		if sFrom == "" {
			sFrom = time.Now().In(jalali.Tehran).AddDate(0, 0, -30).Format("2006-01-02")
		}
		if sTo == "" {
			sTo = time.Now().In(jalali.Tehran).Format("2006-01-02")
		}
		sq.Set("from", sFrom)
		sq.Set("to", sTo)
		_, summary, sumRefusal, sumErr := d.GetJSON(ctx, caller, "/api/v1/movements/summary?"+sq.Encode())
		if sumErr != nil || sumRefusal != nil {
			return DataEnvelope{}, sumRefusal, 0, sumErr
		}
		env := baseEnvelope("recent_movements", dec, map[string]any{"movements": movements, "summary": summary}, "")
		attachJalaliMeta(&env, sFrom, sTo, "", "")
		attachPaginationMeta(&env, movements, page, pageSize)
		return env, nil, rows, nil
	}
	env := baseEnvelope("recent_movements", dec, movements, "")
	attachJalaliMeta(&env, from, to, "", "")
	attachPaginationMeta(&env, movements, page, pageSize)
	return env, nil, rows, nil
}

func runDiscrepancies(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "discrepancy_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/discrepancies/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("discrepancies", dec, body, ""), nil, 1, nil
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
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	setIfNonEmpty(q, "status", strArg(args, "status"))
	setIfNonEmpty(q, "module", strArg(args, "source_module"))
	setIfNonEmpty(q, "from", from)
	setIfNonEmpty(q, "to", to)
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, listBody, refusal, err := d.GetJSON(ctx, caller, "/api/v1/discrepancies?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	rows := countRows(listBody)
	if inc, ok := boolArg(args, "include_summary"); ok && inc {
		sq := url.Values{}
		setIfNonEmpty(sq, "site_id", strArg(args, "site_id"))
		sumPath := "/api/v1/discrepancies/summary"
		if enc := sq.Encode(); enc != "" {
			sumPath += "?" + enc
		}
		_, sumBody, sumRefusal, sumErr := d.GetJSON(ctx, caller, sumPath)
		if sumErr != nil || sumRefusal != nil {
			return DataEnvelope{}, sumRefusal, 0, sumErr
		}
		env := baseEnvelope("discrepancies", dec, map[string]any{"discrepancies": listBody, "summary": sumBody}, "")
		attachPaginationMeta(&env, listBody, page, pageSize)
		return env, nil, rows, nil
	}
	env := baseEnvelope("discrepancies", dec, listBody, "")
	attachJalaliMeta(&env, from, to, "", "")
	attachPaginationMeta(&env, listBody, page, pageSize)
	return env, nil, rows, nil
}

func runAssets(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	unit, ref := normalizeMoneyUnit(args)
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "asset_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/assets/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		applyMoneyUnit(body, unit)
		return baseEnvelope("assets", dec, body, unit), nil, 1, nil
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
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	var path string
	mode := strArg(args, "mode")
	switch mode {
	case "reminders":
		path = "/api/v1/assets/reminders"
	case "counts":
		path = "/api/v1/assets/counts"
	case "summary":
		setIfNonEmpty(q, "status", strArg(args, "status"))
		path = "/api/v1/assets/summary"
	default:
		setIfNonEmpty(q, "status", strArg(args, "status"))
		setIfNonEmpty(q, "q", strArg(args, "q"))
		setIfNonEmpty(q, "from", from)
		setIfNonEmpty(q, "to", to)
		path = "/api/v1/assets"
	}
	_, body, refusal, err := d.GetJSON(ctx, caller, path+"?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	applyMoneyUnit(body, unit)
	env := baseEnvelope("assets", dec, body, unit)
	attachJalaliMeta(&env, from, to, "", "")
	if mode != "counts" && mode != "summary" {
		attachPaginationMeta(&env, body, page, pageSize)
	}
	return env, nil, countRows(body), nil
}
