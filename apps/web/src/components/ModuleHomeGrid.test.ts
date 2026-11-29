import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement, type ReactElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../lib/i18n";
import finance from "../modules/finance/manifest";
import inventory from "../modules/inventory/manifest";
import people from "../modules/people/manifest";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import ModuleHomeGrid, { type ModuleHomeGridProps } from "./ModuleHomeGrid";

function render(element: ReactElement) {
  return renderToStaticMarkup(createElement(I18nProvider, null, element));
}

describe("ModuleHomeGrid Component Contract & Design Tokens", () => {
  const componentPath = path.resolve(__dirname, "./ModuleHomeGrid.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("exports ModuleHomeGrid and ModuleHomeGridProps", () => {
    assert.ok(
      content.includes("export default function ModuleHomeGrid") ||
        content.includes("export function ModuleHomeGrid"),
      "Must export ModuleHomeGrid component",
    );
    assert.ok(
      content.includes("ModuleHomeGridProps"),
      "Must export ModuleHomeGridProps type",
    );

    const testProps: Partial<ModuleHomeGridProps> = {
      manifest: inventory,
    };
    assert.equal(testProps.manifest?.key, "inventory");
  });

  it("contains zero raw hex colors or inline style attributes", () => {
    assert.equal(
      content.includes("style="),
      false,
      "Must not contain inline style attributes",
    );
    assert.equal(
      /#[0-9a-fA-F]{3,8}\b/.test(content),
      false,
      "Must not contain hardcoded hex colors",
    );
  });

  it("has no card borders around tiles", () => {
    // Each tile link must not have border classes
    assert.equal(
      content.includes("border-border"),
      false,
      "Tiles must not have card borders",
    );
    assert.equal(
      content.includes("border "),
      false,
      "Tiles must not have generic borders",
    );
  });

  it("enforces specified responsive grid layout: 3 cols phone, 4-6 desktop, 16px gap", () => {
    assert.ok(
      content.includes(
        "grid grid-cols-3 sm:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4",
      ),
      "Must define grid-cols-3 sm:grid-cols-4 lg:grid-cols-5 xl:grid-cols-6 gap-4",
    );
  });

  it("enforces tile container and icon styling verbatim", () => {
    assert.ok(
      content.includes(
        "flex flex-col items-center text-center group min-w-0 p-2 rounded-xl transition-colors hover:bg-muted/50 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
      ),
      "Must match tile link container classes",
    );
    assert.ok(
      content.includes(
        "size-14 sm:size-16 rounded-2xl bg-primary/10 flex items-center justify-center text-primary transition-transform group-hover:scale-105 group-active:scale-95",
      ),
      "Must match tinted rounded icon container classes",
    );
    assert.ok(content.includes("size-7 sm:size-8"), "Must match icon sizes");
    assert.ok(
      content.includes(
        "mt-2 text-xs sm:text-sm font-medium text-foreground line-clamp-2",
      ),
      "Must match name label classes",
    );
  });
});

