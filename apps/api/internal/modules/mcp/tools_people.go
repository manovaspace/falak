package mcp

import (
	"context"
	"net/url"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

func runPeoplePayslips(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	unit, ref := normalizeMoneyUnit(args)
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "payslip_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/people/payslips/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		applyMoneyUnit(body, unit)
		return baseEnvelope("people_payslips", dec, body, unit), nil, 1, nil
	}
	period, ref := normalizePeriodArg(args, "period", true)
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	q := url.Values{}
	q.Set("period", period)
	setIfNonEmpty(q, "site_id", strArg(args, "site_id"))
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/people/payslips?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	if strArg(args, "mode") == "summary" {
		summary := summarizePayslips(period, body)
		applyMoneyUnit(summary, unit)
		env := baseEnvelope("people_payslips", dec, summary, unit)
		attachJalaliMeta(&env, "", "", "", period)
		return env, nil, countRows(body), nil
	}
	applyMoneyUnit(body, unit)
	env := baseEnvelope("people_payslips", dec, body, unit)
	attachJalaliMeta(&env, "", "", "", period)
	attachPaginationMeta(&env, body, 1, 0)
	return env, nil, countRows(body), nil
}

func summarizePayslips(period string, body any) map[string]any {
	var items []any
	switch v := body.(type) {
	case []any:
		items = v
	case map[string]any:
		if arr, ok := v["items"].([]any); ok {
			items = arr
		}
	}
	var grossTotal, allowanceTotal, bonusTotal, deductionTotal, netTotal float64
	byStatus := make(map[string]map[string]any)
	for _, raw := range items {
		obj, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		g, _ := jsonNumberToFloat(obj["gross_minor_units"])
		a, _ := jsonNumberToFloat(obj["allowance_minor_units"])
		b, _ := jsonNumberToFloat(obj["kpi_bonus_minor_units"])
		d, _ := jsonNumberToFloat(obj["deduction_minor_units"])
		n, _ := jsonNumberToFloat(obj["net_minor_units"])
		grossTotal += g
		allowanceTotal += a
		bonusTotal += b
		deductionTotal += d
		netTotal += n

		st, _ := obj["status"].(string)
		if st == "" {
			st = "unknown"
		}
		bucket, exists := byStatus[st]
		if !exists {
			bucket = map[string]any{"count": 0, "net_minor_units": int64(0), "gross_minor_units": int64(0)}
			byStatus[st] = bucket
		}
		bucket["count"] = bucket["count"].(int) + 1
		bucket["net_minor_units"] = bucket["net_minor_units"].(int64) + int64(n)
		bucket["gross_minor_units"] = bucket["gross_minor_units"].(int64) + int64(g)
	}
	return map[string]any{
		"period":                period,
		"payslip_count":         len(items),
		"gross_minor_units":     int64(grossTotal),
		"allowance_minor_units": int64(allowanceTotal),
		"kpi_bonus_minor_units": int64(bonusTotal),
		"deduction_minor_units": int64(deductionTotal),
		"net_minor_units":       int64(netTotal),
		"by_status":             byStatus,
	}
}

func runPeopleWorkLogs(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	period, ref := normalizePeriodArg(args, "period", true)
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	q := url.Values{}
	q.Set("period", period)
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/people/work-logs?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("people_work_logs", dec, body, "")
	attachJalaliMeta(&env, "", "", "", period)
	return env, nil, countRows(body), nil
}
