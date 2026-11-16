import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { pageSlice } from "../lib/list";

const createTestStore = () => ({
  categories: [
    { id: "c1", name: { fa: "پروتئین", en: "Protein" }, active: true },
    { id: "c2", name: { fa: "مواد اولیه", en: "Ingredients" }, active: true },
    { id: "c3", name: { fa: "نظافت", en: "Cleaning" }, active: true },
    { id: "c4", name: { fa: "ملزومات", en: "Supplies" }, active: true },
  ],
  locations: [
    { id: "l1", name: { fa: "انبار اصلی", en: "Main storage" }, active: true },
    { id: "l2", name: { fa: "آشپزخانه", en: "Kitchen" }, active: true },
    { id: "l3", name: { fa: "سردخانه", en: "Cold room" }, active: true },
    { id: "l4", name: { fa: "سالن", en: "Dining area" }, active: true },
  ],
  items: Array.from({ length: 23 }, (_, i) => ({
    id: `i${i + 1}`,
    name: { fa: `کالا ${i + 1}`, en: `Item ${i + 1}` },
    categoryId: "c1",
    unit: "kg" as const,
    condition: "ambient" as const,
    glyph: "IT",
    color: "gold",
    active: true,
  })),
});

const inventoryDir = path.resolve(__dirname, "./inventory");
const inventoryFiles = [
  "InventoryPage.tsx",
  ...fs
    .readdirSync(inventoryDir)
    .filter((file) => file.endsWith(".tsx") && !file.endsWith(".test.tsx"))
    .sort()
    .map((file) => `inventory/${file}`),
];

function readInventory(file: string): string {
  return fs.readFileSync(path.resolve(__dirname, file), "utf-8");
}