describe("ModuleHomeGrid Rendering & Permission Rules", () => {
  const dummyManifest: ModuleManifest = {
    key: "inventory",
    entitlement: "inventory",
    icon: "box",
    labelKey: "orgModuleInventory",
    descriptionKey: "moduleInventoryDescription",
    basePath: "/inventory",
    sections: [
      {
        key: "overview",
        path: "/inventory",
        labelKey: "overview",
        permission: null,
        icon: "home",
      },
      {
        key: "items",
        path: "/inventory/items",
        labelKey: "items",
        permission: "inventory.balance.read",
        icon: "box",
      },
      {
        key: "locations",
        path: "/inventory/locations",
        labelKey: "locations",
        permission: "inventory.balance.read",
        icon: "location",
      },
      {
        key: "history",
        path: "/inventory/history",
        labelKey: "history",
        permission: null,
        icon: "history",
      },
      {
        key: "reports",
        path: "/inventory/reports",
        labelKey: "reports",
        permission: "reports.read",
        icon: "chart",
      },
      {
        key: "hiddenSection",
        path: "/inventory/secret",
        labelKey: "catalog",
        permission: null,
        icon: "tag",
        hidden: true,
      },
    ],
  };

  it("filters out overview and hidden sections", () => {
    const html = render(
      createElement(ModuleHomeGrid, {
        manifest: dummyManifest,
        permissions: new Set(["inventory.balance.read", "reports.read"]),
      }),
    );

    // Overview section path (/inventory) must NOT be rendered as a tile link
    assert.equal(
      html.includes('href="/inventory"'),
      false,
      "Overview section must be filtered out",
    );
    // Hidden section must NOT be rendered
    assert.equal(
      html.includes('href="/inventory/secret"'),
      false,
      "Hidden section must be filtered out",
    );
    // Permitted non-overview sections must be rendered
    assert.ok(html.includes('href="/inventory/items"'));
    assert.ok(html.includes('href="/inventory/locations"'));
    assert.ok(html.includes('href="/inventory/history"'));
    assert.ok(html.includes('href="/inventory/reports"'));
  });

  it("filters out sections where permission is not granted", () => {
    // Empty permissions: only sections with permission: null (excluding overview)
    const htmlEmpty = render(
      createElement(ModuleHomeGrid, {
        manifest: dummyManifest,
        permissions: new Set<string>(),
      }),
    );

    assert.equal(htmlEmpty.includes('href="/inventory/items"'), false);
    assert.equal(htmlEmpty.includes('href="/inventory/locations"'), false);
    assert.equal(htmlEmpty.includes('href="/inventory/reports"'), false);
    assert.ok(htmlEmpty.includes('href="/inventory/history"'));

    // Only balance permission granted: items and locations appear, reports stays hidden
    const htmlBalance = render(
      createElement(ModuleHomeGrid, {
        manifest: dummyManifest,
        permissions: new Set(["inventory.balance.read"]),
      }),
    );

    assert.ok(htmlBalance.includes('href="/inventory/items"'));
    assert.ok(htmlBalance.includes('href="/inventory/locations"'));
    assert.ok(htmlBalance.includes('href="/inventory/history"'));
    assert.equal(htmlBalance.includes('href="/inventory/reports"'), false);
  });

  it("renders tiles for real manifests: inventory, finance, people", () => {
    // Inventory with balance read: items, locations, history
    const htmlInventory = render(
      createElement(ModuleHomeGrid, {
        manifest: inventory,
        permissions: new Set(["inventory.balance.read"]),
      }),
    );
    assert.equal(htmlInventory.includes('href="/inventory"'), false);
    assert.ok(htmlInventory.includes('href="/inventory/items"'));
    assert.ok(htmlInventory.includes('href="/inventory/locations"'));
    assert.ok(htmlInventory.includes('href="/inventory/history"'));

    // Finance with finance.entries.read: expenses tile rendered, overview excluded
    const htmlFinance = render(
      createElement(ModuleHomeGrid, {
        manifest: finance,
        permissions: new Set(["finance.entries.read"]),
      }),
    );
    assert.equal(htmlFinance.includes('href="/finance"'), false);
    assert.ok(htmlFinance.includes('href="/finance/expenses"'));

    // People with people.manage: staff, payroll, kpi rendered, overview excluded
    const htmlPeople = render(
      createElement(ModuleHomeGrid, {
        manifest: people,
        permissions: new Set(["people.manage"]),
      }),
    );
    assert.equal(htmlPeople.includes('href="/people"'), false);
    assert.ok(htmlPeople.includes('href="/people/staff"'));
    assert.ok(htmlPeople.includes('href="/people/payroll"'));
    assert.ok(htmlPeople.includes('href="/people/kpi"'));
  });

  it("renders custom sections passed via sections prop, filtering overview", () => {
    const customSections: ModuleSection[] = [
      {
        key: "overview",
        path: "/custom",
        labelKey: "overview",
        permission: null,
      },
      {
        key: "custom1",
        path: "/custom/1",
        labelKey: "items",
        permission: null,
        icon: "box",
      },
      {
        key: "custom2",
        path: "/custom/2",
        labelKey: "history",
        permission: null,
        icon: "history",
      },
    ];

    const html = render(
      createElement(ModuleHomeGrid, {
        manifest: dummyManifest,
        sections: customSections,
      }),
    );

    assert.equal(html.includes('href="/custom"'), false);
    assert.ok(html.includes('href="/custom/1"'));
    assert.ok(html.includes('href="/custom/2"'));
  });

  it("renders localized labels from i18n", () => {
    const html = render(
      createElement(ModuleHomeGrid, {
        manifest: inventory,
        permissions: new Set(["inventory.balance.read"]),
      }),
    );

    const itemsLabel = messages.fa.items;
    const locationsLabel = messages.fa.locations;
    assert.ok(html.includes(itemsLabel));
    assert.ok(html.includes(locationsLabel));
  });
});
