import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { Button } from "@manovaspace/ui";
import { messages } from "../lib/i18n";
import finance from "../modules/finance/manifest";
import inventory from "../modules/inventory/manifest";
import org from "../modules/org/manifest";
import people from "../modules/people/manifest";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import { cleanup, renderWithRouter, screen, within } from "../test/render";
import ModuleNavbar, { type ModuleNavbarProps } from "./ModuleNavbar";

const dummyModule: ModuleManifest = {
  key: "inventory",
  entitlement: "inventory",
  icon: "box",
  labelKey: "orgModuleInventory",
  descriptionKey: "moduleInventoryDescription",
  basePath: "/inventory",
  sections: [],
};

function createSection(
  key: string,
  pinned?: number,
  overrides: Partial<ModuleSection> = {},
): ModuleSection {
  return {
    key,
    path: `/inventory/${key}`,
    labelKey: "items",
    permission: null,
    icon: "box",
    pinned,
    ...overrides,
  };
}

describe("ModuleNavbar", () => {
  afterEach(() => {
    cleanup();
  });

  it("renders nothing when visible pinned sections are fewer than 3", () => {
    const cases: Array<Pick<ModuleNavbarProps, "module" | "sections">> = [
      {
        module: dummyModule,
        sections: [createSection("a"), createSection("b")],
      },
      {
        module: dummyModule,
        sections: [createSection("a", 1), createSection("b")],
      },
      {
        module: dummyModule,
        sections: [createSection("a", 1), createSection("b", 2)],
      },
      { module: finance, sections: finance.sections },
      { module: org, sections: org.sections },
    ];

    for (const props of cases) {
      const { container } = renderWithRouter(
        <ModuleNavbar
          module={props.module}
          sections={props.sections}
          activeKey={null}
        />,
      );
      assert.equal(screen.queryByRole("navigation"), null);
      assert.equal(container.firstChild, null);
      cleanup();
    }
  });

  it("renders phone and desktop nav landmarks with localized module aria-label", () => {
    renderWithRouter(
      <ModuleNavbar
        module={inventory}
        sections={inventory.sections}
        activeKey="items"
      />,
    );

    const faNavs = screen.getAllByRole("navigation", {
      name: messages.fa[inventory.labelKey],
    });
    assert.equal(faNavs.length, 2);

    cleanup();

    renderWithRouter(
      <ModuleNavbar
        module={inventory}
        sections={inventory.sections}
        activeKey="items"
      />,
      { locale: "en" },
    );

    const enNavs = screen.getAllByRole("navigation", {
      name: messages.en[inventory.labelKey],
    });
    assert.equal(enNavs.length, 2);
  });

  it("renders only pinned sections sorted by pinned slot index", () => {
    const sections = [
      createSection("third", 3, { path: "/p/third" }),
      createSection("unpinned", undefined, { path: "/p/unpinned" }),
      createSection("first", 1, { path: "/p/first" }),
      createSection("second", 2, { path: "/p/second" }),
    ];

    renderWithRouter(
      <ModuleNavbar
        module={dummyModule}
        sections={sections}
        activeKey={null}
      />,
    );

    const navs = screen.getAllByRole("navigation", {
      name: messages.fa[dummyModule.labelKey],
    });
    assert.equal(navs.length, 2);

    for (const nav of navs) {
      const links = within(nav).getAllByRole("link");
      assert.deepEqual(
        links.map((link) => link.getAttribute("href")),
        ["/p/first", "/p/second", "/p/third"],
      );
    }
  });

  it("marks the active section with aria-current='page' via activeKey or pathname/scope", () => {
    renderWithRouter(
      <ModuleNavbar
        module={inventory}
        sections={inventory.sections}
        activeKey="items"
      />,
    );

    for (const nav of screen.getAllByRole("navigation")) {
      const itemsLink = within(nav).getByRole("link", {
        name: messages.fa.items,
      });
      const overviewLink = within(nav).getByRole("link", {
        name: messages.fa.overview,
      });
      assert.equal(itemsLink.getAttribute("aria-current"), "page");
      assert.equal(overviewLink.getAttribute("aria-current"), null);
    }

    cleanup();

    const scopedSections = [
      createSection("overview", 1, {
        path: "/inventory",
        labelKey: "overview",
      }),
      createSection("catalog", 2, {
        path: "/inventory/catalog/items",
        scope: "/inventory/catalog",
        labelKey: "catalog",
      }),
      createSection("reports", 3, {
        path: "/inventory/reports",
        labelKey: "reports",
      }),
    ];

    renderWithRouter(
      <ModuleNavbar
        module={dummyModule}
        sections={scopedSections}
        activeKey={null}
      />,
      { pathname: "/inventory/catalog/categories" },
    );

    for (const nav of screen.getAllByRole("navigation")) {
      const catalogLink = within(nav).getByRole("link", {
        name: messages.fa.catalog,
      });
      const reportsLink = within(nav).getByRole("link", {
        name: messages.fa.reports,
      });
      assert.equal(catalogLink.getAttribute("aria-current"), "page");
      assert.equal(reportsLink.getAttribute("aria-current"), null);
    }
  });

  it("renders optional actions and bell button inside the desktop bar", () => {
    renderWithRouter(
      <ModuleNavbar
        module={people}
        sections={people.sections}
        activeKey="staff"
        actions={<Button type="button">Action</Button>}
        bellButton={<Button type="button">Bell</Button>}
      />,
    );

    const actionButton = screen.getByRole("button", { name: "Action" });
    const bellButton = screen.getByRole("button", { name: "Bell" });
    assert.ok(actionButton.closest("nav"));
    assert.ok(bellButton.closest("nav"));
  });
});
