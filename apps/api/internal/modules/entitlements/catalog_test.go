package entitlements_test

import (
	"testing"

	"github.com/manovaspace/falak/apps/api/internal/modules/entitlements"
)

// The launcher shows the catalog in this order, with these names and icons.
func TestCatalogListsEveryKnownModuleWithItsLauncherFields(t *testing.T) {
	want := []struct {
		key                   entitlements.Module
		nameFA, nameEN, icon  string
		descriptionFA, descEN string
	}{
		{entitlements.ModuleInventory, "انبار", "Inventory", "box",
			"موجودی، ورود و خروج، انتقال و شمارش", "Stock, receiving, transfers and counts"},
		{entitlements.ModuleFinance, "مالی", "Finance", "receipt",
			"خریدها، پرداخت‌ها و دسته‌های هزینه", "Expenses, payments and expense categories"},
		{entitlements.ModulePeople, "پرسنل", "People", "people",
			"حقوق، ارزیابی و پرونده کارکنان", "Payroll, KPIs and staff records"},
		{entitlements.ModuleSales, "فروش", "Sales", "store",
			"بستن روز، کانال‌های فروش و روش‌های پرداخت", "Day close, sales channels and payment methods"},
		{entitlements.ModuleAssets, "اموال و تجهیزات", "Assets", "box",
			"گروه‌ها، اموال، جابه‌جایی، وضعیت و تاریخچه", "Asset classes, tagged assets, moves, status and history"},
		{entitlements.ModuleImports, "درون‌ریزی", "Imports", "box",
			"دسته‌های درون‌ریزی، بازبینی ردیف‌ها و ثبت نهایی", "Import batches, line review and posting"},
	}
	entries := entitlements.Catalog()
	if len(entries) != len(want) {
		t.Fatalf("catalog has %d entries, want %d", len(entries), len(want))
	}
	for i, expected := range want {
		entry := entries[i]
		if entry.Key != expected.key || entry.NameFA != expected.nameFA || entry.NameEN != expected.nameEN ||
			entry.Icon != expected.icon || entry.DescriptionFA != expected.descriptionFA || entry.DescriptionEN != expected.descEN {
			t.Fatalf("catalog[%d] = %+v, want %+v", i, entry, expected)
		}
	}
}

func TestCatalogCoversEveryKnownModule(t *testing.T) {
	for _, module := range entitlements.ModuleNames() {
		if _, ok := entitlements.DescriptorFor(module); !ok {
			t.Fatalf("module %s has no catalog entry", module)
		}
	}
	if _, ok := entitlements.DescriptorFor(entitlements.Module("nope")); ok {
		t.Fatal("DescriptorFor returned an entry for an unknown module")
	}
}

// Catalog returns a copy, so a caller cannot reorder the launcher.
func TestCatalogReturnsACopy(t *testing.T) {
	entries := entitlements.Catalog()
	entries[0].NameEN = "changed"
	if entitlements.Catalog()[0].NameEN != "Inventory" {
		t.Fatal("Catalog shares its backing array with the caller")
	}
}
