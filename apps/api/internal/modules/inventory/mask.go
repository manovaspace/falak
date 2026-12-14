package inventory

import (
	"context"
	"maps"
	"strings"

	"github.com/manovaspace/falak/apps/api/internal/models"
	"github.com/manovaspace/falak/apps/api/internal/modules/identity"
	"github.com/manovaspace/falak/apps/api/internal/platform/revisions"
)

var inventoryCostFieldRules = map[string]revisions.MaskMode{
	"cost":           revisions.MaskOmit,
	"unit_cost":      revisions.MaskOmit,
	"cost_per_unit":  revisions.MaskOmit,
	"supplier_price": revisions.MaskOmit,
	"purchase_price": revisions.MaskOmit,
	"last_cost":      revisions.MaskOmit,
	"average_cost":   revisions.MaskOmit,
	"avg_cost":       revisions.MaskOmit,
	"cost_price":     revisions.MaskOmit,
	"unit_price":     revisions.MaskOmit,
	"total_price":    revisions.MaskOmit,
	"price":          revisions.MaskOmit,
	"supplier_cost":  revisions.MaskOmit,
}

func isInventoryCostKey(key string) bool {
	_, ok := inventoryCostFieldRules[strings.ToLower(strings.TrimSpace(key))]
	return ok
}

func canReadInventoryCost(ctx context.Context) bool {
	if !identity.HasAuthorization(ctx) {
		return false
	}
	if allowed, err := identity.ContextHasPermission(ctx, identity.PermInventoryCostRead); err == nil && allowed {
		return true
	}
	if all, ids, err := identity.AllowedSites(ctx, identity.PermInventoryCostRead); err == nil && (all || len(ids) > 0) {
		return true
	}
	if all, ids, err := identity.AllowedLocations(ctx, identity.PermInventoryCostRead); err == nil && (all || len(ids) > 0) {
		return true
	}
	return false
}

func extrasHasCostKey(extras map[string]any) bool {
	for k := range extras {
		if isInventoryCostKey(k) {
			return true
		}
	}
	return false
}

func maskItemExtrasMap(extras map[string]any) map[string]any {
	if extras == nil {
		return nil
	}
	out := make(map[string]any, len(extras))
	for k, v := range extras {
		if isInventoryCostKey(k) {
			continue
		}
		out[k] = v
	}
	return out
}

func maskItemForCaller(item models.Item, canReadCost bool) models.Item {
	if canReadCost || item.Extras == nil {
		return item
	}
	item.Extras = maskItemExtrasMap(item.Extras)
	return item
}

func maskItemsForCaller(items []models.Item, canReadCost bool) []models.Item {
	if canReadCost || len(items) == 0 {
		return items
	}
	out := make([]models.Item, len(items))
	for i, item := range items {
		out[i] = maskItemForCaller(item, false)
	}
	return out
}

func filterFieldConfigForCaller(cfg OrgFieldConfig, canReadCost bool) OrgFieldConfig {
	if canReadCost || len(cfg.Fields) == 0 {
		return cfg
	}
	filtered := make([]FieldDefinition, 0, len(cfg.Fields))
	for _, def := range cfg.Fields {
		if isInventoryCostKey(def.Key) {
			continue
		}
		filtered = append(filtered, def)
	}
	cfg.Fields = filtered
	return cfg
}

func mergePreservedCostExtras(inputExtras, existingExtras map[string]any) map[string]any {
	if len(existingExtras) == 0 {
		return inputExtras
	}
	var merged map[string]any
	for k, v := range existingExtras {
		if !isInventoryCostKey(k) {
			continue
		}
		if merged == nil {
			merged = make(map[string]any, len(inputExtras)+len(existingExtras))
			maps.Copy(merged, inputExtras)
		}
		merged[k] = v
	}
	if merged != nil {
		return merged
	}
	return inputExtras
}
