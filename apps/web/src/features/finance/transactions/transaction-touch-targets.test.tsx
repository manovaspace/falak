import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { TransactionRevision } from "../../../lib/api-types";
import { messages } from "../../../lib/i18n";
import { asTransactionId } from "../../../lib/list/types";
import type { Transaction } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
  screen,
} from "../../../test/render";
import { transactionCategoryKeys, transactionKeys } from "../api/keys";
import { TransactionPaymentsTimeline } from "./TransactionPaymentsTimeline";
import { TransactionRevisionView } from "./TransactionRevisionView";

const SAMPLE_TRANSACTION = {
  id: "exp-1",
  version: 2,
  title: "خرید",
  categoryId: "cat-1",
  amount: 100000,
  paid: 40000,
  remaining: 60000,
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
  ],
} as unknown as Transaction;

const SAMPLE_REVISION: TransactionRevision = {
  revision: 1,
  action: "created",
  actor: { subject: "u1", name: "علی" },
  created_at: "2026-11-01T10:00:00Z",
  parent_revision: null,
  restored_from: null,
  changes: [],
  snapshot: {
    title: "خرید",
    category_id: "cat-1",
    entered_amount: "100000",
    denomination: "toman",
    purchase_at: "2026-11-01T10:00:00Z",
  },
};

describe("transaction touch targets and restore action", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListAccs = opsApi.listAccounts.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listAccounts = origListAccs;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listProviders = origListProvs;
  });

  it("renders the revision restore button as the primary action with a 44px touch target", () => {
    const queryClient = makeTestQueryClient();
    opsApi.listTransactionCategories = async () => [];
    opsApi.listAccounts = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(
      transactionKeys.revision(asTransactionId("exp-1"), 1),
      SAMPLE_REVISION,
    );

    renderWithProviders(
      <TransactionRevisionView
        transaction={SAMPLE_TRANSACTION}
        revision={1}
        canRestore={true}
        onRestored={() => {}}
      />,
      { queryClient },
    );

    const restoreBtn = screen.getByRole("button", {
      name: messages.fa.transactionRevisionRestore,
    });
    assert.ok(restoreBtn.classList.contains("min-h-11"));
    assert.ok(restoreBtn.classList.contains("bg-primary"));
    assert.equal(restoreBtn.classList.contains("border-input"), false);
  });

  it("keeps a 44px touch target on the timeline void button without conflicting h-7/h-8 heights", () => {
    renderWithProviders(
      <TransactionPaymentsTimeline
        transaction={SAMPLE_TRANSACTION}
        canVoid={true}
        onVoid={() => {}}
      />,
    );

    const voidBtn = screen.getByRole("button", {
      name: messages.fa.voidPayment,
    });
    assert.ok(voidBtn.classList.contains("min-h-11"));
    assert.equal(voidBtn.classList.contains("h-7"), false);
  });
});
