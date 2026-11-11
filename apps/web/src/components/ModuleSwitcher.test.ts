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
import ModuleSwitcher from "./ModuleSwitcher";

function render(element: ReactElement) {
  return renderToStaticMarkup(createElement(I18nProvider, null, element));
}

describe("ModuleSwitcher component contract and architecture", () => {
  const componentPath = path.resolve(__dirname, "./ModuleSwitcher.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("exports ModuleSwitcher and ModuleSwitcherProps", () => {
    assert.ok(
      content.includes("export default function ModuleSwitcher") ||
        content.includes("export function ModuleSwitcher"),
      "Must export ModuleSwitcher component",
    );
    assert.ok(
      content.includes("ModuleSwitcherProps"),
      "Must define ModuleSwitcherProps",
    );
  });

  it("uses @manovaspace/ui Popover primitives and DirectionProvider", () => {
    assert.ok(
      content.includes("Popover") &&
        content.includes("PopoverTrigger") &&
        content.includes("PopoverContent"),
      "Must use Popover, PopoverTrigger, PopoverContent from @manovaspace/ui",
    );
    assert.ok(
      content.includes("DirectionProvider"),
      "Must wrap popover content in DirectionProvider for RTL/LTR support",
    );
  });

  it("contains zero raw hex colors or inline styles", () => {
    assert.ok(!content.includes("style="), "Must not use inline style=");
    assert.ok(
      !/#[0-9a-fA-F]{3,6}/.test(content),
      "Must not use raw hex colors",
    );
  });

  it("structures links for workspace, modules, and organization", () => {
    assert.ok(content.includes('href="/"'), "Must have workspace home link");
    assert.ok(content.includes("modules.map"), "Must map over enabled modules");
    assert.ok(
      content.includes("organization &&"),
      "Must handle organization link if provided",
    );
    assert.ok(
      content.includes("aria-current"),
      "Must mark active module with aria-current",
    );
  });

  it("ensures trigger button asserts pointer-events-auto and relative z-20", () => {
    assert.ok(
      content.includes("pointer-events-auto") &&
        content.includes("relative z-20"),
      "Trigger button must explicitly declare pointer-events-auto and relative z-20 for top bar accessibility",
    );
  });

  it("contains scroll within popover content and enforces viewport height bounds", () => {
    assert.ok(
      content.includes("overscroll-contain"),
      "PopoverContent must declare overscroll-contain to prevent scroll chaining to the underlying page",
    );
    assert.ok(
      content.includes("overflow-y-auto"),
      "PopoverContent must establish a scroll container with overflow-y-auto",
    );
    assert.ok(
      content.includes("max-h-[calc(100dvh-5rem)]"),
      "PopoverContent must constrain max-height against dynamic viewport height",
    );
    assert.ok(
      content.includes("modal={true}"),
      "Popover must be modal to trap outside touch/scroll events",
    );
  });

  it("enforces minimum 44px touch targets on mobile for all items", () => {
    assert.ok(
      content.includes("min-h-11"),
      "Navigation items must enforce min-h-11 (44px) on touch viewports",
    );
  });
});

describe("ModuleSwitcher rendering and accessibility", () => {
  const sampleModules = [
    { manifest: inventory, sections: inventory.sections },
    { manifest: finance, sections: finance.sections },
  ];
  const sampleOrg = { manifest: org, sections: org.sections };

  it("renders the active module trigger with localized label", () => {
    const html = render(
      createElement(ModuleSwitcher, {
        currentModule: inventory,
        modules: sampleModules,
        organization: sampleOrg,
      }),
    );
    assert.match(
      html,
      new RegExp(messages.fa[inventory.labelKey]),
      "Trigger must include active module name",
    );
    assert.match(
      html,
      /popover/i,
      "Trigger must support popover accessibility",
    );
  });

  it("falls back to workspace label when no currentModule is active", () => {
    const html = render(
      createElement(ModuleSwitcher, {
        currentModule: null,
        modules: sampleModules,
        organization: sampleOrg,
      }),
    );
    assert.match(
      html,
      new RegExp(messages.fa.workspace),
      "Trigger must fall back to workspace title",
    );
  });
});
