package identity

import (
	authorization "github.com/manovaspace/orbit-auth/authorization"
)

// Field group visibility/editability states exposed in CapabilityManifest.Fields (IAM §7).
const (
	FieldStateHidden   = "hidden"
	FieldStateMasked   = "masked"
	FieldStateReadOnly = "read_only"
	FieldStateEditable = "editable"
)

const (
	permAssetsCostRead = authorization.Permission("assets.cost.read")
	permAssetsWrite    = authorization.Permission("assets.write")
)

func buildModuleSets(enabledModules, switchableModules []string) (enabledSet, switchableSet map[string]bool) {
	if enabledModules == nil || len(switchableModules) == 0 {
		return nil, nil
	}
	enabledSet = make(map[string]bool, len(enabledModules))
	for _, m := range enabledModules {
		enabledSet[m] = true
	}
	switchableSet = make(map[string]bool, len(switchableModules))
	for _, m := range switchableModules {
		switchableSet[m] = true
	}
	return enabledSet, switchableSet
}

func fieldModuleActive(module string, enabledSet, switchableSet map[string]bool) bool {
	if switchableSet == nil {
		return true
	}
	if switchableSet[module] {
		return enabledSet[module]
	}
	return true
}

// resolveFieldCapabilities computes each field group's UI/API state from the
// caller's resolved permissions and enabled modules (IAM §7 & §8).
func resolveFieldCapabilities(perms map[string]PermissionCapability, enabledSet, switchableSet map[string]bool) map[string]string {
	has := func(p authorization.Permission) bool {
		_, ok := perms[string(p)]
		return ok
	}

	fields := make(map[string]string)

	if fieldModuleActive("inventory", enabledSet, switchableSet) {
		state := FieldStateHidden
		if has(PermInventoryCostRead) {
			if has(PermInventoryCatalogManage) {
				state = FieldStateEditable
			} else {
				state = FieldStateReadOnly
			}
		}
		fields["inventory.items.cost"] = state
		fields["inventory.supplier_prices"] = state
	}

	// parties is core (always enabled).
	nationalCodeState := FieldStateHidden
	if has(PermPartiesRead) {
		switch {
		case !has(PermPartiesSensitiveRead):
			nationalCodeState = FieldStateMasked
		case has(PermPartiesWrite):
			nationalCodeState = FieldStateEditable
		default:
			nationalCodeState = FieldStateReadOnly
		}
	}
	fields["parties.national_code"] = nationalCodeState

	paymentState := FieldStateHidden
	if has(PermPartiesRead) || has(PermFinanceAccountsRead) {
		switch {
		case !has(PermPartiesSensitiveRead):
			paymentState = FieldStateMasked
		case has(PermPartiesPaymentDetailsManage) || has(PermFinanceAccountsManage):
			paymentState = FieldStateEditable
		default:
			paymentState = FieldStateReadOnly
		}
	}
	fields["parties.card_number"] = paymentState
	fields["parties.iban"] = paymentState

	if fieldModuleActive("people", enabledSet, switchableSet) {
		state := FieldStateHidden
		if has(PermPeoplePayrollRead) {
			if has(PermPeopleManage) {
				state = FieldStateEditable
			} else {
				state = FieldStateReadOnly
			}
		}
		fields["people.payroll"] = state
	}

	if fieldModuleActive("finance", enabledSet, switchableSet) {
		state := FieldStateHidden
		if has(PermPeoplePayrollRead) && (has(PermFinanceEntriesRead) || has(PermFinanceEntriesReadOwn)) {
			if has(PermFinanceEntriesWrite) {
				state = FieldStateEditable
			} else {
				state = FieldStateReadOnly
			}
		}
		fields["finance.payroll_entries"] = state
	}

	// Future M5 assets module: included only when the organization enables assets.
	if enabledSet["assets"] {
		state := FieldStateHidden
		if has(permAssetsCostRead) {
			if has(permAssetsWrite) {
				state = FieldStateEditable
			} else {
				state = FieldStateReadOnly
			}
		}
		fields["assets.cost"] = state
	}

	return fields
}
