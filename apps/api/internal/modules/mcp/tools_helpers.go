package mcp

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/jalali"
)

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
		Data:                data,
	}
	if unit != "" {
		env.CurrencyUnit = unit
		env.MoneyUnitsNote = "Report display amounts are expressed in " + unit + "; raw *_minor_units fields are integer IRR (1 TOMAN = 10 IRR)."
	} else {
		env.MoneyUnitsNote = "All *_minor_units fields are integer IRR (1 TOMAN = 10 IRR)."
	}
	return env
}

func attachJalaliMeta(env *DataEnvelope, from, to, at, period string) {
	if env == nil {
		return
	}
	jc := map[string]string{}
	if j := gregorianKeyToJalali(from); j != "" {
		jc["from_jalali"] = j
	}
	if j := gregorianKeyToJalali(to); j != "" {
		jc["to_jalali"] = j
	}
	if j := gregorianKeyToJalali(at); j != "" {
		jc["at_jalali"] = j
	}
	if period != "" {
		if m, ok := jalali.ParseKey(period); ok {
			jc["period_jalali"] = m.Key()
			jc["period_label_fa"] = jalali.MonthNameFA(m.Month) + " " + jalali.FoldDigits(strconv.Itoa(m.Year))
		}
	}
	if len(jc) == 0 {
		return
	}
	if env.Meta == nil {
		env.Meta = make(map[string]any, 1)
	}
	env.Meta["jalali_context"] = jc
}

func gregorianKeyToJalali(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) < 10 {
		return ""
	}
	t, err := time.Parse("2006-01-02", s[:10])
	if err != nil {
		return ""
	}
	return jalali.DateOf(t.In(jalali.Tehran)).Key()
}

// normalizeDateArg accepts either Gregorian YYYY-MM-DD or Jalali YYYY-MM-DD / YYYY/MM/DD
// (with Persian, Arabic-Indic, or ASCII digits) and returns canonical Gregorian YYYY-MM-DD.
func normalizeDateArg(args map[string]any, key string) (string, *RefusalPayload) {
	raw := strArg(args, key)
	if raw == "" {
		return "", nil
	}
	folded := strings.ReplaceAll(strings.TrimSpace(jalali.FoldDigits(raw)), "/", "-")
	if len(folded) >= 10 {
		if t, err := time.Parse(time.RFC3339, folded); err == nil && key == "at" {
			return t.Format(time.RFC3339), nil
		}
	}
	if len(folded) == 10 && folded[4] == '-' && folded[7] == '-' {
		year, err := strconv.Atoi(folded[:4])
		if err == nil && year >= 1300 && year <= 1599 {
			jd, jerr := jalali.ParseDateKey(folded)
			if jerr != nil {
				return "", &RefusalPayload{
					Code:    "invalid_date",
					Reason:  "invalid_jalali_date",
					Message: fmt.Sprintf("invalid Jalali date for %q (%q): expected YYYY-MM-DD such as 1405-09-24", key, raw),
				}
			}
			g, gerr := jd.Gregorian()
			if gerr != nil {
				return "", &RefusalPayload{
					Code:    "invalid_date",
					Reason:  "invalid_jalali_date",
					Message: fmt.Sprintf("invalid Jalali date for %q (%q)", key, raw),
				}
			}
			return g.Format("2006-01-02"), nil
		}
		if _, err := time.Parse("2006-01-02", folded); err == nil {
			return folded, nil
		}
	}
	return "", &RefusalPayload{
		Code:    "invalid_date",
		Reason:  "invalid_date",
		Message: fmt.Sprintf("invalid date for %q (%q): expected Gregorian or Jalali YYYY-MM-DD (e.g. 2026-12-15 or 1405-09-24)", key, raw),
	}
}

