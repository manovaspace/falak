import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import { asTransactionId } from "../../../lib/list/types";
import type { Transaction } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import {
  financeAccountKeys,
  moneyAccountKeys,
  transactionCategoryKeys,
  transactionKeys,
} from "../api/keys";
import { TransactionDetailDialog } from "./TransactionDetailDialog";

const SAMPLE_TRANSACTION = {
  id: "exp-1",
  version: 1,
  title: "خرید نان",
  categoryId: "cat-1",
  amount: 50000,
  paid: 0,
  remaining: 50000,
  status: "unpaid",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Transaction;

describe("TransactionDetailDialog header actions and view transitions", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListAccs = opsApi.listAccounts.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListRevs = opsApi.listEntryRevisions.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listAccounts = origListAccs;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listEntryRevisions = origListRevs;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(financeAccountKeys.list("", true), []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    queryClient.setQueryData(
      transactionKeys.revisions(asTransactionId("exp-1")),
      {
        pages: [{ items: [], page: 1, page_size: 20, total: 0 }],
        pageParams: [1],
      },
    );
    opsApi.listTransactionCategories = async () => [];
    opsApi.listAccounts = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listEntryRevisions = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });
    return queryClient;
  }

  it("renders edit and history IconButtons with 44px touch targets and switches views", () => {
    seedTestSession(["finance.entries.read", "finance.entries.write"]);
    renderWithProviders(
      <TransactionDetailDialog
        transaction={SAMPLE_TRANSACTION}
        open={true}
        categoryName="خواربار"
        uploaderName="علی"
        canRecord={true}
        canEdit={true}
        canReadHistory={true}
        canRestore={false}
        detailStatus="ready"
        onClose={() => {}}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient: makeClient() },
    );

    const dialog = screen.getByRole("dialog");
    assert.ok(
      within(dialog).getByRole("heading", {
        name: messages.fa.transactionDetails,
      }),
    );

    const editButton = within(dialog).getByRole("button", {
      name: messages.fa.transactionEdit,
    });
    const historyButton = within(dialog).getByRole("button", {
      name: messages.fa.transactionHistory,
    });
    assert.ok(editButton.classList.contains("size-11"));
    assert.ok(historyButton.classList.contains("size-11"));

    fireEvent.click(editButton);
    assert.ok(
      within(dialog).getByRole("heading", {
        name: messages.fa.transactionEditTitle,
      }),
    );

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.back }),
    );
    assert.ok(
      within(dialog).getByRole("heading", {
        name: messages.fa.transactionDetails,
      }),
    );

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.transactionHistory,
      }),
    );
    assert.ok(
      within(dialog).getByRole("heading", {
        name: messages.fa.transactionHistoryTitle,
      }),
    );
  });
});
