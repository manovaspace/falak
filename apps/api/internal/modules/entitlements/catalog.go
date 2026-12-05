package entitlements

// Descriptor is one catalog entry: what the tenant launcher shows for a module.
// The Persian and English names and descriptions are shown as written; the
// icon is a key the web maps to its icon set.
type Descriptor struct {
	Key           Module
	NameFA        string
	NameEN        string
	DescriptionFA string
	DescriptionEN string
	Icon          string
}

// catalog lists every module this build knows, in the order the launcher shows
// them. A module without an entry here is not offered in the launcher.
var catalog = []Descriptor{
	{
		Key:           ModuleInventory,
		NameFA:        "انبار",
		NameEN:        "Inventory",
		DescriptionFA: "موجودی، ورود و خروج، انتقال و شمارش",
		DescriptionEN: "Stock, receiving, transfers and counts",
		Icon:          "box",
	},
	{
		Key:           ModuleFinance,
		NameFA:        "مالی",
		NameEN:        "Finance",
		DescriptionFA: "خریدها، پرداخت‌ها و دسته‌های هزینه",
		DescriptionEN: "Expenses, payments and expense categories",
		Icon:          "receipt",
	},
	{
		Key:           ModulePeople,
		NameFA:        "پرسنل",
		NameEN:        "People",
		DescriptionFA: "حقوق، ارزیابی و پرونده کارکنان",
		DescriptionEN: "Payroll, KPIs and staff records",
		Icon:          "people",
	},
	{
		Key:           ModuleSales,
		NameFA:        "فروش",
		NameEN:        "Sales",
		DescriptionFA: "بستن روز، کانال‌های فروش و روش‌های پرداخت",
		DescriptionEN: "Day close, sales channels and payment methods",
		Icon:          "store",
	},
	{
		Key:           ModuleAssets,
		NameFA:        "اموال و تجهیزات",
		NameEN:        "Assets",
		DescriptionFA: "گروه‌ها، اموال، جابه‌جایی، وضعیت و تاریخچه",
		DescriptionEN: "Asset classes, tagged assets, moves, status and history",
		Icon:          "box",
	},
	{
		Key:           ModuleImports,
		NameFA:        "درون‌ریزی",
		NameEN:        "Imports",
		DescriptionFA: "دسته‌های درون‌ریزی، بازبینی ردیف‌ها و ثبت نهایی",
		DescriptionEN: "Import batches, line review and posting",
		Icon:          "box",
	},
}

// Catalog returns the launcher entries in display order. The slice is a copy.
func Catalog() []Descriptor {
	entries := make([]Descriptor, len(catalog))
	copy(entries, catalog)
	return entries
}

// DescriptorFor returns the catalog entry for one module, and false when the
// module has none.
func DescriptorFor(module Module) (Descriptor, bool) {
	for _, entry := range catalog {
		if entry.Key == module {
			return entry, true
		}
	}
	return Descriptor{}, false
}
