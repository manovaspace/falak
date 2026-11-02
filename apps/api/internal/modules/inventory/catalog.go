package inventory

import (
	"fmt"
	"regexp"
	"strings"
)

var locationCodePattern = regexp.MustCompile(`[^a-z0-9_]`)
var classZones = map[string]string{
	"perishable": "inventory_storage", "non_perishable": "inventory_storage", "controlled_access": "inventory_storage",
	"cold_line": "active_service", "hot_line": "active_service", "foh_station": "active_service",
	"chemical_hazardous": "operational_utility", "packaging_paper": "operational_utility", "hardware_ffe": "operational_utility",
}
var validUnits = map[string]bool{"each": true, "g": true, "kg": true, "ml": true, "l": true, "box": true, "pack": true, "portion": true}

func treeLabel(value, prefix string) string {
	label := locationCodePattern.ReplaceAllString(strings.ToLower(strings.TrimSpace(value)), "_")
	label = strings.Trim(label, "_")
	if label == "" || label[0] < 'a' || label[0] > 'z' {
		label = prefix + label
	}
	return label
}

func classifyDBError(err error) error {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "duplicate key") || strings.Contains(message, "unique constraint") {
		return fmt.Errorf("%w: duplicate code or slug", ErrConflict)
	}
	if strings.Contains(message, "foreign key constraint") {
		return fmt.Errorf("%w: referenced entity is missing or in use", ErrConflict)
	}
	return err
}
