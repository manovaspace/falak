import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { createElement, type ReactElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { I18nProvider, messages } from "../lib/i18n";
import finance from "../modules/finance/manifest";
import inventory from "../modules/inventory/manifest";
import org from "../modules/org/manifest";
import people from "../modules/people/manifest";
import type { ModuleManifest, ModuleSection } from "../modules/types";
import ModuleNavbar, { type ModuleNavbarProps } from "./ModuleNavbar";

function render(element: ReactElement) {
  return renderToStaticMarkup(createElement(I18nProvider, null, element));
}

describe("ModuleNavbar Component Contract & Architecture", () => {
  const componentPath = path.resolve(__dirname, "./ModuleNavbar.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("exports ModuleNavbar and ModuleNavbarProps", () => {
    assert.ok(
      content.includes("export default function ModuleNavbar") ||
        content.includes("export function ModuleNavbar"),
      "Must export ModuleNavbar component",
    );
    assert.ok(
      content.includes("ModuleNavbarProps"),
      "Must define ModuleNavbarProps",
    );

    const testProps: Partial<ModuleNavbarProps> = {
      activeKey: "items",
    };
    assert.equal(testProps.activeKey, "items");
  });

  it("eliminates horizontal scrolling: does NOT contain overflow-x-auto or scrollbar-none", () => {
    assert.equal(
      content.includes("overflow-x-auto"),
      false,
      "ModuleNavbar must not contain overflow-x-auto",
    );
    assert.equal(
      content.includes("scrollbar-none"),
      false,
      "ModuleNavbar must not contain scrollbar-none",
    );
  });

  it("contains zero raw hex colors or inline style attributes", () => {
    assert.equal(
      content.includes("style="),
      false,
      "Must not contain inline styles",
    );
    assert.equal(
      /#[0-9a-fA-F]{3,8}\b/.test(content),
      false,
      "Must not contain hardcoded hex colors",
    );
  });

  it("contains phone layout fixed to bottom edge-to-edge with safe-area padding and equal slots", () => {
    assert.ok(
      content.includes("fixed inset-x-0 bottom-0 z-30 w-full"),
      "Phone bottom bar must be fixed to bottom edge-to-edge",
    );
    assert.ok(
      content.includes("lg:hidden"),
      "Phone bar must be hidden on lg viewports",
    );
    assert.ok(
      content.includes("env(safe-area-inset-bottom,0px)"),
      "Phone bar must include safe-area-inset-bottom padding",
    );
    assert.ok(
      content.includes("grid grid-flow-col auto-cols-fr h-14"),
      "Phone bar slots container must be equal width with h-14 (56px)",
    );
    assert.ok(
      content.includes("size-[22px]"),
      "Phone bar must render 22px icons",
    );
    assert.ok(
      content.includes("text-[11px]"),
      "Phone bar must render 11px labels",
    );
    assert.ok(
      content.includes("h-0.5 rounded-full bg-primary"),
      "Active phone slot must have 2px rounded top indicator",
    );
  });

  it("contains desktop compact sticky top bar without overflow scrolling", () => {
    assert.ok(
      content.includes(
        "sticky top-0 z-10 hidden w-full border-b border-border/50 bg-background/95 backdrop-blur-md lg:block",
      ),
      "Desktop bar must be compact sticky top bar visible only on lg+",
    );
    assert.ok(
      content.includes("h-11"),
      "Desktop bar container must be h-11 so its 44 px tabs fit",
    );
    assert.ok(
      content.includes("size-4"),
      "Desktop links must have 16px (size-4) icons",
    );
  });
});

