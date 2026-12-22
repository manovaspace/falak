import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { RowList } from "@manovaspace/ui";
import { TransactionPaymentsTimeline } from "../features/finance/transactions/TransactionPaymentsTimeline";
import { ActivityCard, ActivityPage } from "../features/inventory/ActivityPage";
import { ActivityRow } from "../features/inventory/activity/ActivityRow";
import { lookupKeys } from "../features/inventory/api/keys";
import type { NameLookup } from "../features/inventory/model/lookups";
import { TransactionPage } from "../features/inventory/TransactionPage";
import { messages } from "../lib/i18n";
import {
  defaultActivityFilter,
  type InventoryTransaction,
  type Item,
  type NamedEntity,
  type Store,
  type Transaction,
  type User,
} from "../lib/store";
import { opsApi } from "../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  screen,
  within,
} from "../test/render";

const TEST_USER: User = {
  id: "u1",
  name: { fa: "علی رضایی", en: "Ali Rezaei" },
  phone: "",
  role: "admin",
  active: true,
};

const TEST_ITEM: Item = {
  id: "item-1",
  name: { fa: "شیر تازه", en: "Fresh milk" },
  categoryId: "cat-1",
  unit: "liter",
  condition: "fridge",
  glyph: "milk",
  color: "sage",
  active: true,
};

const TEST_LOCATION: NamedEntity = {
  id: "loc-1",
  name: { fa: "یخچال اصلی", en: "Main fridge" },
  active: true,
};

const TEST_STORE = {
  items: [TEST_ITEM],
  categories: [],
  locations: [TEST_LOCATION],
  reasons: [],
  users: [TEST_USER],
  balancesVisible: true,
} as unknown as Store;

const TEST_NAMES: NameLookup = {
  status: "ready",
  item: (id) => (id === TEST_ITEM.id ? TEST_ITEM : undefined),
  location: (id) => (id === TEST_LOCATION.id ? TEST_LOCATION : undefined),
};

const SAMPLE_TX: InventoryTransaction = {
  id: "batch-1",
  type: "receive",
  userId: "u1",
  createdAt: "2026-11-01T10:00:00Z",
  lines: [{ itemId: "item-1", quantity: 5, to: "loc-1" }],
};

