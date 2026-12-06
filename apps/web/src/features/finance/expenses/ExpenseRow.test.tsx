import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { messages } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../../../test/render";
import { expenseCategoryKeys } from "../api/keys";
import { ExpenseDirectory } from "./ExpenseDirectory";
import { ExpenseRow } from "./ExpenseRow";

const BASE_EXPENSE = {
  id: "exp-1",
  title: "خرید لبنیات تازه",
  categoryId: "cat-1",
  categoryNameFA: "لبنیات",
  categoryNameEN: "Dairy",
  amount: 120000,
  paid: 20000,
  remaining: 100000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Expense;

describe("Expenses Row and Directory rendering", () => {
  const origListCats = opsApi.listExpenseCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listExpenseCategories = origListCats;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(expenseCategoryKeys.all, []);
    opsApi.listExpenseCategories = async () => [];
    return queryClient;
  }

  it("renders ExpenseDirectory in a flush RowList without table headers", () => {
    renderWithProviders(
      <ExpenseDirectory
        query={{ page: 1, size: 20, q: "", filters: {}, sort: "newest" }}
        expenses={[BASE_EXPENSE]}
        list={{
          total: 1,
          status: "ready",
          hasMore: false,
          loadMore: () => {},
          refetch: () => {},
        }}
        labels={{
          showing: () => "",
          previous: "",
          next: "",
          page: () => "",
          loadMore: "",
        }}
        emptyState={{
          none: <div />,
          noMatch: <div />,
          pageEmpty: <div />,
        }}
        selectedExpenseId={null}
        onOpen={() => {}}
      />,
      { queryClient: makeClient() },
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "flush");
    assert.equal(within(list).getAllByRole("listitem").length, 1);
    assert.equal(screen.queryByRole("table"), null);
    assert.equal(screen.queryByRole("columnheader"), null);
  });

  it("renders ExpenseRow as one Row press target with no chevron, leading, or trailing control", () => {
    const opened: string[] = [];
    renderWithProviders(
      <RowList variant="flush">
        <ExpenseRow
          expense={BASE_EXPENSE}
          selected={false}
          onOpen={(e) => opened.push(e.id)}
        />
      </RowList>,
      { queryClient: makeClient() },
    );

    const row = screen.getByRole("listitem");
    assert.equal(row.querySelector('[data-slot="row-chevron"]'), null);
    assert.equal(row.querySelector('[data-slot="row-leading"]'), null);
    assert.equal(row.querySelector('[data-slot="row-trailing"]'), null);

    const buttons = within(row).getAllByRole("button");
    assert.equal(buttons.length, 1);
    fireEvent.click(buttons[0]!);
    assert.deepEqual(opened, ["exp-1"]);

    const titleEl = screen.getByText("خرید لبنیات تازه").closest("p");
    assert.ok(titleEl?.classList.contains("line-clamp-2"));
    assert.ok(titleEl?.classList.contains("break-words"));
  });

  it("shows remaining amount only when partially paid", () => {
    const client = makeClient();
    renderWithProviders(
      <RowList variant="flush">
        <ExpenseRow expense={BASE_EXPENSE} selected={false} onOpen={() => {}} />
        <ExpenseRow
          expense={{
            ...BASE_EXPENSE,
            id: "exp-unpaid",
            title: "پرداخت نشده",
            paid: 0,
            remaining: 120000,
            status: "unpaid",
          }}
          selected={false}
          onOpen={() => {}}
        />
        <ExpenseRow
          expense={{
            ...BASE_EXPENSE,
            id: "exp-paid",
            title: "تسویه شده",
            paid: 120000,
            remaining: 0,
            status: "paid",
          }}
          selected={false}
          onOpen={() => {}}
        />
      </RowList>,
      { queryClient: client },
    );

    const items = screen.getAllByRole("listitem");
    assert.ok(
      within(items[0]!).getByText(new RegExp(messages.fa.expenseRemaining)),
    );
    assert.equal(
      within(items[1]!).queryByText(new RegExp(messages.fa.expenseRemaining)),
      null,
    );
    assert.equal(
      within(items[2]!).queryByText(new RegExp(messages.fa.expenseRemaining)),
      null,
    );
  });

  it("preserves denormalized historic category names in fa and en", () => {
    renderWithProviders(
      <RowList variant="flush">
        <ExpenseRow expense={BASE_EXPENSE} selected={false} onOpen={() => {}} />
      </RowList>,
      { queryClient: makeClient(), locale: "fa" },
    );
    assert.ok(screen.getByText("لبنیات"));

    cleanup();

    renderWithProviders(
      <RowList variant="flush">
        <ExpenseRow expense={BASE_EXPENSE} selected={false} onOpen={() => {}} />
      </RowList>,
      { queryClient: makeClient(), locale: "en" },
    );
    assert.ok(screen.getByText("Dairy"));
  });
});