describe("InventoryPage server list", () => {
  const content = inventoryFiles.map((file) => readInventory(file)).join("\n");
  const labels = fs.readFileSync(
    path.resolve(__dirname, "../lib/inventory-labels.ts"),
    "utf-8",
  );

  it("renders the shared ListResults contract in pages mode", () => {
    assert.ok(
      content.includes("<ListResults"),
      "InventoryPage must use ListResults for both tabs",
    );
    assert.ok(
      content.includes('mode="pages"'),
      "InventoryPage must use discrete pages, not load-more",
    );
    assert.ok(
      content.includes('storageKey="inventory.items"') &&
        content.includes('storageKey="inventory.locations"'),
      "Each tab must keep its own persisted page size",
    );
    assert.ok(
      !content.includes("EntityPagination") &&
        !content.includes("paginatedItems") &&
        !content.includes("pageSize = 15"),
      "The old 15-row client-side paging must be gone",
    );
  });

  it("asks the server for q, page and page_size", () => {
    assert.ok(
      content.includes("useInventoryItemsPage") &&
        content.includes("useInventoryLocationsPage"),
      "Both tabs must read a server page",
    );
    assert.ok(
      !content.includes("matchingQueryItems") &&
        !content.includes("safePage = Math.min"),
      "Filtering and slicing must not happen over a fetched dump",
    );
  });

  it("takes the header count from the server total, never the loaded rows", () => {
    assert.ok(
      content.includes("total={itemsPage.total}") &&
        content.includes("total={locationsPage.total}"),
      "ListResults must receive the API total",
    );
    assert.ok(
      labels.includes("formatNumber(itemsTotal, locale)") &&
        labels.includes("formatNumber(locationsTotal, locale)"),
      "The count line and result meta must use the API total",
    );
    assert.ok(
      content.includes("inventoryTotalLabel("),
      "The page builds its count line from the API totals",
    );
    assert.ok(
      !content.includes("formatNumber(items.length, locale)"),
      "The header must not count the rendered page",
    );
  });

  it("keeps the empty, page-empty and error states on ListResults", () => {
    assert.ok(
      content.includes("pageEmpty:") &&
        content.includes('t("noItemsOnPage")') &&
        content.includes('t("noLocationsOnPage")'),
      "A page emptied by a shrinking total needs its own state",
    );
    assert.ok(
      content.includes("<InlineLoadError") && content.includes("onRetry"),
      "A failed page load must keep the retry action",
    );
  });

  it("shows a dash instead of zero when the active list fails", () => {
    assert.match(
      labels,
      /status === "error"\) return "—"/,
      "A failed tab must replace its count with a dash",
    );
    assert.ok(
      labels.includes("formatNumber(itemsTotal, locale)") &&
        labels.includes("formatNumber(locationsTotal, locale)"),
      "A ready list still prints its real total, including a true zero",
    );
  });

  it("anchors the card chevron to the inline end", () => {
    const css = fs.readFileSync(
      path.resolve(__dirname, "../app/globals.css"),
      "utf-8",
    );
    const chevron = css.slice(
      css.indexOf('.entity-card > [data-icon="chevron"] {'),
      css.indexOf('.entity-card > [data-icon="chevron"] {') + 160,
    );

    assert.ok(
      chevron.includes("grid-column: -2 / -1") &&
        chevron.includes("justify-self: end"),
      "The wrapped chevron must end at the inline end in RTL and LTR, not a physical side",
    );
  });

  it("clamps the URL page when the server total shrinks", () => {
    assert.ok(
      content.includes("clampPage(list.page, activeTotal, list.size)"),
      "The page must move back inside the new last page",
    );
  });

  it("wires location search and sort to the server instead of a note", () => {
    assert.ok(
      !content.includes('disabled: tab === "locations"') &&
        !content.includes('t("locationsSearchUnavailable")'),
      "The locations endpoint accepts q and sort, so the field must stay enabled",
    );
    assert.ok(
      content.includes('placeholder: t("searchLocations")') &&
        content.includes('value: "items_desc"') &&
        content.includes('value: "items_asc"'),
      "Locations must offer the API sort keys",
    );
  });

  it("sends the item status and sort instead of filtering loaded rows", () => {
    assert.ok(
      !content.includes("matchesInventoryFilter") &&
        !content.includes("sortInventoryItems") &&
        !content.includes("visibleItems"),
      "Status filtering and sorting must happen on the server",
    );
    assert.ok(
      content.includes('value: "stock_desc"') &&
        content.includes('value: "stock_asc"'),
      "Item sort chips must use the generated stock sort keys",
    );
    assert.ok(
      content.includes("const filterCounts = itemsPage.statusCounts"),
      "Chip counts must come from status_counts, not the loaded page",
    );
  });

  it("keeps the row view, focus return, stock columns and add dialog", () => {
    assert.ok(
      content.includes("returnFocusId") && content.includes("data-row-id"),
      "Back from a row must restore focus to it",
    );
    assert.ok(
      content.includes("stockVisible &&"),
      "Stock and status columns must hide without balance permission",
    );
    assert.ok(
      content.includes("CatalogEntryDialog"),
      "The add-item dialog stays on the items tab",
    );
  });

  it("links each recent movement row to its operation", () => {
    const movementRow = readInventory("inventory/ItemMovementRow.tsx");

    assert.ok(
      movementRow.includes("transactionHref(transaction.id)") &&
        movementRow.includes("href={href}") &&
        movementRow.includes("<Link"),
      "Recent movements must navigate through transactionHref",
    );
    assert.ok(
      movementRow.includes("Row") &&
        movementRow.includes("chevron={Boolean(href)}"),
      "The linked row keeps the shared chevron affordance via Row",
    );
    assert.ok(
      movementRow.includes("asChild={Boolean(href)}"),
      "A row without an id must stay static instead of linking to /activity/",
    );
  });

  it("always renders search through ListToolbar, for items and locations alike", () => {
    assert.ok(
      !content.includes("shouldShowSearch") &&
        !content.includes("store.locations.length > 6"),
      "InventoryPage must not hide search behind a count threshold",
    );
    assert.ok(
      content.includes("<ListToolbar"),
      "InventoryPage must render search through ListToolbar",
    );
  });

  it("removes segmented tab buttons and dangling aria-controls from toolbar", () => {
    const controls = content.match(/aria-controls=\{undefined\}/g) ?? [];
    assert.equal(
      controls.length,
      0,
      "Items and locations tab triggers must be removed from toolbar",
    );
    assert.ok(
      !content.includes('onClick={() => onTabChange("locations")}'),
      "Segmented tab switching buttons must be removed",
    );
  });

  it("enforces single control row with search, sort, filter, and single responsive header add button", () => {
    assert.ok(
      content.includes("<ListToolbar"),
      "Toolbar renders search, sort, and filter through ListToolbar",
    );
    assert.ok(
      content.includes("size-11 rounded-full sm:size-auto sm:rounded-lg"),
      "Header primaryAction renders a single responsive add button",
    );
    assert.ok(
      content.includes("sr-only sm:not-sr-only"),
      "Add button label is sr-only below sm",
    );
  });

  it("renders status and location as inline filter pills, with the all state as allLabel", () => {
    const toolbarContent = readInventory("inventory/InventoryToolbar.tsx");
    assert.ok(
      !toolbarContent.includes("chips") && !toolbarContent.includes("filter={"),
      "InventoryToolbar must use pills, not chips or the filter sheet",
    );
    assert.ok(
      toolbarContent.includes('"aria-label": t("filters")') &&
        toolbarContent.includes('id: "status"') &&
        toolbarContent.includes('id: "location"'),
      "InventoryToolbar must pass status and location as pill groups",
    );
    assert.ok(
      toolbarContent.includes('kind: "menu"') &&
        toolbarContent.includes('searchPlaceholder: t("search")'),
      "Location pill must be a searchable menu group",
    );
    assert.ok(
      toolbarContent.includes(
        'value: list.status === "all" ? null : list.status',
      ) &&
        toolbarContent.includes("allLabel: `") &&
        toolbarContent.includes(
          "withInventoryLocationFilter(list, value ?? undefined)",
        ),
      "Status clears to all (null) and location clears via value ?? undefined",
    );
  });

  it("applies tightened page top padding for dense lists", () => {
    assert.ok(
      content.includes('className="page !pt-2 sm:!pt-4 !pb-28 lg:!pb-4"'),
      "Page container top padding is 8px (pt-2) on mobile and 16px (sm:pt-4) on desktop",
    );
  });

  it("enforces redesigned phone row container and anatomy without chevrons", () => {
    const itemList = readInventory("inventory/ItemList.tsx");
    const locationList = readInventory("inventory/LocationList.tsx");

    assert.ok(
      itemList.includes("RowList") &&
        itemList.includes('variant="flush"') &&
        locationList.includes("RowList") &&
        locationList.includes('variant="flush"'),
      "Mobile list must render RowList with flush variant",
    );

    assert.ok(
      itemList.includes("<ItemAvatar item={item} size={48} />") &&
        itemList.includes("<Row"),
      "Item phone row must use 48px avatar and Row surface",
    );
    assert.ok(
      locationList.includes("size-12 rounded-xl") &&
        locationList.includes("<Row"),
      "Location phone row must use 48px icon tile and Row surface",
    );

    assert.ok(
      !itemList.includes('<Icon name="chevron" />'),
      "ItemList must have chevron icon completely removed",
    );
    assert.ok(
      !locationList.includes('<Icon name="chevron" />'),
      "LocationList must have chevron icon completely removed",
    );

    assert.ok(
      itemList.includes('variant="dot"') &&
        itemList.includes("tabular-nums text-foreground"),
      "Item mobile row renders status dot in sub-line and tabular amount at end",
    );
  });

  it("enforces 52px desktop table rows, 40px avatar, and adjusted column counts without chevron column", () => {
    const itemList = readInventory("inventory/ItemList.tsx");
    const locationList = readInventory("inventory/LocationList.tsx");

    assert.ok(
      itemList.includes("colSpan={stockVisible ? 3 : 1}"),
      "ItemList colSpan must be 3 when stockVisible, 1 otherwise",
    );
    assert.ok(
      locationList.includes("colSpan={2}"),
      "LocationList colSpan must be 2",
    );

    assert.ok(
      itemList.includes("h-[52px]") &&
        itemList.includes("<ItemAvatar item={item} size={40} />"),
      "ItemList desktop row must be 52px tall with 40px avatar",
    );
    assert.ok(
      locationList.includes("h-[52px]") &&
        locationList.includes("size-10 rounded-lg"),
      "LocationList desktop row must be 52px tall with 40px icon tile",
    );

    assert.ok(
      itemList.includes("localized(category, locale)") &&
        !itemList.includes('{t("category")}'),
      "Category is rendered under name instead of in a separate table header column",
    );
  });

  it("supports avatar 40/48 sizes and status badge dot variant", () => {
    const itemAvatar = fs.readFileSync(
      path.resolve(__dirname, "./ItemAvatar.tsx"),
      "utf-8",
    );
    const statusBadge = fs.readFileSync(
      path.resolve(__dirname, "./inventory/StockStatusBadge.tsx"),
      "utf-8",
    );

    assert.ok(
      itemAvatar.includes(
        'size === 48 ? "size-12 rounded-xl" : "size-10 rounded-lg"',
      ),
      "ItemAvatar must toggle between 48px rounded-xl and 40px rounded-lg",
    );
    assert.ok(
      statusBadge.includes('variant === "dot"') &&
        statusBadge.includes("bg-status-success") &&
        statusBadge.includes("bg-status-warning") &&
        statusBadge.includes("bg-destructive"),
      "StockStatusBadge must support dot variant with token dot colors",
    );
  });

  it("pages 20 rows at a time over a 23-item store", () => {
    const store = createTestStore();
    const total = store.items.length;
    const size = 20;

    const first = pageSlice(1, size, total);
    assert.deepEqual(first, { from: 1, to: 20, lastPage: 2 });

    const second = pageSlice(2, size, total);
    assert.deepEqual(second, { from: 21, to: 23, lastPage: 2 });
  });

  it("wires location filter to InventoryToolbar", () => {
    const pageContent = readInventory("InventoryPage.tsx");
    const toolbarContent = readInventory("inventory/InventoryToolbar.tsx");

    assert.ok(
      pageContent.includes("locations={locationOptions.items}"),
      "InventoryPage must pass server location options to InventoryToolbar",
    );
    assert.ok(
      toolbarContent.includes("withInventoryLocationFilter"),
      "InventoryToolbar must wire withInventoryLocationFilter",
    );
    assert.ok(
      toolbarContent.includes("localized(loc, locale)") ||
        toolbarContent.includes("localized(locations.find"),
      "InventoryToolbar must localize location names",
    );
  });
});
