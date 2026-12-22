import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../../lib/i18n";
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
} from "../api/keys";
import { AttachmentItemRow } from "./AttachmentItemRow";
import { TransactionDetailDialog } from "./TransactionDetailDialog";
import { TransactionDetailView } from "./TransactionDetailView";

const SAMPLE_TRANSACTION = {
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
} as unknown as Transaction;

describe("TransactionDetailDialog layout and detail view", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListAccs = opsApi.listAccounts.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origGetMoney = opsApi.getMoneyAccount.bind(opsApi);
  const origListReconciliations =
    opsApi.listMoneyAccountReconciliations.bind(opsApi);
  const origGetProvider = opsApi.getProvider.bind(opsApi);
  const origDownload = opsApi.downloadTransactionFile.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listAccounts = origListAccs;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.getMoneyAccount = origGetMoney;
    opsApi.listMoneyAccountReconciliations = origListReconciliations;
    opsApi.getProvider = origGetProvider;
    opsApi.downloadTransactionFile = origDownload;
  });

  function makeClient() {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, []);
    queryClient.setQueryData(financeAccountKeys.list("", true), []);
    queryClient.setQueryData(moneyAccountKeys.list("", true), []);
    opsApi.listTransactionCategories = async () => [];
    opsApi.listAccounts = async () => [];
    opsApi.listMoneyAccounts = async () => [];
    return queryClient;
  }

  it("renders a full ResponsiveSheet with pinned footer outside the scroll container and a single close control", () => {
    seedTestSession(["finance.entries.read"]);
    renderWithProviders(
      <TransactionDetailDialog
        transaction={SAMPLE_TRANSACTION}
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
    assert.ok(scrollBody);
    assert.equal(scrollBody.contains(recordBtn), true);
    assert.equal(recordBtn.closest("[data-slot='sheet-footer']"), null);
    const footer = dialog.querySelector("[data-slot='sheet-footer']");
    assert.ok(footer);
    assert.equal(footer.childElementCount, 0);
  });

  it("shows compact preview actions when a legacy photo is attached and an empty state otherwise", () => {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeClient();
    opsApi.downloadTransactionFile = async () =>
      new Blob(["x"], { type: "image/jpeg" });

    renderWithProviders(
      <TransactionDetailView
        transaction={SAMPLE_TRANSACTION}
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

    assert.ok(screen.getByText(messages.fa.transactionNoPhoto));
    assert.ok(
      screen.getByRole("progressbar", {
        name: `۴۰${messages.fa.paidProgress}`,
      }),
    );
    assert.ok(screen.getByText(messages.fa.paidAmount));
    assert.ok(screen.getByText(messages.fa.remainingAmount));

    cleanup();

    renderWithProviders(
      <TransactionDetailView
        transaction={{
          ...SAMPLE_TRANSACTION,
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

  it("opens stacked account detail sheets for transfer from/to accounts and returns to the transaction on close", () => {
    seedTestSession(["finance.entries.read", "finance.accounts.read"]);
    const queryClient = makeClient();
    const fromAccount = {
      id: "acc-from",
      label: "صندوق شعبه",
      kind: "cash" as const,
      isActive: true,
      isTipBox: false,
      balanceMinor: 1_000_000,
    };
    const toAccount = {
      id: "acc-to",
      label: "حساب بانکی",
      kind: "bank" as const,
      isActive: true,
      isTipBox: false,
      balanceMinor: 5_000_000,
    };
    queryClient.setQueryData(moneyAccountKeys.list("", true), [
      fromAccount,
      toAccount,
    ]);
    opsApi.getMoneyAccount = async (id) =>
      ({
        id,
        label: id === "acc-from" ? "صندوق شعبه" : "حساب بانکی",
        kind: id === "acc-from" ? "cash" : "bank",
        is_active: true,
        is_tip_box: false,
        balance_minor_units: 1_000_000,
      }) as unknown as Awaited<ReturnType<typeof opsApi.getMoneyAccount>>;
    opsApi.listMoneyAccountReconciliations = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });

    const transferTransaction = {
      ...SAMPLE_TRANSACTION,
      type: "transfer" as const,
      accountId: "acc-from",
      toMoneyAccountId: "acc-to",
      moneyAccountName: "صندوق شعبه",
      toMoneyAccountName: "حساب بانکی",
    } as unknown as Transaction;

    let closed = false;
    renderWithProviders(
      <TransactionDetailDialog
        transaction={transferTransaction}
        open={true}
        categoryName={undefined}
        uploaderName="علی"
        canRecord={false}
        canEdit={false}
        canReadHistory={false}
        canRestore={false}
        detailStatus="ready"
        onClose={() => {
          closed = true;
        }}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient },
    );

    const fromBtn = screen.getByRole("button", {
      name: new RegExp(messages.fa.entryFromAccount),
    });
    assert.equal(fromBtn.getAttribute("href"), null);
    fireEvent.click(fromBtn);

    assert.ok(screen.getByRole("heading", { name: "صندوق شعبه" }));
    assert.equal(screen.getAllByRole("dialog", { hidden: true }).length, 2);
    const activeFromDialog = screen.getByRole("dialog");
    assert.ok(
      within(activeFromDialog).getByRole("heading", { name: "صندوق شعبه" }),
    );

    fireEvent.click(
      within(activeFromDialog).getByRole("button", {
        name: messages.fa.close,
      }),
    );
    assert.equal(closed, false);
    assert.equal(screen.getAllByRole("dialog", { hidden: true }).length, 1);
    assert.ok(
      screen.getByRole("heading", { name: messages.fa.transactionDetails }),
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: new RegExp(messages.fa.entryToAccount),
      }),
    );
    assert.ok(screen.getByRole("heading", { name: "حساب بانکی" }));
    assert.equal(screen.getAllByRole("dialog", { hidden: true }).length, 2);
    const activeToDialog = screen.getByRole("dialog");

    fireEvent.click(
      within(activeToDialog).getByRole("button", {
        name: messages.fa.close,
      }),
    );
    assert.equal(closed, false);
    assert.equal(screen.getAllByRole("dialog", { hidden: true }).length, 1);
  });

  it("opens stacked provider detail sheet when tapping provider card and keeps transaction open on close", async () => {
    seedTestSession(["finance.entries.read"]);
    const queryClient = makeClient();
    opsApi.getProvider = async (id) =>
      ({
        id,
        name: "تامین‌کننده نمونه",
        is_active: true,
        summary: {
          expense_count: 1,
          total_minor_units: 1_000_000,
          paid_minor_units: 400_000,
          remaining_minor_units: 600_000,
        },
      }) as unknown as Awaited<ReturnType<typeof opsApi.getProvider>>;

    const transactionWithProvider = {
      ...SAMPLE_TRANSACTION,
      counterpartyPartyId: "prov-1",
      counterpartyName: "تامین‌کننده نمونه",
    } as unknown as Transaction;

    let closed = false;
    renderWithProviders(
      <TransactionDetailDialog
        transaction={transactionWithProvider}
        open={true}
        categoryName="لبنیات"
        uploaderName="علی"
        canRecord={false}
        canEdit={false}
        canReadHistory={false}
        canRestore={false}
        detailStatus="ready"
        onClose={() => {
          closed = true;
        }}
        onRetryDetail={() => {}}
        onRecordPayment={() => {}}
        onVoid={() => {}}
      />,
      { queryClient },
    );

    const providerBtn = screen.getByRole("button", {
      name: new RegExp(messages.fa.provider),
    });
    fireEvent.click(providerBtn);

    assert.equal(screen.getAllByRole("dialog", { hidden: true }).length, 2);
    const activeProviderDialog = screen.getByRole("dialog");
    assert.ok(
      await within(activeProviderDialog).findByRole("heading", {
        name: "تامین‌کننده نمونه",
      }),
    );

    fireEvent.click(
      within(activeProviderDialog).getByRole("button", {
        name: messages.fa.close,
      }),
    );
    assert.equal(closed, false);
    assert.equal(screen.getAllByRole("dialog", { hidden: true }).length, 1);
    assert.ok(
      screen.getByRole("heading", { name: messages.fa.transactionDetails }),
    );
  });

  it("asks confirmation before deleting an attachment and shows a back button in image preview footer", async () => {
    seedTestSession(["finance.entries.read", "finance.entries.write"]);
    const deleted: string[] = [];
    opsApi.downloadEntryAttachmentFile = async () =>
      new Blob(["img"], { type: "image/jpeg" });

    renderWithProviders(
      <AttachmentItemRow
        entryId="exp-1"
        attachment={{
          id: "att-1",
          owner_type: "entry",
          owner_id: "exp-1",
          kind: "receipt",
          caption: null,
          media_type: "image/jpeg",
          original_filename: "receipt.jpg",
          size_bytes: 1024,
          sha256: "abc",
          position: 0,
          created_by_subject: "user-1",
          created_at: "2026-11-01T10:00:00Z",
        }}
        canEdit={true}
        busy={false}
        onSaveCaption={async () => {}}
        onDelete={async (id) => {
          deleted.push(id);
        }}
      />,
      { queryClient: makeClient() },
    );

    const previewBtn = await screen.findByRole("button", {
      name: messages.fa.viewFullImage,
    });
    fireEvent.click(previewBtn);

    const previewDialog = await screen.findByRole("dialog");
    const previewFooter = previewDialog.querySelector(
      "[data-slot='sheet-footer']",
    );
    assert.ok(previewFooter);
    const footerBackBtn = within(previewFooter as HTMLElement).getByRole(
      "button",
      { name: messages.fa.back },
    );
    fireEvent.click(footerBackBtn);

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.removeAttachment }),
    );
    assert.deepEqual(deleted, []);
    const confirmDialog = await screen.findByRole("alertdialog");
    assert.ok(
      within(confirmDialog).getByText(messages.fa.attachmentDeleteTitle),
    );
    fireEvent.click(
      within(confirmDialog).getByRole("button", { name: messages.fa.delete }),
    );
    assert.deepEqual(deleted, ["att-1"]);
  });
});
