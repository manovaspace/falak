import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

const srcRoot = path.resolve(__dirname, "..");

function read(relativePath: string) {
  return fs.readFileSync(path.resolve(srcRoot, relativePath), "utf-8");
}

// The kit list page owns the header add button (44px, lg and up) and the FAB
// (below lg). Falak pages pass addAction to AppListPage, which renders it.
function kitListPage() {
  return fs.readFileSync(
    path.resolve(
      srcRoot,
      "../node_modules/@manovaspace/ui/dist/composed/page-templates/list-page.js",
    ),
    "utf-8",
  );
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
    const rows = read("features/org/members/MemberListItems.tsx");
    assert.ok(
      (rows.match(/touch-target/g) ?? []).length >= 1,
      "The shared row action button (card and table row) needs the touch class",
    );
    const editor = read("features/org/members/AccountAccessSheet.tsx");
    assert.ok(
      (editor.match(/touch-target/g) ?? []).length >= 3,
      "The name save and grant actions need the shared touch class",
    );
  });

  it("raises the members invite, action sheet and pending invite controls", () => {
    const invite = read("features/org/members/InviteMemberDialog.tsx");
    assert.ok(
      invite.includes('size="touch"') || invite.includes("touch-target"),
      "The copy and share actions need a 44px touch target",
    );
    const actions = read("features/org/members/MemberActionsSheet.tsx");
    assert.ok(
      (actions.match(/touch-target/g) ?? []).length >= 4,
      "Each member action in the sheet needs the shared touch class",
    );
    const pending = read("features/org/members/PendingInvites.tsx");
    assert.ok(
      (pending.match(/touch-target/g) ?? []).length >= 2,
      "Resend and revoke need the shared touch class",
    );
  });

  it("raises the People link, filter trigger, toggle, add action and fields", () => {
    const source = read("features/people/StaffPage.tsx");
    // The filter trigger and add action come from AppListPage (filters= and
    // addAction=), which carry the 44px rules themselves.
    assert.ok(
      source.includes("<AppListPage") &&
        source.includes("filters={{") &&
        source.includes("addAction={{"),
      "The People filter trigger and add action use the shared AppListPage controls",
    );
    assert.ok(
      source.includes("touch-target-text font-medium"),
      "The employee name link needs the text target rule",
    );
  });

  it("raises the Catalog pagination", () => {
    const source = read("features/inventory/CatalogPagination.tsx");
    assert.ok(source.includes('className="touch-target-group"'));
  });

  it("keeps the shared search field on the touch target class", () => {
    const toolbar = read("components/ListToolbar.tsx");
    assert.ok(toolbar.includes("touch-target-field"));
  });

  it("raises the Reports period picker", () => {
    const source = read("features/inventory/ReportsPage.tsx");
    assert.equal((source.match(/size="icon-touch"/g) ?? []).length, 2);
  });

  it("raises the Home quick actions to 44px min-height", () => {
    const source = read("features/inventory/HomePage.tsx");
    assert.ok(source.includes("min-h-11 touch-target"));
  });

  it("keeps Activity search on the shared AppListPage", () => {
    const source = read("features/inventory/ActivityPage.tsx");
    assert.ok(
      source.includes("<AppListPage") && source.includes("search={{"),
      "Activity search is the AppListPage search prop",
    );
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
      "DecimalInput, AmountInput, TextField and SearchInput render an input slot",
    );
    assert.ok(
      selector.includes('[data-slot="select-trigger"]'),
      "The destination select trigger needs the 44px field rule",
    );
    assert.ok(
      selector.includes('[role="combobox"]'),
      "Combobox renders a bare combobox trigger",
    );
    assert.ok(declarations.includes("min-height: 2.75rem"));
  });

  it("keeps the wizard fields on the shared input and select slots", () => {
    const details = read("features/inventory/wizards/movement/DetailsStep.tsx");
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
    assert.ok(details.includes("<Combobox"));

    const adjust = read("features/inventory/wizards/AdjustWizard.tsx");
    assert.ok(adjust.includes("<DecimalInput"));
    const expense = read(
      "features/finance/expenses/ExpenseWizardFieldsStep.tsx",
    );
    assert.ok(expense.includes("<AmountInput"));
  });

  it("raises Expenses, Timeline, Profile controls, and filter chips to 44px", () => {
    const expenses = read("features/finance/expenses/ExpensesPage.tsx");
    assert.ok(
      expenses.includes("<AppListPage") && expenses.includes("addAction={"),
      "ExpensesPage add expense button is the AppListPage addAction",
    );
    assert.ok(
      kitListPage().includes("hidden min-h-11 lg:inline-flex"),
      "The kit header add button must meet 44px touch target from lg up",
    );
    const timeline = read(
      "features/finance/expenses/ExpensePaymentsTimeline.tsx",
    );
    assert.ok(
      timeline.includes("min-h-11 touch-target"),
      "ExpensePaymentsTimeline retry button must meet 44px touch target",
    );
    const profile = read("features/me/ProfilePage.tsx");
    assert.ok(
      profile.includes("min-h-11 touch-target"),
      "Profile edit button must meet 44px touch target",
    );
    const toolbar = read("components/ListToolbar.tsx");
    assert.ok(
      toolbar.includes("before:-inset-y-2.5"),
      "Removable filter chips must keep a 44px hit area",
    );
  });
});
