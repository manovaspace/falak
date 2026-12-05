package entitlements

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// Module is one switchable product area.
type Module string

const (
	// ModuleInventory is stock, catalog and movements.
	ModuleInventory Module = "inventory"
	// ModuleFinance is expenses today and the finance area later.
	ModuleFinance Module = "finance"
	// ModulePeople is payroll and KPI records. It is a subscription of its own
	// and is not part of DEFAULT_MODULES.
	ModulePeople Module = "people"
	// ModuleSales is sales channels, payment methods and day close.
	ModuleSales Module = "sales"
	// ModuleAssets is equipment and fixed assets: classes, tagged assets, moves,
	// status and history. It is sold separately or bundled, and turning it off
	// leaves inventory and finance untouched.
	ModuleAssets Module = "assets"
	// ModuleImports is the import pipeline: batches of staged lines that a person
	// reviews (manovaspace/falak#832). It is off by default (not in DEFAULT_MODULES); a plan or operator turns it on.
	ModuleImports Module = "imports"
)

// ErrUnknownModule is returned when an operator names a module this build does
// not know.
var ErrUnknownModule = errors.New("unknown module")

var knownModules = []Module{ModuleInventory, ModuleFinance, ModulePeople, ModuleSales, ModuleAssets, ModuleImports}

// Entitlements answers whether one organization has one module enabled. The
// first strategy is in-process; an HTTP strategy waits until a split service
// needs it.
type Entitlements interface {
	Enabled(ctx context.Context, orgID uuid.UUID, module Module) (bool, error)
}

// AllEnabled is the permissive strategy used when a process has no
// entitlement store wired, for example a contract test that only exercises the
// route table.
type AllEnabled struct{}

// Enabled reports every module as enabled.
func (AllEnabled) Enabled(context.Context, uuid.UUID, Module) (bool, error) {
	return true, nil
}

// ModuleNames returns the modules this build knows, in the order the session
// response lists them.
func ModuleNames() []Module {
	names := make([]Module, len(knownModules))
	copy(names, knownModules)
	return names
}

// ValidModuleList returns the operator-facing list of module names.
func ValidModuleList() string {
	names := make([]string, len(knownModules))
	for i, module := range knownModules {
		names[i] = string(module)
	}
	return strings.Join(names, ", ")
}

// ParseModule accepts the operator-facing module name. Unknown names are an
// error, and the error names the valid modules.
func ParseModule(raw string) (Module, error) {
	normalized := Module(strings.ToLower(strings.TrimSpace(raw)))
	for _, module := range knownModules {
		if normalized == module {
			return module, nil
		}
	}
	return "", fmt.Errorf("%w %q; valid modules: %s", ErrUnknownModule, strings.TrimSpace(raw), ValidModuleList())
}

// EnabledNames lists the enabled module names for one organization. The
// session response uses it so the web app can hide menus.
func EnabledNames(ctx context.Context, entitlements Entitlements, orgID uuid.UUID) ([]string, error) {
	names := make([]string, 0, len(knownModules))
	if entitlements == nil {
		return names, nil
	}
	for _, module := range knownModules {
		enabled, err := entitlements.Enabled(ctx, orgID, module)
		if err != nil {
			return nil, err
		}
		if enabled {
			names = append(names, string(module))
		}
	}
	return names, nil
}
