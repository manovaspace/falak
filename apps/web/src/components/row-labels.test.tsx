import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { ExpenseDirectory } from "../features/finance/expenses/ExpenseDirectory";
import { ExpenseRow } from "../features/finance/expenses/ExpenseRow";
import { ItemList } from "../features/inventory/ItemList";
import { LocationList } from "../features/inventory/LocationList";
import { messages } from "../lib/i18n";
import { defaultInventoryListState } from "../lib/inventory-list";
import type { ListEmptyState, ListLabels } from "../lib/list";
import type { Expense, Item, NamedEntity } from "../lib/store";
import { cleanup, renderWithProviders, screen, within } from "../test/render";

const TEST_LABELS: ListLabels = {
  page: () => "",
  showing: () => "",
  previous: "",
  next: "",
  loadMore: "",
};

const TEST_EMPTY: ListEmptyState = {
  none: <span>empty</span>,
  noMatch: <span>no match</span>,
  pageEmpty: <span>page empty</span>,
};

const SAMPLE_ITEM: Item = {
  id: "item-1",
  name: { fa: "پنیر", en: "Cheese" },
  categoryId: "cat-1",
  unit: "kg",
  condition: "fridge",
  glyph: "cheese",
  color: "sage",
  active: true,
  stock: 7,
  stockStatus: "LOW_STOCK",
};

const SAMPLE_CATEGORIES: NamedEntity[] = [
  { id: "cat-1", name: { fa: "لبنیات", en: "Dairy" }, active: true },
];

const SAMPLE_LOCATION: NamedEntity = {
  id: "loc-1",
  name: { fa: "انبار مرکزی", en: "Main storage" },
  active: true,
  itemCount: 4,
};

const SAMPLE_EXPENSE = {
  id: "exp-1",
  title: "خرید لبنیات",
  categoryId: "cat-1",
  amount: 120000,
  paid: 20000,
  remaining: 100000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01",
  uploaderSubject: "user-1",
} as unknown as Expense;

describe("list rows name themselves from their visible text", () => {
  afterEach(() => cleanup());

  it("does not override item row accessible names with a separate aria-label", () => {
    renderWithProviders(
      <ItemList
        items={[SAMPLE_ITEM]}
        total={1}
        status="ready"
        list={defaultInventoryListState}
        itemsList={defaultInventoryListState}
        stockVisible={true}
        categories={SAMPLE_CATEGORIES}
        labels={TEST_LABELS}
        emptyState={TEST_EMPTY}
        onOpenItem={() => {}}
        onPageChange={() => {}}
        onSizeChange={() => {}}
        onRetry={() => {}}
      />,
    );

    const list = screen.getByRole("list");
    const rowButton = within(list).getByRole("button", { name: /پنیر/ });
    assert.equal(rowButton.getAttribute("aria-label"), null);

    const table = screen.getByRole("table");
    const tableRowButton = within(table).getByRole("button", { name: /پنیر/ });
    assert.equal(tableRowButton.getAttribute("aria-label"), null);
  });

  it("does not override location row accessible names with a separate aria-label", () => {
    renderWithProviders(
      <LocationList
        locations={[SAMPLE_LOCATION]}
        total={1}
        status="ready"
        list={defaultInventoryListState}
        labels={TEST_LABELS}
        emptyState={TEST_EMPTY}
        onOpenLocation={() => {}}
        onPageChange={() => {}}
        onSizeChange={() => {}}
        onRetry={() => {}}
      />,
    );

    const list = screen.getByRole("list");
    const rowButton = within(list).getByRole("button", {
      name: /انبار مرکزی/,
    });
    assert.equal(rowButton.getAttribute("aria-label"), null);

    const table = screen.getByRole("table");
    const tableRowButton = within(table).getByRole("button", {
      name: /انبار مرکزی/,
    });
    assert.equal(tableRowButton.getAttribute("aria-label"), null);
  });

  it("does not override expense row accessible name with a separate aria-label", () => {
    renderWithProviders(
      <RowList variant="flush">
        <ExpenseRow
          expense={SAMPLE_EXPENSE}
          selected={false}
          onOpen={() => {}}
        />
      </RowList>,
    );

    const rowButton = screen.getByRole("button", { name: /خرید لبنیات/ });
    assert.equal(rowButton.getAttribute("aria-label"), null);
  });
});

describe("expense list markup", () => {
  afterEach(() => cleanup());

  it("loads ExpenseDirectory with ExpenseRow placeholders instead of a table", () => {
    const { container } = renderWithProviders(
      <ExpenseDirectory
        query={{ page: 1, size: 20, q: "", filters: {}, sort: "newest" }}
        expenses={[]}
        list={{
          total: 0,
          status: "loading",
          hasMore: false,
          loadMore: () => {},
          refetch: () => {},
        }}
        labels={TEST_LABELS}
        emptyState={TEST_EMPTY}
        selectedExpenseId={null}
        onOpen={() => {}}
      />,
    );

    assert.equal(screen.queryByRole("table"), null);
    assert.ok(screen.getByText(messages.fa.loading));

    const skeletonList = container.querySelector(
      '[data-slot="row-list"][data-variant="flush"]',
    );
    assert.ok(skeletonList);
    assert.equal(skeletonList.getAttribute("aria-hidden"), "true");
    assert.ok(skeletonList.querySelectorAll('[data-slot="row"]').length > 0);
  });

  it("renders ready ExpenseDirectory rows in a flush RowList without a table", () => {
    renderWithProviders(
      <ExpenseDirectory
        query={{ page: 1, size: 20, q: "", filters: {}, sort: "newest" }}
        expenses={[SAMPLE_EXPENSE]}
        list={{
          total: 1,
          status: "ready",
          hasMore: false,
          loadMore: () => {},
          refetch: () => {},
        }}
        labels={TEST_LABELS}
        emptyState={TEST_EMPTY}
        selectedExpenseId={null}
        onOpen={() => {}}
      />,
    );

    assert.equal(screen.queryByRole("table"), null);
    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");
    assert.ok(within(list).getByRole("button", { name: /خرید لبنیات/ }));
  });
});