describe("activity and reports row rendering", () => {
  const originalListMovements = opsApi.listMovements.bind(opsApi);
  const originalListCategories = opsApi.listCategories.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listMovements = originalListMovements;
    opsApi.listCategories = originalListCategories;
  });

  it("renders ActivityPage mobile items in a flush RowList and opens transactions on Row press", async () => {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(lookupKeys.item(TEST_ITEM.id), TEST_ITEM);
    queryClient.setQueryData(
      lookupKeys.location(TEST_LOCATION.id),
      TEST_LOCATION,
    );
    opsApi.listCategories = async () => ({
      items: [],
      total: 0,
      page: 1,
      page_size: 100,
    });
    opsApi.listMovements = async () => ({
      items: [
        {
          id: "mov-1",
          batch_id: "batch-1",
          movement_type: "INBOUND",
          item_id: TEST_ITEM.id,
          location_id: TEST_LOCATION.id,
          quantity: 5,
          operator_id: TEST_USER.id,
          operator_name: "علی رضایی",
          created_at: "2026-11-01T10:00:00Z",
        },
      ],
      total: 1,
      op_total: 1,
      page: 1,
      page_size: 50,
    });

    const opened: string[] = [];
    renderWithProviders(
      <ActivityPage
        store={TEST_STORE}
        filter={defaultActivityFilter}
        onFilterChange={() => {}}
        dateRange={{ from: "" }}
        onDateRangeChange={() => {}}
        onOpenTransaction={(id) => opened.push(id)}
        user={TEST_USER}
      />,
      { queryClient },
    );

    const rowLink = await screen.findByRole("link", {
      name: /شیر تازه/,
    });
    assert.equal(rowLink.getAttribute("href"), "/inventory/history/batch-1");
    const list = rowLink.closest('ul[data-slot="row-list"]');
    assert.ok(list);
    assert.equal(list.getAttribute("data-variant"), "flush");
    assert.equal(
      rowLink
        .closest('[data-slot="row"]')
        ?.querySelector('[data-slot="row-chevron"]'),
      null,
    );
    fireEvent.click(rowLink);
    assert.deepEqual(opened, ["batch-1"]);
  });

  it("renders ActivityRow and ActivityCard as interactive Rows without chevron", () => {
    let pressed = 0;
    renderWithProviders(
      <RowList variant="flush">
        <ActivityRow
          transaction={SAMPLE_TX}
          names={TEST_NAMES}
          operatorName="علی رضایی"
          onOpen={() => {
            pressed += 1;
          }}
        />
        <ActivityCard
          transaction={SAMPLE_TX}
          names={TEST_NAMES}
          store={TEST_STORE}
          operatorName="علی رضایی"
          onOpen={() => {
            pressed += 1;
          }}
        />
      </RowList>,
    );

    const list = screen.getByRole("list");
    const rows = within(list).getAllByRole("listitem");
    assert.equal(rows.length, 2);
    for (const row of rows) {
      assert.equal(row.querySelector('[data-slot="row-chevron"]'), null);
    }
    const buttons = within(list).getAllByRole("button");
    assert.equal(buttons.length, 2);
    fireEvent.click(buttons[0]!);
    fireEvent.click(buttons[1]!);
    assert.equal(pressed, 2);
  });

  it("renders TransactionPage lines inside an inset RowList", () => {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(lookupKeys.item(TEST_ITEM.id), TEST_ITEM);
    queryClient.setQueryData(
      lookupKeys.location(TEST_LOCATION.id),
      TEST_LOCATION,
    );

    renderWithProviders(
      <TransactionPage
        store={TEST_STORE}
        transaction={SAMPLE_TX}
        operatorName="علی رضایی"
        onBack={() => {}}
      />,
      { queryClient },
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "inset");
    const items = within(list).getAllByRole("listitem");
    assert.equal(items.length, 1);
    assert.ok(within(items[0]!).getByText("شیر تازه"));
    assert.ok(within(items[0]!).getByText("یخچال اصلی"));
  });

  it("renders TransactionPaymentsTimeline payments inside an inset RowList and handles void", () => {
    const voided: string[] = [];
    const transaction = {
      id: "exp-1",
      title: "خرید",
      categoryId: "cat-1",
      amount: 100000,
      paid: 60000,
      remaining: 40000,
      status: "partial",
      isOverdue: false,
      purchaseAt: "2026-11-01",
      uploaderSubject: "u1",
      payments: [
        {
          id: "pay-1",
          amount: 40000,
          paidAt: "2026-11-01T10:00:00Z",
          recordedAt: "2026-11-01T10:00:00Z",
          method: "card",
          recordedByName: "علی",
        },
        {
          id: "pay-2",
          amount: 20000,
          paidAt: "2026-11-02T10:00:00Z",
          recordedAt: "2026-11-02T10:00:00Z",
          method: "cash",
          recordedByName: "علی",
          voidedAt: "2026-11-02T12:00:00Z",
          voidReason: "اشتباه",
        },
      ],
    } as unknown as Transaction;

    renderWithProviders(
      <TransactionPaymentsTimeline
        transaction={transaction}
        canVoid={true}
        onVoid={(payment) => voided.push(payment.id)}
      />,
    );

    const list = screen.getByRole("list");
    assert.equal(list.getAttribute("data-variant"), "inset");
    const items = within(list).getAllByRole("listitem");
    assert.equal(items.length, 2);

    const voidButton = within(items[0]!).getByRole("button", {
      name: messages.fa.voidPayment,
    });
    fireEvent.click(voidButton);
    assert.deepEqual(voided, ["pay-1"]);
    assert.ok(within(items[1]!).getByText(messages.fa.voidedPayment));
  });
});
