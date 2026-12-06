import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import { ListResults } from "../lib/list";
import { cleanup, renderWithProviders, screen } from "../test/render";
import Icon from "./Icon";
import ListToolbar from "./ListToolbar";
import { AppListPage } from "./page/AppListPage";
import { LocationSearchSelect } from "./wizards/WizardComponents";

const srcRoot = path.resolve(__dirname, "..");

function read(relativePath: string) {
  return fs.readFileSync(path.resolve(srcRoot, relativePath), "utf-8");
}

function block(source: string, opener: string, length = 240) {
  const start = source.indexOf(opener);
  assert.notEqual(start, -1, `Expected to find ${opener}`);
  return source.slice(start, start + length);
}

describe("touch targets on shared components", () => {
  afterEach(() => cleanup());

  it("renders ListToolbar search row with touch-target-field and filter chips with 44px hit-area expansion", () => {
    const { container } = renderWithProviders(
      <ListToolbar
        id="touch-test"
        search={{
          value: "",
          onChange: () => {},
          placeholder: "جستجو",
        }}
        chips={[
          {
            id: "status",
            label: "ناموجود",
            onRemove: () => {},
          },
        ]}
      />,
    );

    assert.ok(container.querySelector(".touch-target-field"));

    const chip = screen.getByRole("button", {
      name: `${messages.fa.clearFilter}: ناموجود`,
    });
    assert.ok(chip.classList.contains("before:-inset-y-2.5"));
  });

  it("renders ListResults page-size and pagination controls with 44px size classes", () => {
    renderWithProviders(
      <ListResults<{ id: string }, "newest">
        mode="pages"
        storageKey="touch.test"
        query={{ page: 1, size: 20, q: "", filters: {}, sort: "newest" }}
        total={45}
        status="ready"
        items={[{ id: "1" }]}
        onPageChange={() => {}}
        onSizeChange={() => {}}
        onLoadMore={() => {}}
        hasMore={false}
        renderItem={(row) => <div key={row.id}>{row.id}</div>}
        emptyState={{ none: null, noMatch: null, pageEmpty: null }}
        labels={{
          previous: messages.fa.paginationPrevious,
          next: messages.fa.paginationNext,
          page: (p, total) => `${p}/${total}`,
          showing: (from, to, total) => `${from}-${to}/${total}`,
          loadMore: messages.fa.paginationLoadMore,
        }}
      />,
    );

    const prevButton = screen.getByRole("button", {
      name: messages.fa.paginationPrevious,
    });
    const nextButton = screen.getByRole("button", {
      name: messages.fa.paginationNext,
    });
    assert.ok(prevButton.classList.contains("size-11"));
    assert.ok(nextButton.classList.contains("size-11"));

    const pageSizeButtons = screen
      .getAllByRole("button")
      .filter((btn) => btn.hasAttribute("aria-pressed"));
    assert.ok(pageSizeButtons.length > 0);
    for (const btn of pageSizeButtons) {
      assert.ok(btn.classList.contains("min-h-11"));
      assert.ok(btn.classList.contains("min-w-11"));
    }
  });

  it("renders LocationSearchSelect trigger as role=combobox and AppListPage addAction at 44px", () => {
    renderWithProviders(
      <LocationSearchSelect
        value=""
        valueLabel=""
        onChange={() => {}}
        exclude={[]}
        placeholder="انتخاب انبار"
      />,
    );
    assert.ok(screen.getByRole("combobox"));

    cleanup();

    renderWithProviders(
      <AppListPage
        aria-label="فهرست"
        addAction={{
          label: "افزودن",
          icon: <Icon name="plus" />,
          onClick: () => {},
        }}
        search={{
          id: "touch-list",
          placeholder: "جستجو",
          value: "",
          onValueChange: () => {},
        }}
      >
        <div>محتوا</div>
      </AppListPage>,
    );
    const desktopAdd = screen
      .getAllByRole("button", { name: "افزودن" })
      .find((btn) => btn.classList.contains("lg:inline-flex"));
    assert.ok(desktopAdd?.classList.contains("min-h-11"));
  });
});

/**
 * Happy DOM does not load `globals.css` and `check:ui` has no rule enforcing
 * 44px mobile touch-target media queries or `touch-target` / `min-h-11` classes
 * across feature screens, so keep those CSS and feature-level guards here in
 * one place.
 */
describe("touch targets below the lg breakpoint (CSS & feature screens)", () => {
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

  it("raises the detail back button and the progressive dialog's controls in globals.css", () => {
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

  it("raises wizard form fields inside ProgressiveDialog below lg", () => {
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
    assert.ok(selector.includes('[data-slot="input"]'));
    assert.ok(selector.includes('[data-slot="select-trigger"]'));
    assert.ok(selector.includes('[role="combobox"]'));
    assert.ok(declarations.includes("min-height: 2.75rem"));
  });

  it("keeps 44px touch-target classes on feature screens and wizards", () => {
    assert.ok(
      (
        read("features/org/members/MemberListItems.tsx").match(
          /touch-target/g,
        ) ?? []
      ).length >= 1,
    );
    assert.ok(
      (
        read("features/org/members/AccountAccessSheet.tsx").match(
          /touch-target/g,
        ) ?? []
      ).length >= 3,
    );
    const invite = read("features/org/members/InviteMemberDialog.tsx");
    assert.ok(
      invite.includes('size="touch"') || invite.includes("touch-target"),
    );
    assert.ok(
      (
        read("features/org/members/MemberActionsSheet.tsx").match(
          /touch-target/g,
        ) ?? []
      ).length >= 4,
    );
    assert.ok(
      (
        read("features/org/members/PendingInvites.tsx").match(
          /touch-target/g,
        ) ?? []
      ).length >= 2,
    );

    const staff = read("features/people/StaffPage.tsx");
    assert.ok(
      staff.includes("<AppListPage") &&
        staff.includes("filters={{") &&
        staff.includes("addAction={{"),
    );
    assert.ok(staff.includes("touch-target-text font-medium"));

    assert.ok(
      read("features/inventory/CatalogPagination.tsx").includes(
        'className="touch-target-group"',
      ),
    );
    assert.equal(
      (
        read("features/inventory/ReportsPage.tsx").match(
          /size="icon-touch"/g,
        ) ?? []
      ).length,
      2,
    );
    assert.ok(
      read("features/inventory/HomePage.tsx").includes("min-h-11 touch-target"),
    );

    const activity = read("features/inventory/ActivityPage.tsx");
    assert.ok(
      activity.includes("<AppListPage") && activity.includes("search={{"),
    );

    const details = read("features/inventory/wizards/movement/DetailsStep.tsx");
    assert.ok(details.includes("<DecimalInput"));
    assert.ok(details.includes("unitLabel={t(item.unit)}"));
    assert.ok(details.includes("<LocationSearchSelect"));
    assert.ok(details.includes("<Combobox"));
    assert.ok(
      read("features/inventory/wizards/AdjustWizard.tsx").includes(
        "<DecimalInput",
      ),
    );
    assert.ok(
      read("features/finance/expenses/ExpenseWizardFieldsStep.tsx").includes(
        "<AmountInput",
      ),
    );

    const expenses = read("features/finance/expenses/ExpensesPage.tsx");
    assert.ok(
      expenses.includes("<AppListPage") && expenses.includes("addAction={"),
    );
    assert.ok(
      read("features/finance/expenses/ExpensePaymentsTimeline.tsx").includes(
        "min-h-11 touch-target",
      ),
    );
    assert.ok(
      read("features/me/ProfilePage.tsx").includes("min-h-11 touch-target"),
    );
  });
});
