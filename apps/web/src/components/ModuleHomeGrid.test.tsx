import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import finance from "../modules/finance/manifest";
import inventory from "../modules/inventory/manifest";
import people from "../modules/people/manifest";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import { cleanup, renderWithProviders, screen } from "../test/render";
import ModuleHomeGrid, {
  type ModuleHomeGridProps,
  ModuleHomeGrid as NamedModuleHomeGrid,
} from "./ModuleHomeGrid";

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

describe("ModuleHomeGrid", () => {
  afterEach(() => cleanup());

  it("filters out overview and hidden sections while keeping permitted links", () => {
    const props: ModuleHomeGridProps = {
      manifest: dummyManifest,
      permissions: new Set(["inventory.balance.read", "reports.read"]),
    };
    renderWithProviders(<NamedModuleHomeGrid {...props} />);

    assert.equal(
      screen.queryByRole("link", { name: messages.fa.overview }),
      null,
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.catalog }),
      null,
    );

    const links = screen.getAllByRole("link");
    assert.deepEqual(
      links.map((link) => link.getAttribute("href")),
      [
        "/inventory/items",
        "/inventory/locations",
        "/inventory/history",
        "/inventory/reports",
      ],
    );
  });

  it("filters out sections where permission is not granted", () => {
    renderWithProviders(
      <ModuleHomeGrid
        manifest={dummyManifest}
        permissions={new Set<string>()}
      />,
    );

    assert.equal(screen.queryByRole("link", { name: messages.fa.items }), null);
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.locations }),
      null,
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.reports }),
      null,
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.history })
        .getAttribute("href"),
      "/inventory/history",
    );

    cleanup();

    renderWithProviders(
      <ModuleHomeGrid
        manifest={dummyManifest}
        permissions={new Set(["inventory.balance.read"])}
      />,
    );

    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.items })
        .getAttribute("href"),
      "/inventory/items",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.locations })
        .getAttribute("href"),
      "/inventory/locations",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.history })
        .getAttribute("href"),
      "/inventory/history",
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.reports }),
      null,
    );
  });

  it("renders tiles for real manifests: inventory, finance, people", () => {
    renderWithProviders(
      <ModuleHomeGrid
        manifest={inventory}
        permissions={new Set(["inventory.balance.read", "movements.read.own"])}
      />,
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.overview }),
      null,
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.items })
        .getAttribute("href"),
      "/inventory/items",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.locations })
        .getAttribute("href"),
      "/inventory/locations",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.history })
        .getAttribute("href"),
      "/inventory/history",
    );

    cleanup();

    renderWithProviders(
      <ModuleHomeGrid
        manifest={finance}
        permissions={new Set(["finance.entries.read"])}
      />,
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.overview }),
      null,
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.expenses })
        .getAttribute("href"),
      "/finance/expenses",
    );

    cleanup();

    renderWithProviders(
      <ModuleHomeGrid
        manifest={people}
        permissions={new Set(["people.manage", "people.payroll.read"])}
      />,
    );
    assert.equal(
      screen.queryByRole("link", { name: messages.fa.overview }),
      null,
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.sectionStaff })
        .getAttribute("href"),
      "/people/staff",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.sectionPayroll })
        .getAttribute("href"),
      "/people/payroll",
    );
    assert.equal(
      screen
        .getByRole("link", { name: messages.fa.sectionKpi })
        .getAttribute("href"),
      "/people/kpi",
    );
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

    renderWithProviders(
      <ModuleHomeGrid manifest={dummyManifest} sections={customSections} />,
    );

    assert.equal(
      screen.queryByRole("link", { name: messages.fa.overview }),
      null,
    );
    assert.deepEqual(
      screen.getAllByRole("link").map((link) => link.getAttribute("href")),
      ["/custom/1", "/custom/2"],
    );
  });

  it("renders localized labels in fa and en", () => {
    renderWithProviders(
      <ModuleHomeGrid
        manifest={inventory}
        permissions={new Set(["inventory.balance.read", "movements.read.own"])}
      />,
      { locale: "fa" },
    );
    assert.ok(screen.getByRole("link", { name: messages.fa.items }));
    assert.ok(screen.getByRole("link", { name: messages.fa.locations }));

    cleanup();

    renderWithProviders(
      <ModuleHomeGrid
        manifest={inventory}
        permissions={new Set(["inventory.balance.read", "movements.read.own"])}
      />,
      { locale: "en" },
    );
    assert.ok(screen.getByRole("link", { name: messages.en.items }));
    assert.ok(screen.getByRole("link", { name: messages.en.locations }));
  });
});
