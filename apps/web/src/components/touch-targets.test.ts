import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const srcRoot = path.resolve(__dirname, "..");

function read(relativePath: string) {
  return fs.readFileSync(path.resolve(srcRoot, relativePath), "utf-8");
}

function block(source: string, opener: string, length = 240) {
  const start = source.indexOf(opener);
  assert.notEqual(start, -1, `Expected to find ${opener}`);
  return source.slice(start, start + length);
}

describe("touch targets below the lg breakpoint", () => {
  const css = read("app/globals.css");

  it("defines the shared 44px utilities in globals.css", () => {
    assert.ok(
      css.includes("@media (max-width: 63.999rem)"),
      "touch utilities must apply only below the rail breakpoint",
    );

    const target = block(css, ".touch-target {");
    assert.ok(target.includes("min-height: 2.75rem"));
    assert.ok(target.includes("min-width: 2.75rem"));

    const field = block(css, ".touch-target-field,");
    assert.ok(field.includes("min-height: 2.75rem"));

    const text = block(css, ".touch-target-text {");
    assert.ok(text.includes("min-height: 2.75rem"));
    assert.ok(text.includes("padding-block"));
  });

  it("raises the member row actions and the role editor sheet controls", () => {
    const rows = read("components/members/MemberListItems.tsx");
    assert.ok(
      (rows.match(/touch-target/g) ?? []).length >= 2,
      "The card and row actions need the shared touch class",
    );
    const editor = read("components/members/AccountAccessSheet.tsx");
    assert.ok(
      (editor.match(/touch-target/g) ?? []).length >= 3,
      "The name save and grant actions need the shared touch class",
    );
  });

  it("raises the members invite, action sheet and pending invite controls", () => {
    const invite = read("components/members/InviteMemberDialog.tsx");
    assert.ok(
      invite.includes("touch-target"),
      "The copy and share actions need the shared touch class",
    );
    const actions = read("components/members/MemberActionsSheet.tsx");
    assert.ok(
      (actions.match(/touch-target/g) ?? []).length >= 4,
      "Each member action in the sheet needs the shared touch class",
    );
    const pending = read("components/members/PendingInvites.tsx");
    assert.ok(
      (pending.match(/touch-target/g) ?? []).length >= 2,
      "Resend and revoke need the shared touch class",
    );
  });

  it("raises the People link, filter trigger, toggle, add action and fields", () => {
    const source = read("app/(ops)/people/staff/page.tsx");
    // EntityFilterBar renders the «فیلترها» sheet trigger itself, so the
    // shared button-group rule on its container is the only hook available.
    assert.ok(
      source.includes('className="touch-target-field touch-target-group"'),
      "The People filter trigger needs the shared 44px button rule",
    );
    assert.ok(
      (source.match(/className="touch-target"/g) ?? []).length >= 3,
      "Config, show-inactive and add-employee actions need the touch class",
    );
    assert.ok(
      source.includes("touch-target-text font-medium"),
      "The employee name link needs the text target rule",
    );
    assert.ok(source.includes("touch-target-field grid"));
  });

  it("raises the Inventory add action and tabs", () => {
    const source = [
      read("components/InventoryPage.tsx"),
      read("components/inventory/InventoryToolbar.tsx"),
    ].join("\n");
    assert.ok(source.includes("touch-target gap-1.5"));
    assert.ok(source.includes("touch-target-tabs"));
  });

  it("raises the Catalog add action and pagination", () => {
    const source = read("components/CatalogPage.tsx");
    assert.ok(source.includes("touch-target shrink-0"));
    assert.ok(source.includes('className="touch-target-group"'));
  });

  it("keeps the shared search field on the touch target class", () => {
    const toolbar = read("components/ListToolbar.tsx");
    assert.ok(toolbar.includes("touch-target-field"));
  });

  it("raises the Reports period picker", () => {
    const source = read("components/ReportsPage.tsx");
    assert.equal((source.match(/touch-target/g) ?? []).length, 2);
  });

  it("raises the Home quick actions to 44px min-height", () => {
    const source = read("components/HomePage.tsx");
    assert.ok(source.includes("min-h-11 touch-target"));
  });

  it("keeps Activity search on the shared ListToolbar", () => {
    const source = read("components/ActivityPage.tsx");
    assert.ok(source.includes("<ListToolbar"));
  });

  it("keeps the shared page-size and pagination controls at 44px", () => {
    const source = read("lib/list/list-results.tsx");
    assert.ok(source.includes('className="min-h-11 min-w-11"'));
    assert.ok(source.includes('className="size-11"'));
  });

  it("raises the detail back button and the progressive dialog's controls", () => {
    const pageBack = block(css, ".page-back {");
    assert.ok(pageBack.includes("min-width: 2.75rem"));
    assert.ok(pageBack.includes("min-height: 2.75rem"));

    assert.ok(
      css.includes(
        '[data-slot="dialog-content"]:has([data-slot="progressive-dialog-content"])',
      ),
      "The ProgressiveDialog close control needs a scoped override",
    );
    assert.ok(
      css.includes(
        '[data-slot="progressive-dialog-content"] ~ div [data-slot="button"]',
      ),
      "The ProgressiveDialog footer actions need a scoped override",
    );
    assert.ok(
      css.includes(
        'div:has(> [data-locale-value]):has(> [data-slot="button"])',
      ),
      "The item-picker pager needs a scoped override",
    );
  });

  it("raises the wizard form fields inside the ProgressiveDialog", () => {
    const compact = css.replace(/\s+/g, " ");
    const mediaStart = compact.indexOf("@media (max-width: 63.999rem)");
    assert.notEqual(mediaStart, -1, "The 44px block must exist");

    const rule = compact.match(
      /\[data-slot="progressive-dialog-content"\] :is\(([^)]*)\) \{ ([^}]*)\}/,
    );
    assert.ok(rule, "Wizard fields need one rule scoped to the dialog content");
    const [matched = "", selector = "", declarations = ""] = rule;
    assert.ok(
      compact.indexOf(matched) > mediaStart,
      "Wizard fields keep their desktop density from lg up",
    );
    assert.ok(
      selector.includes('[data-slot="input"]'),
      "DecimalInput, PriceInput, TextField and SearchInput render an input slot",
    );
    assert.ok(
      selector.includes('[data-slot="select-trigger"]'),
      "The destination select trigger needs the 44px field rule",
    );
    assert.ok(
      selector.includes('[role="combobox"]'),
      "SearchableSelect renders a bare combobox trigger",
    );
    assert.ok(declarations.includes("min-height: 2.75rem"));
  });

  it("keeps the wizard fields on the shared input and select slots", () => {
    const details = read("components/wizards/movement/DetailsStep.tsx");
    assert.ok(details.includes("<DecimalInput"));
    assert.ok(
      details.includes("unitLabel={t(item.unit)}"),
      "The quantity field stays a compound DecimalInput with its unit badge",
    );
    assert.ok(
      details.includes("<LocationSearchSelect"),
      "The destination is a server-searched combobox",
    );
    assert.ok(
      read("components/wizards/WizardComponents.tsx").includes(
        'role="combobox"',
      ),
      "LocationSearchSelect's trigger is a combobox, so the 44px field rule covers it",
    );
    assert.ok(details.includes("<SearchableSelect"));

    const adjust = read("components/wizards/AdjustWizard.tsx");
    assert.ok(adjust.includes("<DecimalInput"));
    const receipt = read("components/wizards/ReceiptWizard.tsx");
    assert.ok(receipt.includes("<PriceInput"));
  });

  it("raises DatePicker, Receipts, Timeline, Profile controls, and filter chips to 44px", () => {
    const datePicker = read("components/DatePicker.tsx");
    assert.ok(
      datePicker.includes("touch-target"),
      "DatePicker must apply touch-target to trigger and clear button",
    );
    const receipts = read("components/ReceiptsPage.tsx");
    assert.ok(
      receipts.includes("min-h-11"),
      "ReceiptsPage add receipt button must meet 44px touch target",
    );
    const timeline = read("components/ReceiptPaymentsTimeline.tsx");
    assert.ok(
      timeline.includes("min-h-11 touch-target"),
      "ReceiptPaymentsTimeline retry button must meet 44px touch target",
    );
    const profile = read("components/ProfilePage.tsx");
    assert.ok(
      profile.includes("min-h-11 touch-target"),
      "Profile edit button must meet 44px touch target",
    );
    const toolbar = read("components/ListToolbar.tsx");
    assert.ok(
      toolbar.includes("min-h-11 touch-target"),
      "Filter chips must meet 44px touch target",
    );
  });
});