describe("ModuleNavbar Rendering & Visibility Rules", () => {
  const dummyModule: ModuleManifest = {
    key: "inventory",
    entitlement: "inventory",
    icon: "box",
    labelKey: "orgModuleInventory",
    descriptionKey: "moduleInventoryDescription",
    basePath: "/inventory",
    sections: [],
  };

  const createSection = (key: string, pinned?: number): ModuleSection => ({
    key,
    path: `/inventory/${key}`,
    labelKey: "items",
    permission: null,
    icon: "box",
    pinned,
  });

  it("returns null when visible pinned sections are fewer than 3", () => {
    // 0 pinned sections
    const html0 = render(
      createElement(ModuleNavbar, {
        module: dummyModule,
        sections: [createSection("a"), createSection("b")],
        activeKey: null,
      }),
    );
    assert.equal(html0, "");

    // 1 pinned section
    const html1 = render(
      createElement(ModuleNavbar, {
        module: dummyModule,
        sections: [createSection("a", 1), createSection("b")],
        activeKey: null,
      }),
    );
    assert.equal(html1, "");

    // 2 pinned sections (like finance module manifest)
    const html2 = render(
      createElement(ModuleNavbar, {
        module: dummyModule,
        sections: [createSection("a", 1), createSection("b", 2)],
        activeKey: null,
      }),
    );
    assert.equal(html2, "");

    // Real finance module with only 2 pinned sections
    const htmlFinance = render(
      createElement(ModuleNavbar, {
        module: finance,
        sections: finance.sections,
        activeKey: null,
      }),
    );
    assert.equal(htmlFinance, "");

    // Real org module with 0 pinned sections
    const htmlOrg = render(
      createElement(ModuleNavbar, {
        module: org,
        sections: org.sections,
        activeKey: null,
      }),
    );
    assert.equal(htmlOrg, "");
  });

  it("renders when 3 or more pinned sections are present (e.g. inventory)", () => {
    const html = render(
      createElement(ModuleNavbar, {
        module: inventory,
        sections: inventory.sections,
        activeKey: "items",
      }),
    );

    assert.notEqual(html, "");
    // Renders both phone bottom bar (lg:hidden) and desktop top bar (lg:block)
    assert.ok(
      html.includes("lg:hidden") && html.includes("fixed inset-x-0 bottom-0"),
      "Must render fixed phone bottom bar",
    );
    assert.ok(
      html.includes("lg:block") && html.includes("sticky top-0"),
      "Must render sticky desktop top bar",
    );
  });

  it("renders when exactly 3 pinned sections are present", () => {
    const sections = [
      createSection("s1", 1),
      createSection("s2", 2),
      createSection("s3", 3),
      createSection("unpinned"),
    ];

    const html = render(
      createElement(ModuleNavbar, {
        module: dummyModule,
        sections,
        activeKey: "s1",
      }),
    );

    assert.notEqual(html, "");
    // Only 3 links in phone container and 3 in desktop container
    const matchesPhone = html.match(/href="\/inventory\/s[1-3]"/g);
    assert.ok(matchesPhone && matchesPhone.length === 6); // 3 phone + 3 desktop
    assert.equal(html.includes("/inventory/unpinned"), false);
  });

  it("sorts pinned sections by pinned slot index", () => {
    const sections = [
      { ...createSection("third", 3), path: "/p/third" },
      { ...createSection("first", 1), path: "/p/first" },
      { ...createSection("second", 2), path: "/p/second" },
    ];

    const html = render(
      createElement(ModuleNavbar, {
        module: dummyModule,
        sections,
        activeKey: null,
      }),
    );

    const firstIdx = html.indexOf("/p/first");
    const secondIdx = html.indexOf("/p/second");
    const thirdIdx = html.indexOf("/p/third");

    assert.ok(firstIdx !== -1 && secondIdx !== -1 && thirdIdx !== -1);
    assert.ok(firstIdx < secondIdx);
    assert.ok(secondIdx < thirdIdx);
  });

  it("sets aria-current='page' and active indicator on the active section", () => {
    const html = render(
      createElement(ModuleNavbar, {
        module: inventory,
        sections: inventory.sections,
        activeKey: "items",
      }),
    );

    assert.ok(
      html.includes('aria-current="page"'),
      "Must mark active section with aria-current='page'",
    );
    // Active indicator on phone slot
    assert.ok(
      html.includes("absolute inset-x-2 top-0 h-0.5 rounded-full bg-primary"),
      "Must render active indicator on active phone slot",
    );
    // Active styling on desktop slot
    assert.ok(
      html.includes("bg-primary/10 text-primary font-semibold shadow-2xs"),
      "Must render active styling on active desktop link",
    );
  });

  it("renders optional actions and bell button in desktop bar", () => {
    const html = render(
      createElement(ModuleNavbar, {
        module: people,
        sections: people.sections,
        activeKey: "staff",
        actions: createElement(
          "button",
          { type: "button", id: "test-action" },
          "Action",
        ),
        bellButton: createElement(
          "button",
          { type: "button", id: "test-bell" },
          "Bell",
        ),
      }),
    );

    assert.ok(html.includes('id="test-action"'));
    assert.ok(html.includes('id="test-bell"'));
  });

  it("sets aria-label on nav landmarks with localized module name", () => {
    const html = render(
      createElement(ModuleNavbar, {
        module: inventory,
        sections: inventory.sections,
        activeKey: null,
      }),
    );

    const localizedInventoryName = messages.fa[inventory.labelKey];
    assert.ok(
      html.includes(`aria-label="${localizedInventoryName}"`),
      "Nav landmarks must have localized aria-label",
    );
  });
});
