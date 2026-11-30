package parties

import (
	"maps"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

var partySensitiveFieldRules = map[string]revisions.MaskMode{
	"national_code": revisions.MaskLast4,
	"card":          revisions.MaskLast4,
	"card_number":   revisions.MaskLast4,
	"iban":          revisions.MaskLast4,
}

func canUnmaskSensitiveFiber(c fiber.Ctx) bool {
	return identity.HasPermission(c, identity.PermPartiesSensitiveRead)
}

// MaskLast4 masks a sensitive identifier string to its last four runes.
func MaskLast4(value string) string {
	masked, _ := revisions.MaskValue(value, revisions.MaskLast4).(string)
	return masked
}

func maskOptionalLast4(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		empty := ""
		return &empty
	}
	masked := MaskLast4(trimmed)
	return &masked
}

// MaskParty returns a copy of p with national_code, card/iban payment details,
// and sensitive extras masked to last-4 when unmasked is false.
func MaskParty(p Party, unmasked bool) Party {
	if unmasked {
		return p
	}
	if p.NationalCode != nil {
		p.NationalCode = maskOptionalLast4(p.NationalCode)
	}
	if len(p.PaymentDetails) > 0 {
		p.PaymentDetails = MaskPaymentDetails(p.PaymentDetails, false)
	}
	if p.Extras != nil {
		p.Extras = revisions.MaskMap(p.Extras, partySensitiveFieldRules)
	}
	return p
}

// MaskParties applies MaskParty to every slice item.
func MaskParties(items []Party, unmasked bool) []Party {
	if unmasked || len(items) == 0 {
		return items
	}
	out := make([]Party, len(items))
	for i, item := range items {
		out[i] = MaskParty(item, false)
	}
	return out
}

// MaskPaymentDetail masks card and iban payment detail values to last-4 when
// unmasked is false. Account identifiers are non-sensitive here.
func MaskPaymentDetail(d PaymentDetail, unmasked bool) PaymentDetail {
	if unmasked {
		return d
	}
	if d.Kind == PaymentKindCard || d.Kind == PaymentKindIBAN {
		d.Value = MaskLast4(d.Value)
	}
	return d
}

// MaskPaymentDetails applies MaskPaymentDetail to every slice item.
func MaskPaymentDetails(items []PaymentDetail, unmasked bool) []PaymentDetail {
	if unmasked || len(items) == 0 {
		return items
	}
	out := make([]PaymentDetail, len(items))
	for i, item := range items {
		out[i] = MaskPaymentDetail(item, false)
	}
	return out
}

// MaskRevision masks national_code, card, iban, and conditional payment detail
// maps inside Snapshot, Changes, and Details when unmasked is false.
func MaskRevision(r Revision, unmasked bool) Revision {
	if unmasked {
		return r
	}
	if r.Snapshot != nil {
		r.Snapshot = maskRevisionMap(r.Snapshot)
	}
	if len(r.Changes) > 0 {
		masked := revisions.MaskChanges(r.Changes, partySensitiveFieldRules)
		for i, ch := range masked {
			masked[i].Before = maskRevisionValue(ch.Before)
			masked[i].After = maskRevisionValue(ch.After)
		}
		r.Changes = masked
	}
	if r.Details != nil {
		r.Details = maskRevisionMap(r.Details)
	}
	return r
}

func maskRevisionMap(src map[string]any) map[string]any {
	if src == nil {
		return nil
	}
	out := revisions.MaskMap(src, partySensitiveFieldRules)
	// Also mask conditional payment_detail records: {kind: "card"|"iban", value: "..."}
	if kind, ok := out["kind"].(string); ok && (kind == string(PaymentKindCard) || kind == string(PaymentKindIBAN)) {
		if _, hasVal := out["value"]; hasVal {
			out["value"] = revisions.MaskValue(out["value"], revisions.MaskLast4)
		}
	}
	for k, v := range out {
		if k == "value" {
			continue
		}
		out[k] = maskRevisionValue(v)
	}
	return out
}

func maskRevisionValue(val any) any {
	switch typed := val.(type) {
	case map[string]any:
		return maskRevisionMap(maps.Clone(typed))
	case []any:
		out := make([]any, len(typed))
		for i, item := range typed {
			out[i] = maskRevisionValue(item)
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(typed))
		for i, item := range typed {
			out[i] = maskRevisionMap(item)
		}
		return out
	default:
		return val
	}
}
