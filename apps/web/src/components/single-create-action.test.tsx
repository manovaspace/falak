import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { messages } from "../lib/i18n";
import {
  cleanup,
  fireEvent,
  renderWithProviders,
  screen,
} from "../test/render";
import Icon from "./Icon";
import ListToolbar from "./ListToolbar";
import { AppListPage } from "./page/AppListPage";

function assertDomOrder(elements: Element[]) {
  for (let i = 0; i < elements.length - 1; i++) {
    const current = elements[i];
    const next = elements[i + 1];
    assert.ok(current && next);
    const position = current.compareDocumentPosition(next);
    assert.ok(
      (position & Node.DOCUMENT_POSITION_FOLLOWING) !== 0,
      `Expected element ${i} to precede element ${i + 1} in DOM order`,
    );
  }
}

describe("Single create action and ListToolbar order", () => {
  afterEach(() => cleanup());

  it("renders ListToolbar controls in filter · search · sort order by default and sort · search · filter when framed", () => {
    const baseProps = {
      id: "order-test",
      search: {
        value: "",
        onChange: () => {},
        placeholder: "جستجو",
      },
      sort: {
        options: [{ value: "newest", label: "جدیدترین" }],
        value: "newest",
        onChange: () => {},
      },
      filter: {
        activeCount: 0,
        onReset: () => {},
        fields: [],
      },
    };

    renderWithProviders(<ListToolbar {...baseProps} />);
    assertDomOrder([
      screen.getByRole("button", { name: messages.fa.filters }),
      screen.getByRole("textbox", { name: "جستجو" }),
      screen.getByRole("button", { name: messages.fa.sortBy }),
    ]);

    cleanup();

    renderWithProviders(<ListToolbar {...baseProps} variant="framed" />);
    assertDomOrder([
      screen.getByRole("button", { name: messages.fa.sortBy }),
      screen.getByRole("textbox", { name: "جستجو" }),
      screen.getByRole("button", { name: messages.fa.filters }),
    ]);
  });

  it("renders AppListPage with a single addAction (desktop header button + mobile FAB) and sticky toolbar", () => {
    let clicks = 0;
    const { container } = renderWithProviders(
      <AppListPage
        aria-label="فهرست آزمایشی"
        addAction={{
          label: "افزودن مورد",
          icon: <Icon name="plus" />,
          onClick: () => {
            clicks += 1;
          },
        }}
        search={{
          id: "test-search",
          placeholder: "جستجو",
          value: "",
          onValueChange: () => {},
        }}
      >
        <div>ردیف</div>
      </AppListPage>,
    );

    assert.ok(container.querySelector('[data-sticky="true"]'));

    const addButtons = screen.getAllByRole("button", {
      name: "افزودن مورد",
    });
    assert.equal(addButtons.length, 2);

    const desktopButton = addButtons.find((btn) =>
      btn.classList.contains("lg:inline-flex"),
    );
    const mobileFab = addButtons.find((btn) =>
      btn.classList.contains("lg:hidden"),
    );
    assert.ok(desktopButton, "desktop header add button must exist");
    assert.ok(desktopButton.classList.contains("min-h-11"));
    assert.ok(mobileFab, "mobile FAB add button must exist");

    fireEvent.click(desktopButton);
    fireEvent.click(mobileFab);
    assert.equal(clicks, 2);
  });

  /**
   * No `check:arch` or `check:ui` rule enforces single-`addAction` across
   * feature pages or `AuditPage` filter sheet composition, and feature screens
   * live outside `components/`. Keep the cross-page invariant guarded here in
   * one place.
   */
  it("keeps one addAction per add-capable list page and only action filter in AuditPage", () => {
    const read = (relPath: string) =>
      fs.readFileSync(path.resolve(__dirname, relPath), "utf-8");

    const addActionPages = [
      "../features/finance/transactions/TransactionsPage.tsx",
      "../features/inventory/InventoryPage.tsx",
      "../features/org/members/MembersPage.tsx",
      "../features/org/settings/RolesPage.tsx",
      "../features/inventory/CatalogPage.tsx",
      "../features/people/StaffPage.tsx",
    ];

    for (const page of addActionPages) {
      const source = read(page);
      assert.ok(
        source.includes("<AppListPage"),
        `${page} must render through AppListPage`,
      );
      assert.equal(
        source.split("addAction={").length - 1,
        1,
        `${page} must pass exactly one addAction`,
      );
      assert.equal(
        source.split("<FloatingActionButton").length - 1,
        0,
        `${page} must not render a page-level FloatingActionButton; the kit renders it from addAction`,
      );
    }

    const audit = read("../features/org/settings/AuditPage.tsx");
    assert.ok(
      !audit.includes("query.trim()"),
      "Audit filter must exclude search query text",
    );
    assert.ok(
      audit.includes("value: action,") && audit.includes('allValue: ""'),
      "Audit filter value must be only the action filter",
    );
  });
});
