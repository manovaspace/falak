package mcp

import (
	"context"
	"net/url"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
)

func runPeoplePayslips(ctx context.Context, d *InternalDispatcher, dec identity.MCPAuthDecision, args map[string]any) (DataEnvelope, *RefusalPayload, int, error) {
	caller := CallContext{Subject: dec.Subject, OrgID: dec.OrgID, ClientID: dec.ClientID}
	if id := strArg(args, "payslip_id"); id != "" {
		_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/people/payslips/"+url.PathEscape(id))
		if err != nil || refusal != nil {
			return DataEnvelope{}, refusal, 0, err
		}
		return baseEnvelope("people_payslips", dec, body, ""), nil, 1, nil
	}
	period, ref := normalizePeriodArg(args, "period", true)
	if ref != nil {
		return DataEnvelope{}, ref, 0, nil
	}
	q := url.Values{}
	q.Set("period", period)
	_, body, refusal, err := d.GetJSON(ctx, caller, "/api/v1/people/payslips?"+q.Encode())
	if err != nil || refusal != nil {
		return DataEnvelope{}, refusal, 0, err
	}
	env := baseEnvelope("people_payslips", dec, body, "")
	attachJalaliMeta(&env, "", "", "", period)
	return env, nil, countRows(body), nil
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
