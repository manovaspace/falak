package inventory

import "github.com/manovaspace/falak/apps/api/internal/platform/fieldconfig"

// FieldDefinition and OrgFieldConfig are the inventory module's view of the
// shared tenant field configuration (ADR-053).
type FieldDefinition = fieldconfig.FieldDefinition

type OrgFieldConfig = fieldconfig.OrgFieldConfig

// ValidateExtras rejects any key outside the organization's inventory
// allowlist.
func ValidateExtras(extras map[string]any, allowlist []FieldDefinition) error {
	return fieldconfig.ValidateExtras(extras, allowlist)
}