// normalizePeriodArg accepts Jalali YYYY-MM or YYYY/MM (with Persian/Arabic-Indic/ASCII digits).
func normalizePeriodArg(args map[string]any, key string, required bool) (string, *RefusalPayload) {
	raw := strArg(args, key)
	if raw == "" {
		if required {
			return "", &RefusalPayload{
				Code:    "invalid_query",
				Reason:  "missing_period",
				Message: fmt.Sprintf("%q is required in Jalali YYYY-MM format (e.g. 1405-09)", key),
			}
		}
		return "", nil
	}
	norm := strings.ReplaceAll(strings.TrimSpace(jalali.FoldDigits(raw)), "/", "-")
	m, ok := jalali.ParseKey(norm)
	if !ok {
		return "", &RefusalPayload{
			Code:    "invalid_date",
			Reason:  "invalid_period",
			Message: fmt.Sprintf("invalid period for %q (%q): expected Jalali YYYY-MM such as 1405-09", key, raw),
		}
	}
	return m.Key(), nil
}

// stripBiDiControls removes invisible Unicode BiDi override/isolate control
// characters that can spoof RTL display or hide prompt-injection boundaries.
func stripBiDiControls(s string) string {
	return strings.Map(func(r rune) rune {
		if (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) {
			return -1
		}
		return r
	}, s)
}

func setIfNonEmpty(q url.Values, key, val string) {
	if strings.TrimSpace(val) != "" {
		q.Set(key, strings.TrimSpace(val))
	}
}

func countRows(body any) int {
	if body == nil {
		return 0
	}
	if arr, ok := body.([]any); ok {
		return len(arr)
	}
	m, ok := body.(map[string]any)
	if !ok {
		return 1
	}
	for _, key := range []string{
		"items", "accounts", "entries", "rows", "categories", "balances",
		"movements", "cheques", "assets", "payslips", "work_logs",
		"sites", "locations", "drafts", "discrepancies", "parties", "groups",
	} {
		if arr, ok := m[key].([]any); ok {
			return len(arr)
		}
	}
	return 1
}

func normalizeMoneyUnit(args map[string]any) (string, *RefusalPayload) {
	raw := strings.ToUpper(strings.TrimSpace(strArg(args, "unit")))
	if raw == "" {
		return "TOMAN", nil
	}
	if raw != "TOMAN" && raw != "IRR" {
		return "", &RefusalPayload{
			Code:    "invalid_unit",
			Reason:  "unit must be TOMAN or IRR",
			Message: "unit must be TOMAN or IRR",
		}
	}
	return raw, nil
}

func attachPaginationMeta(env *DataEnvelope, body any, requestedPage, requestedPageSize int) {
	if env == nil || body == nil {
		return
	}
	if arr, ok := body.([]any); ok {
		n := len(arr)
		if env.Meta == nil {
			env.Meta = make(map[string]any, 1)
		}
		env.Meta["pagination"] = map[string]any{
			"page":      1,
			"page_size": n,
			"total":     n,
			"has_more":  false,
		}
		return
	}
	m, ok := body.(map[string]any)
	if !ok {
		return
	}
	totalVal, hasTotal := jsonNumberToInt(m["total"])
	if !hasTotal {
		// Unpaginated wrapped list (e.g. items/accounts/balances without total)
		for _, key := range []string{"items", "accounts", "entries", "rows", "categories", "balances", "movements", "cheques", "assets", "payslips", "work_logs", "sites", "locations", "drafts", "discrepancies", "parties"} {
			if arr, ok := m[key].([]any); ok {
				n := len(arr)
				if env.Meta == nil {
					env.Meta = make(map[string]any, 1)
				}
				env.Meta["pagination"] = map[string]any{
					"page":      1,
					"page_size": n,
					"total":     n,
					"has_more":  false,
				}
				return
			}
		}
		return
	}
	page, hasPage := jsonNumberToInt(m["page"])
	if !hasPage || page <= 0 {
		page = requestedPage
		if page <= 0 {
			page = 1
		}
	}
	pageSize, hasPageSize := jsonNumberToInt(m["page_size"])
	if !hasPageSize || pageSize <= 0 {
		pageSize = requestedPageSize
		if pageSize <= 0 {
			pageSize = DefaultPageSize
		}
	}
	if env.Meta == nil {
		env.Meta = make(map[string]any, 1)
	}
	env.Meta["pagination"] = map[string]any{
		"page":      page,
		"page_size": pageSize,
		"total":     totalVal,
		"has_more":  (page * pageSize) < totalVal,
	}
}

func jsonNumberToInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		return int(n), true
	default:
		return 0, false
	}
}

func applyMoneyUnit(body any, unit string) {
	if body == nil {
		return
	}
	if unit == "" {
		unit = "TOMAN"
	}
	switch v := body.(type) {
	case []any:
		for _, item := range v {
			applyMoneyUnit(item, unit)
		}
	case map[string]any:
		cur, _ := v["currency"].(string)
		isIRR := cur == "" || strings.EqualFold(cur, "IRR")
		if isIRR {
			added := false
			for k, raw := range v {
				var prefix string
				switch {
				case strings.HasSuffix(k, "_minor_units"):
					prefix = strings.TrimSuffix(k, "_minor_units")
				case strings.HasSuffix(k, "_minor"):
					prefix = strings.TrimSuffix(k, "_minor")
				default:
					continue
				}
				num, ok := jsonNumberToFloat(raw)
				if !ok {
					continue
				}
				if unit == "TOMAN" {
					toman := num / 10.0
					if math.Abs(toman-math.Round(toman)) < 1e-9 {
						v[prefix+"_display"] = int64(math.Round(toman))
					} else {
						v[prefix+"_display"] = toman
					}
				} else {
					v[prefix+"_display"] = int64(math.Round(num))
				}
				added = true
			}
			if added {
				v["display_unit"] = unit
			}
		}
		for _, child := range v {
			switch child.(type) {
			case map[string]any, []any:
				applyMoneyUnit(child, unit)
			}
		}
	}
}

func jsonNumberToFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case string:
		s := strings.TrimSpace(n)
		if s == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0, false
		}
		return f, true
	default:
		return 0, false
	}
}

func parseDraftAmount(args map[string]any) (toman int64, minorIRR int64, err error) {
	unit := strings.ToUpper(strings.TrimSpace(strArg(args, "unit")))
	if unit != "TOMAN" && unit != "IRR" {
		return 0, 0, fmt.Errorf("unit must be TOMAN or IRR")
	}
	if args == nil {
		return 0, 0, fmt.Errorf("amount is required")
	}
	raw, ok := args["amount"]
	if !ok || raw == nil {
		return 0, 0, fmt.Errorf("amount is required")
	}
	var val float64
	switch v := raw.(type) {
	case float64:
		val = v
	case int64:
		val = float64(v)
	case int:
		val = float64(v)
	case string:
		cleaned := strings.NewReplacer(",", "", "٬", "", "_", "", " ", "").Replace(jalali.FoldDigits(strings.TrimSpace(v)))
		parsed, perr := strconv.ParseFloat(cleaned, 64)
		if perr != nil {
			return 0, 0, fmt.Errorf("amount must be a positive number")
		}
		val = parsed
	default:
		return 0, 0, fmt.Errorf("amount must be a positive number")
	}
	if math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return 0, 0, fmt.Errorf("amount must be greater than zero")
	}
	if unit == "TOMAN" {
		rounded := math.Round(val)
		if math.Abs(val-rounded) > 1e-6 || rounded > 1e14 {
			return 0, 0, fmt.Errorf("TOMAN amount must be a positive whole number")
		}
		toman = int64(rounded)
		return toman, toman * 10, nil
	}
	rounded := math.Round(val)
	if math.Abs(val-rounded) > 1e-6 || rounded > 1e15 {
		return 0, 0, fmt.Errorf("IRR amount must be a positive whole number")
	}
	minorIRR = int64(rounded)
	if minorIRR%10 != 0 {
		return 0, 0, fmt.Errorf("IRR amount for expense draft must be a multiple of 10 rials")
	}
	return minorIRR / 10, minorIRR, nil
}
