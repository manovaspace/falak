package mcp

import (
	"context"
	"net/url"
	"strconv"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

func buildTehranCalendar(now time.Time) map[string]any {
	tehranNow := now.In(jalali.Tehran)
	todayJ := jalali.DateOf(tehranNow)
	curMonth := jalali.MonthOf(tehranNow)
	prevMonth := jalali.Month{Year: curMonth.Year, Month: curMonth.Month - 1}
	if prevMonth.Month < 1 {
		prevMonth = jalali.Month{Year: curMonth.Year - 1, Month: 12}
	}
	weekFrom, weekTo := jalali.WeekBounds(tehranNow)
	lastWeekFrom := weekFrom.AddDate(0, 0, -7)
	lastWeekTo := weekTo.AddDate(0, 0, -7)
	curMonthEnd := curMonth.EndExclusive().AddDate(0, 0, -1)
	prevMonthEnd := prevMonth.EndExclusive().AddDate(0, 0, -1)

	return map[string]any{
		"timezone":              "Asia/Tehran",
		"today_gregorian":       tehranNow.Format("2006-01-02"),
		"today_jalali":          todayJ.Key(),
		"today_jalali_label_fa": jalali.WeekdayNameFA(tehranNow.Weekday()) + " " + jalali.FormatDateFA(tehranNow),
		"current_jalali_month":  curMonth.Key(),
		"current_week_from":     weekFrom.Format("2006-01-02"),
		"current_week_to":       weekTo.Format("2006-01-02"),
		"last_week_from":        lastWeekFrom.Format("2006-01-02"),
		"last_week_to":          lastWeekTo.Format("2006-01-02"),
		"current_month_from":    curMonth.Start().Format("2006-01-02"),
		"current_month_to":      curMonthEnd.Format("2006-01-02"),
		"last_month_from":       prevMonth.Start().Format("2006-01-02"),
		"last_month_to":         prevMonthEnd.Format("2006-01-02"),
	}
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
		"calendar":     buildTehranCalendar(time.Now()),
		"mcp": map[string]any{
			"client_id":     dec.ClientID,
			"connection_id": dec.ConnectionID,
			"scopes":        dec.TokenScopes,
		},
	}
	if d != nil && d.System.Service != "" {
		data["system"] = d.System
	}
	return baseEnvelope("whoami", dec, data, ""), nil, 1, nil
}

func runOrgPlan(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, _ map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/plan")
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("org_plan", dec, body, ""), nil, 1, nil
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
	_, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "q", strArg(args, "q"))
	setIfNonEmpty(q, "role", strArg(args, "role"))
	setIfNonEmpty(q, "type", strArg(args, "kind"))
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	q.Set("limit", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/parties/lookup?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("find_party", dec, body, "")
	attachPaginationMeta(&env, body, 1, pageSize)
	return env, nil, countRows(body), nil
}

func runListSites(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "site_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/structure/sites/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("list_sites", dec, body, ""), nil, 1, nil
	}
	q := url.Values{}
	if inc, ok := boolArg(args, "include_inactive"); ok {
		q.Set("include_inactive", strconv.FormatBool(inc))
	}
	path := "/api/v1/structure/sites"
	if enc := q.Encode(); enc != "" {
		path += "?" + enc
	}
	_, body, refusal, err := d.GetJSON(ctx, caller, path)
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("list_sites", dec, body, ""), nil, countRows(body), nil
}

func runListLocations(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "location_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/locations/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("list_locations", dec, body, ""), nil, 1, nil
	}
	page, pageSize := clampPage(args)
	q := url.Values{}
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	setIfNonEmpty(q, "q", strArg(args, "q"))
	if active, ok := boolArg(args, "is_active"); ok {
		q.Set("is_active", strconv.FormatBool(active))
	}
	q.Set("page", strconv.Itoa(page))
	q.Set("page_size", strconv.Itoa(pageSize))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/locations?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	return baseEnvelope("list_locations", dec, body, ""), nil, countRows(body), nil
}
