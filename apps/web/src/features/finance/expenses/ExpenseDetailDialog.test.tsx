import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import {
  expenseCategoryKeys,
  financeAccountKeys,
  moneyAccountKeys,
} from "../api/keys";
import { ExpenseDetailDialog } from "./ExpenseDetailDialog";
import { ExpenseDetailView } from "./ExpenseDetailView";

const SAMPLE_EXPENSE = {
  id: "exp-1",
  version: 1,
  title: "خرید",
  categoryId: "cat-1",
  amount: 100000,
  paid: 40000,
  remaining: 60000,
  status: "partial",
  isOverdue: false,
  payments: [],
  purchaseAt: "2026-11-01T10:00:00Z",
  uploaderSubject: "u1",
} as unknown as Expense;

describe("ExpenseDetailDialog layout and detail view", () => {
  const origListCats = opsApi.listExpenseCategories.bind(opsApi);
  const origListAccs = opsApi.listAccounts.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origDownload = opsApi.downloadExpenseFile.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listExpenseCategories = origListCats;
    opsApi.listAccounts = origListAccs;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.downloadExpenseFile = origDownload;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(expenseCategoryKeys.all, []);
    queryClient.setQueryData(financeAccountKeys.list("", true), []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    opsApi.listExpenseCategories = async () => [];
    opsApi.listAccounts = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    return queryClient;
  }

  it("renders a full ResponsiveSheet with pinned footer outside the scroll container and a single close control", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithProviders(
      <ExpenseDetailDialog
        expense={SAMPLE_EXPENSE}
        open={true}
        categoryName="لبنیات"
        uploaderName="علی"
        canRecord={true}
        canEdit={false}
        canReadHistory={false}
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
    assert.ok(dialog.className.includes("max-md:h-dvh"));

    const closeButtons = within(dialog).getAllByRole("button", {
      name: messages.fa.close,
    });
    assert.equal(closeButtons.length, 1);

    const recordBtn = within(dialog).getByRole("button", {
      name: messages.fa.recordPayment,
    });
    const scrollContainers = dialog.querySelectorAll(".overflow-y-auto");
    assert.equal(scrollContainers.length, 1);
    const scrollBody = scrollContainers[0];
    assert.equal(dialog.querySelectorAll(".overscroll-contain").length, 1);
    const footer = recordBtn.closest("[data-slot='sheet-footer']");
    assert.ok(scrollBody);
    assert.ok(footer);
    assert.equal(scrollBody.contains(recordBtn), false);
    assert.ok(
      (scrollBody.compareDocumentPosition(footer) &
        Node.DOCUMENT_POSITION_FOLLOWING) !==
        0,
    );
    assert.ok(footer.className.includes("safe-area-inset-bottom"));
  });

  it("shows compact preview actions when a legacy photo is attached and an empty state otherwise", () => {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeClient();
    opsApi.downloadExpenseFile = async () =>
      new Blob(["x"], { type: "image/jpeg" });

    renderWithProviders(
      <ExpenseDetailView
        expense={SAMPLE_EXPENSE}
        categoryName="لبنیات"
        uploaderName="علی"
        canRecord={false}
        detailStatus="ready"
        notice={null}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient },
    );

    assert.ok(screen.getByText(messages.fa.expenseNoPhoto));
    assert.ok(
      screen.getByRole("progressbar", {
        name: `۴۰${messages.fa.paidProgress}`,
      }),
    );
    assert.ok(screen.getByText(messages.fa.paidAmount));
    assert.ok(screen.getByText(messages.fa.remainingAmount));

    cleanup();

    renderWithProviders(
      <ExpenseDetailView
        expense={{
          ...SAMPLE_EXPENSE,
          mediaType: "image/jpeg",
          originalFilename: "receipt.jpg",
        }}
        categoryName="لبنیات"
        uploaderName="علی"
        canRecord={false}
        detailStatus="ready"
        notice={null}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient },
    );

    assert.ok(screen.getByRole("button", { name: messages.fa.viewFullImage }));
    assert.ok(screen.getByText(messages.fa.downloadImage));
  });
});
