import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type {
  ExpenseRevision,
  ExpenseRevisionPage,
} from "@falak/core/api/generated";
import { messages } from "../../../lib/i18n";
import { asExpenseId } from "../../../lib/list/types";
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
import { expenseKeys } from "../api/keys";
import { ExpenseHistoryView } from "./ExpenseHistoryView";
import { ExpenseRevisionView } from "./ExpenseRevisionView";

const SAMPLE_EXPENSE = {
  id: "exp-1",
  version: 2,
  title: "خرید شیر",
  categoryId: "cat-1",
  amount: 120000,
  paid: 0,
  remaining: 120000,
  status: "unpaid",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Expense;

const REVISION_PAGE: ExpenseRevisionPage = {
  items: [
    {
      revision: 2,
      action: "updated",
      actor: { subject: "u1", name: "علی رضایی" },
      created_at: "2026-11-02T10:00:00Z",
      parent_revision: 1,
      restored_from: null,
      changes: [{ field: "title", before: "شیر", after: "خرید شیر" }],
    },
    {
      revision: 1,
      action: "created",
      actor: { subject: "u1", name: "علی رضایی" },
      created_at: "2026-11-01T10:00:00Z",
      parent_revision: null,
      restored_from: null,
      changes: [],
    },
  ],
  page: 1,
  page_size: 20,
  total: 2,
};

const REVISION_DETAIL: ExpenseRevision = {
  revision: 1,
  action: "created",
  actor: { subject: "u1", name: "علی رضایی" },
  created_at: "2026-11-01T10:00:00Z",
  parent_revision: null,
  restored_from: null,
  changes: [],
  snapshot: {
    title: "شیر",
    category_id: "cat-1",
    entered_amount: "120000",
    denomination: "toman",
    purchase_at: "2026-11-01T10:00:00Z",
  },
};

describe("ExpenseHistoryView and revision hooks", () => {
  const origList = opsApi.listEntryRevisions.bind(opsApi);
  const origGet = opsApi.getEntryRevision.bind(opsApi);
  const origRestore = opsApi.restoreEntryRevision.bind(opsApi);
  const origListCats = opsApi.listExpenseCategories.bind(opsApi);
  const origListAccs = opsApi.listAccounts.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listEntryRevisions = origList;
    opsApi.getEntryRevision = origGet;
    opsApi.restoreEntryRevision = origRestore;
    opsApi.listExpenseCategories = origListCats;
    opsApi.listAccounts = origListAccs;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listProviders = origListProvs;
  });

  function seedEmptyLookups(
    queryClient: ReturnType<typeof makeTestQueryClient>,
  ) {
    opsApi.listExpenseCategories = async () => [];
    opsApi.listAccounts = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    return queryClient;
  }

  it("renders history entries inside an inset RowList and opens older revisions via Row", async () => {
    const queryClient = seedEmptyLookups(makeTestQueryClient());
    let listedId = "";
    opsApi.listEntryRevisions = async (id) => {
      listedId = id;
      return REVISION_PAGE;
    };

    const opened: number[] = [];
    renderWithProviders(
      <ExpenseHistoryView
        expense={SAMPLE_EXPENSE}
        onOpenRevision={(rev) => opened.push(rev)}
      />,
      { queryClient },
    );

    const list = await screen.findByRole("list");
    assert.equal(listedId, "exp-1");
    assert.equal(list.getAttribute("data-variant"), "inset");
    const items = within(list).getAllByRole("listitem");
    assert.equal(items.length, 2);

    // Current version has the current badge and is not an interactive Row button.
    assert.ok(
      within(items[0]!).getByText(messages.fa.expenseHistoryCurrentVersion),
    );
    assert.equal(within(items[0]!).queryByRole("button"), null);

    // Older version is a Row action button (not a raw button card).
    const olderButton = within(items[1]!).getByRole("button");
    assert.equal(olderButton.getAttribute("data-slot"), "row-action");
    fireEvent.click(olderButton);
    assert.deepEqual(opened, [1]);
  });

  it("renders empty state when no revisions exist", async () => {
    const queryClient = seedEmptyLookups(makeTestQueryClient());
    queryClient.setQueryData(expenseKeys.revisions(asExpenseId("exp-1")), {
      pages: [{ items: [], page: 1, page_size: 20, total: 0 }],
      pageParams: [1],
    });

    renderWithProviders(
      <ExpenseHistoryView expense={SAMPLE_EXPENSE} onOpenRevision={() => {}} />,
      { queryClient },
    );

    assert.ok(screen.getByText(messages.fa.expenseHistoryEmpty));
  });

  it("loads a revision detail via opsApi.getEntryRevision and restores via opsApi.restoreEntryRevision", async () => {
    const queryClient = seedEmptyLookups(makeTestQueryClient());
    let fetchedRev: number | undefined;
    let restoredPayload:
      | { id: string; revision: number; expectedVersion: number }
      | undefined;

    opsApi.getEntryRevision = async (_id, revision) => {
      fetchedRev = revision;
      return REVISION_DETAIL;
    };
    opsApi.restoreEntryRevision = async (id, revision, body) => {
      restoredPayload = {
        id,
        revision,
        expectedVersion: body.expected_version ?? -1,
      };
      return {} as Awaited<ReturnType<typeof opsApi.restoreEntryRevision>>;
    };

    const restoredMessages: string[] = [];
    renderWithProviders(
      <ExpenseRevisionView
        expense={SAMPLE_EXPENSE}
        revision={1}
        canRestore={true}
        onRestored={(msg) => restoredMessages.push(msg)}
      />,
      { queryClient },
    );

    const restoreBtn = await screen.findByRole("button", {
      name: messages.fa.expenseRevisionRestore,
    });
    assert.equal(fetchedRev, 1);

    fireEvent.click(restoreBtn);
    const confirmBtn = screen.getByRole("button", {
      name: messages.fa.expenseRevisionRestoreConfirm,
    });
    fireEvent.click(confirmBtn);

    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.deepEqual(restoredPayload, {
      id: "exp-1",
      revision: 1,
      expectedVersion: 2,
    });
    assert.equal(restoredMessages.length, 1);
  });
});
