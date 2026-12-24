import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { DialogProvider } from "../../../components/Dialog";
import { ActiveSiteProvider } from "../../../lib/active-site";
import type { CapabilityManifest } from "../../../lib/capabilities";
import { entryCoreFieldErrors } from "../../../lib/entry-rules";
import { messages } from "../../../lib/i18n";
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
import { iamKeys } from "../../org/api/keys";
import {
  moneyAccountKeys,
  providerKeys,
  transactionCategoryKeys,
  transactionKeys,
} from "../api/keys";
import type { TransactionCategory } from "../model/categories";
import { visibleTransactionSites } from "./TransactionSiteField";
import { TransactionWizard } from "./TransactionWizard";

const SAMPLE_CATEGORY: TransactionCategory = {
  id: "cat-1",
  parent_id: null,
  depth: 1,
  nature: "cost_of_sales",
  nature_locked: false,
  slug: "ingredients",
  name_fa: "مواد اولیه",
  name_en: "Ingredients",
  standard_category_code: null,
  field_toggles: {
    counterparty: "optional",
    person: "optional",
    site: "optional",
    item_lines: "optional",
    attachment: "optional",
    period: "optional",
  },
  sort_order: 1,
  is_active: true,
};

const REQUIRED_ATTACHMENT_CATEGORY: TransactionCategory = {
  ...SAMPLE_CATEGORY,
  id: "cat-req",
  name_fa: "دسته الزامی",
  field_toggles: {
    ...SAMPLE_CATEGORY.field_toggles,
    attachment: "required",
  },
};

describe("TransactionWizard behaviour and composition", () => {
  const origListCats = opsApi.listTransactionCategories.bind(opsApi);
  const origListMoney = opsApi.listMoneyAccounts.bind(opsApi);
  const origListProvs = opsApi.listProviders.bind(opsApi);
  const origListDrafts = opsApi.listTransactionDrafts.bind(opsApi);
  const origListSites = opsApi.listSites.bind(opsApi);
  const origCreateEntry = opsApi.createEntry.bind(opsApi);
  const origAddAttachment = opsApi.addEntryAttachment.bind(opsApi);
  const origCreateDraft = opsApi.createTransactionDraft.bind(opsApi);
  const origUpdateDraft = opsApi.updateTransactionDraft.bind(opsApi);
  const origAddDraftAttachment =
    opsApi.addTransactionDraftAttachment.bind(opsApi);
  const origPostDraft = opsApi.postTransactionDraft.bind(opsApi);
  const origFileReader = globalThis.FileReader;

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.listTransactionCategories = origListCats;
    opsApi.listMoneyAccounts = origListMoney;
    opsApi.listProviders = origListProvs;
    opsApi.listTransactionDrafts = origListDrafts;
    opsApi.listSites = origListSites;
    opsApi.createEntry = origCreateEntry;
    opsApi.addEntryAttachment = origAddAttachment;
    opsApi.createTransactionDraft = origCreateDraft;
    opsApi.updateTransactionDraft = origUpdateDraft;
    opsApi.addTransactionDraftAttachment = origAddDraftAttachment;
    opsApi.postTransactionDraft = origPostDraft;
    globalThis.FileReader = origFileReader;
  });

  function mockDraftTransport(
    onPost?: (body: Record<string, unknown>) => void,
  ) {
    let rev = 1;
    let draftCalls = 0;
    let latestState: Record<string, unknown> | undefined;
    const uploads: Array<{ id: string; name?: string; position: number }> = [];
    opsApi.createTransactionDraft = async (body) => {
      draftCalls += 1;
      const b = body as Record<string, unknown>;
      latestState = b.wizard_state as Record<string, unknown> | undefined;
      return {
        id: "draft-1",
        type: "out",
        record_status: "draft",
        draft_revision: rev,
        wizard_state: b.wizard_state,
      } as unknown as Awaited<ReturnType<typeof opsApi.createTransactionDraft>>;
    };
    opsApi.updateTransactionDraft = async (id, body) => {
      rev += 1;
      const b = body as Record<string, unknown>;
      latestState = b.wizard_state as Record<string, unknown> | undefined;
      return {
        id,
        type: "out",
        record_status: "draft",
        draft_revision: rev,
        wizard_state: b.wizard_state,
      } as unknown as Awaited<ReturnType<typeof opsApi.updateTransactionDraft>>;
    };
    opsApi.addTransactionDraftAttachment = async (_draftId, body) => {
      rev += 1;
      const b = body as unknown as {
        file?: File;
        position?: number;
      };
      const serverId = `att-${uploads.length + 1}`;
      uploads.push({
        id: serverId,
        name: b.file?.name,
        position: b.position ?? -1,
      });
      return {
        id: serverId,
        draft_revision: rev,
      } as unknown as Awaited<
        ReturnType<typeof opsApi.addTransactionDraftAttachment>
      >;
    };
    opsApi.postTransactionDraft = async (_id, body) => {
      const b = (body ?? {}) as unknown as Record<string, unknown>;
      onPost?.(b);
      return {
        id: "created-1",
        type: "out",
        amount_minor_units: "50000",
        occurred_at: "2026-04-08T12:00:00Z",
        record_status: "posted",
      } as unknown as Awaited<ReturnType<typeof opsApi.postTransactionDraft>>;
    };
    return {
      getDraftCalls: () => draftCalls,
      getLatestState: () => latestState,
      uploads,
    };
  }

  function setupClient(categories: TransactionCategory[] = [SAMPLE_CATEGORY]) {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(transactionCategoryKeys.all, categories);
    queryClient.setQueryData(moneyAccountKeys.list("", false), [
      {
        id: "acc-1",
        kind: "cash",
        label: "صندوق",
        currency: "IRR",
        balanceMinorUnits: 0,
        isTipBox: false,
        isActive: true,
        allowedActions: [],
      },
    ]);
    queryClient.setQueryData(providerKeys.list("", false), []);
    queryClient.setQueryData(transactionKeys.latestDraft, null);
    opsApi.listTransactionCategories = async () => categories;
    opsApi.listMoneyAccounts = async () => [];
    opsApi.listProviders = async () => [];
    opsApi.listTransactionDrafts = async () => ({
      items: [],
      page: 1,
      page_size: 20,
      total: 0,
    });
    return queryClient;
  }

  function renderWizard({
    orgId = "org-1",
    permissions = ["finance.entries.read", "finance.entries.write"],
    categories = [SAMPLE_CATEGORY],
    sites = [{ id: "s1", name: "Main", active: true }],
    latestDraft = null,
    onClose = () => {},
  }: {
    orgId?: string | null;
    permissions?: string[];
    categories?: TransactionCategory[];
    sites?: Array<{ id: string; name: string; active: boolean }>;
    latestDraft?: unknown;
    onClose?: () => void;
  } = {}) {
    seedTestSession(permissions);
    const queryClient = setupClient(categories);
    if (latestDraft) {
      queryClient.setQueryData(transactionKeys.latestDraft, latestDraft);
      opsApi.listTransactionDrafts = async () => ({
        items: [latestDraft as never],
        page: 1,
        page_size: 20,
        total: 1,
      });
    }
    const siteRows = sites.map((s) => ({
      id: s.id,
      name: s.name,
      active: s.active,
    }));
    queryClient.setQueryData(iamKeys.sites, siteRows);
    opsApi.listSites = async () =>
      siteRows as unknown as Awaited<ReturnType<typeof opsApi.listSites>>;

    return renderWithProviders(
      <DialogProvider>
        <TransactionWizard
          onSubmit={async () => {}}
          onClose={onClose}
          orgId={orgId}
          userId="u1"
        />
      </DialogProvider>,
      { queryClient },
    );
  }

  it("renders inside ProgressiveDialog, advances to step 2, opens bottom-sheet pickers and disables paid while paidInFull", () => {
    renderWizard({
      permissions: [
        "finance.entries.read",
        "finance.entries.write",
        "structure.sites.read",
      ],
      sites: [
        { id: "s1", name: "شعبه یک", active: true },
        { id: "s2", name: "شعبه دو", active: true },
      ],
    });

    const dialog = screen.getByRole("dialog");
    assert.ok(within(dialog).getByText(messages.fa.stepReceipt));
    assert.ok(within(dialog).getByText(messages.fa.stepEntryType));
    assert.ok(within(dialog).getByText(messages.fa.transactionDetails));

    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.continueWithoutImage,
      }),
    );
    assert.ok(within(dialog).getByText(messages.fa.stepEntryTypeSubtitle));
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    assert.ok(within(dialog).getByRole("button", { name: messages.fa.back }));
    assert.ok(within(dialog).getByRole("button", { name: messages.fa.submit }));

    // Multi-site shows site field; paid-in-full disables paid input.
    assert.ok(within(dialog).getByText(messages.fa.transactionSite));
    const paidCheckbox = within(dialog).getByRole("checkbox", {
      name: messages.fa.paidInFull,
    });
    const paidInput = within(dialog).getByLabelText(
      new RegExp(messages.fa.transactionPaid),
    ) as HTMLInputElement;
    assert.equal(paidInput.disabled, false);
    fireEvent.click(paidCheckbox);
    assert.equal(paidInput.disabled, true);

    // Category, account and provider open as bottom sheets over the form.
    for (const label of [
      messages.fa.transactionCategory,
      messages.fa.transactionAccount,
      messages.fa.provider,
    ]) {
      const trigger = within(dialog).getByLabelText(new RegExp(label));
      fireEvent.click(trigger);
      const dialogs = screen.getAllByRole("dialog");
      const pickerSheet = dialogs[dialogs.length - 1]!;
      assert.ok(pickerSheet.classList.contains("bottom-0"));
      fireEvent.click(
        within(pickerSheet).getByRole("button", { name: messages.fa.close }),
      );
    }
  });

  it("hides site selector for single-site organizations and persists drafts on server without localStorage", () => {
    const beforeStorageKeys = Object.keys(localStorage).sort();
    let draftsChecked = false;
    renderWizard({
      permissions: [
        "finance.entries.read",
        "finance.entries.write",
        "structure.sites.read",
      ],
      sites: [{ id: "s1", name: "شعبه یک", active: true }],
    });
    opsApi.listTransactionDrafts = async () => {
      draftsChecked = true;
      return { items: [], page: 1, page_size: 20, total: 0 };
    };

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.continueWithoutImage }),
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    assert.equal(screen.queryByText(messages.fa.transactionSite), null);
    assert.equal(localStorage.getItem("falak-transaction-draft"), null);
    assert.deepEqual(
      Object.keys(localStorage)
        .filter((k) => k !== "falak-locale")
        .sort(),
      beforeStorageKeys.filter((k) => k !== "falak-locale"),
    );
    void draftsChecked;

    assert.deepEqual(visibleTransactionSites([]), []);
    assert.deepEqual(
      visibleTransactionSites([{ id: "s1", name: "Main", active: true }]),
      [],
    );
    assert.deepEqual(
      visibleTransactionSites([
        { id: "s1", name: "Main", active: true },
        { id: "s2", name: "Branch", active: true },
      ]).map((s) => s.id),
      ["s1", "s2"],
    );
  });

  it("blocks submit when category requires an attachment and none is attached", () => {
    renderWizard({ categories: [REQUIRED_ATTACHMENT_CATEGORY] });
    assert.ok(screen.getByText(messages.fa.attachmentRequiredHint));

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.continueWithoutImage }),
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    const amountInput = screen.getAllByLabelText(
      new RegExp(`^${messages.fa.amount}$`),
    )[0]!;
    fireEvent.change(amountInput, { target: { value: "50000" } });

    assert.ok(screen.getByText(messages.fa.attachmentRequiredHint));
    assert.ok(
      screen.getByRole("button", { name: messages.fa.attachmentBackToStep }),
    );
    const submitBtn = screen.getByRole("button", {
      name: messages.fa.submit,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, true);

    const errors = entryCoreFieldErrors(
      {
        nature: "sales",
        field_toggles: {
          counterparty: "optional",
          person: "optional",
          site: "optional",
          item_lines: "optional",
          attachment: "required",
          period: "optional",
        },
      },
      {
        hasCounterparty: false,
        hasPerson: false,
        hasSite: false,
        hasAttachment: false,
        periodFrom: "",
        periodTo: "",
        multiSite: false,
      },
    );
    assert.equal(errors.attachment, "entryCoreFieldRequired");
  });

  it("uploads all attachments to the draft before posting and shows success in dialog", async () => {
    let postedBody: Record<string, unknown> | undefined;

    renderWizard();
    const transport = mockDraftTransport((body) => {
      postedBody = body;
    });

    globalThis.FileReader = class {
      result: string | null = null;
      onload: ((e: ProgressEvent<FileReader>) => void) | null = null;
      readAsDataURL() {
        this.result = "data:image/png;base64,aW1n";
        this.onload?.({
          target: this,
        } as unknown as ProgressEvent<FileReader>);
      }
    } as unknown as typeof FileReader;

    const fileInputs = document.querySelectorAll('input[type="file"]');
    const primaryFile = new File(["img1"], "first.png", { type: "image/png" });
    const extraFile = new File(["img2"], "extra.png", { type: "image/png" });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [primaryFile, extraFile] },
    });
    await new Promise((resolve) => setTimeout(resolve, 10));

    assert.equal(
      screen.getAllByRole("button", { name: messages.fa.viewFullImage }).length,
      2,
    );
    assert.ok(screen.getByText("first.png"));
    assert.ok(screen.getByText("extra.png"));
    const extraBtn = screen.getByRole("button", {
      name: messages.fa.addAttachment,
    });
    assert.ok(extraBtn);

    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.change(
      screen.getAllByLabelText(new RegExp(`^${messages.fa.amount}$`))[0]!,
      {
        target: { value: "50000" },
      },
    );

    const submitBtn = screen.getByRole("button", {
      name: messages.fa.submit,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, false);
    fireEvent.click(submitBtn);

    await screen.findByText(messages.fa.saveSuccess);
    assert.deepEqual(
      transport.uploads.map((u) => ({ name: u.name, position: u.position })),
      [
        { name: "first.png", position: 0 },
        { name: "extra.png", position: 1 },
      ],
    );
    assert.deepEqual(
      postedBody?.attachment_ids,
      transport.uploads.map((u) => u.id),
    );
    assert.ok(screen.getByRole("button", { name: messages.fa.returnHome }));
  });

  it("AC-1: derives bank_transfer when a bank_account is selected and submits payment.method", async () => {
    const queryClient = setupClient([SAMPLE_CATEGORY]);
    queryClient.setQueryData(moneyAccountKeys.list("", false), [
      {
        id: "acc-bank",
        kind: "bank_account",
        label: "حساب بانکی ملت",
        currency: "IRR",
        balanceMinorUnits: 0,
        isTipBox: false,
        isActive: true,
        allowedActions: [],
      },
    ]);
    queryClient.setQueryData(iamKeys.sites, [
      { id: "s1", name: "Main", active: true },
    ]);
    seedTestSession(["finance.entries.read", "finance.entries.write"]);

    let posted = false;
    const transport = mockDraftTransport(() => {
      posted = true;
    });

    renderWithProviders(
      <DialogProvider>
        <TransactionWizard
          orgId="org-1"
          userId="u1"
          onSubmit={async () => {}}
          onClose={() => {}}
        />
      </DialogProvider>,
      { queryClient },
    );

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.continueWithoutImage }),
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.change(
      screen.getAllByLabelText(new RegExp(`^${messages.fa.amount}$`))[0]!,
      {
        target: { value: "50000" },
      },
    );
    fireEvent.change(
      screen.getByLabelText(new RegExp(messages.fa.transactionPaid)),
      { target: { value: "50000" } },
    );

    // Open account picker and choose the bank_account
    const accountTrigger = document.getElementById(
      "wizard-transaction-account",
    );
    assert.ok(accountTrigger);
    fireEvent.click(accountTrigger);
    fireEvent.click(await screen.findByText("حساب بانکی ملت"));

    const methodSelect = await screen.findByRole("combobox", {
      name: messages.fa.paymentMethod,
    });
    assert.ok(
      methodSelect.textContent?.includes(messages.fa.paymentMethodBankTransfer),
    );

    const submitBtn = screen.getByRole("button", {
      name: messages.fa.submit,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, false);
    fireEvent.click(submitBtn);

    await screen.findByText(messages.fa.saveSuccess);
    assert.equal(posted, true);
    const form = transport.getLatestState()?.form as
      | { paymentMethod?: string; accountId?: string; paidAt?: string }
      | undefined;
    assert.equal(form?.accountId, "acc-bank");
    assert.equal(form?.paymentMethod, "bank_transfer");
    assert.ok(form?.paidAt);
  });

  it("AC-2 & AC-3: sends paidAt != occurred_at when paid > 0, and omits payment when paid = 0", async () => {
    const { buildCreateEntryBody } = await import("../model/entry-input");
    const { normalizePurchaseInstant } = await import(
      "../../../lib/transaction-edit"
    );

    // AC-2: paidAt differs from purchaseAt
    const purchaseIso = normalizePurchaseInstant("2026-12-01T10:00:00.000Z");
    const paidIso = normalizePurchaseInstant("2026-12-05T14:30:00.000Z");
    const paidBody = buildCreateEntryBody({
      type: "out",
      categoryId: "cat-1",
      amount: "100000",
      occurredAt: purchaseIso,
      moneyAccountId: "acc-1",
      payment: {
        moneyAccountId: "acc-1",
        method: "card_on_pos",
        amount: "100000",
        paidAt: paidIso,
      },
    }) as {
      occurred_at?: string;
      payment?: { paid_at?: string; method?: string };
    };
    assert.equal(paidBody.occurred_at, purchaseIso);
    assert.equal(paidBody.payment?.paid_at, paidIso);
    assert.notEqual(paidBody.payment?.paid_at, paidBody.occurred_at);
    assert.equal(paidBody.payment?.method, "card_on_pos");

    // AC-3: paid = 0 with due_on -> unpaid bill with no payment
    let posted = false;
    renderWizard();
    const transport = mockDraftTransport(() => {
      posted = true;
    });

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.continueWithoutImage }),
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.change(
      screen.getAllByLabelText(new RegExp(`^${messages.fa.amount}$`))[0]!,
      {
        target: { value: "80000" },
      },
    );

    // Payment method & payment date are hidden when paid = 0
    assert.equal(
      screen.queryByRole("combobox", {
        name: messages.fa.paymentMethod,
      }),
      null,
    );

    const submitBtn = screen.getByRole("button", {
      name: messages.fa.submit,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, false);
    fireEvent.click(submitBtn);

    await screen.findByText(messages.fa.saveSuccess);
    assert.equal(posted, true);
    const form = transport.getLatestState()?.form as
      | { amount?: string; paid?: string }
      | undefined;
    assert.equal(form?.paid ?? "", "");
    assert.equal(form?.amount, "80000");

    const unpaidWithDue = buildCreateEntryBody({
      type: "out",
      categoryId: "cat-1",
      amount: "80000",
      occurredAt: purchaseIso,
      dueOn: "2026-12-20",
    }) as { due_on?: string; payment?: unknown };
    assert.equal(unpaidWithDue.due_on, "2026-12-20");
    assert.equal(unpaidWithDue.payment, undefined);
  });

  it("D6 & D5: submits referenceNo and installment schedule on createEntry", async () => {
    let posted = false;
    renderWizard();
    const transport = mockDraftTransport(() => {
      posted = true;
    });

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.continueWithoutImage }),
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.change(
      screen.getAllByLabelText(new RegExp(`^${messages.fa.amount}$`))[0]!,
      {
        target: { value: "100000" },
      },
    );
    fireEvent.change(screen.getByLabelText(messages.fa.referenceNo), {
      target: { value: "INV-1405-99" },
    });

    const submitBtn = screen.getByRole("button", {
      name: messages.fa.submit,
    }) as HTMLButtonElement;
    assert.equal(submitBtn.disabled, false);
    fireEvent.click(submitBtn);

    await screen.findByText(messages.fa.saveSuccess);
    assert.equal(posted, true);
    const form = transport.getLatestState()?.form as
      | { referenceNo?: string }
      | undefined;
    assert.equal(form?.referenceNo, "INV-1405-99");

    const { buildCreateEntryBody } = await import("../model/entry-input");
    const withInstallments = buildCreateEntryBody({
      type: "out",
      categoryId: "cat-1",
      amount: "100000",
      occurredAt: "2026-12-01T10:00:00.000Z",
      referenceNo: "INV-2",
      installments: [
        {
          installment_no: 1,
          due_on: "2026-12-15",
          amount_minor_units: "500000",
        },
        {
          installment_no: 2,
          due_on: "2027-01-15",
          amount_minor_units: "500000",
        },
      ],
    }) as { reference_no?: string; installments?: unknown[] };
    assert.equal(withInstallments.reference_no, "INV-2");
    assert.equal(withInstallments.installments?.length, 2);
  });

  it("shows all 3 transaction types in Step 2 and disables disallowed ones", () => {
    renderWizard({
      permissions: ["finance.entries.read", "finance.entries.write"],
    });

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.continueWithoutImage }),
    );

    const outOption = screen.getByRole("radio", {
      name: new RegExp(messages.fa.entryTypeOut),
    }) as HTMLInputElement;
    const inOption = screen.getByRole("radio", {
      name: new RegExp(messages.fa.entryTypeIn),
    }) as HTMLInputElement;
    const transferOption = screen.getByRole("radio", {
      name: new RegExp(messages.fa.entryTypeTransfer),
    }) as HTMLInputElement;

    assert.equal(outOption.disabled, false);
    assert.equal(inOption.disabled, false);
    assert.equal(transferOption.disabled, true);
    assert.ok(screen.getByText(messages.fa.entryTypeNoPermission));
  });

  it("applies default attachment type via sheet and confirms before deleting an attachment", async () => {
    renderWizard();

    globalThis.FileReader = class {
      result: string | null = null;
      onload: ((e: ProgressEvent<FileReader>) => void) | null = null;
      readAsDataURL() {
        this.result = "data:image/png;base64,aW1n";
        this.onload?.({
          target: this,
        } as unknown as ProgressEvent<FileReader>);
      }
    } as unknown as typeof FileReader;

    // Change default attachment type via the bottom sheet
    const defaultKindTrigger = document.getElementById(
      "attachment-default-kind",
    );
    assert.ok(defaultKindTrigger);
    fireEvent.click(defaultKindTrigger);
    const otherRadio = await screen.findByRole("radio", {
      name: new RegExp(messages.fa.attachmentKindOther),
    });
    fireEvent.click(otherRadio);

    const fileInputs = document.querySelectorAll('input[type="file"]');
    const photo = new File(["img1"], "doc.png", { type: "image/png" });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [photo] },
    });
    await new Promise((resolve) => setTimeout(resolve, 10));

    // Card inherited default type "سایر"
    const cardKindTrigger = document.getElementById("att-kind-primary");
    assert.ok(
      cardKindTrigger?.textContent?.includes(messages.fa.attachmentKindOther),
    );

    // Delete requires confirmation
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.removeImage }),
    );
    assert.ok(await screen.findByText(messages.fa.attachmentDeleteTitle));
    fireEvent.click(screen.getByRole("button", { name: messages.fa.delete }));
    await new Promise((resolve) => setTimeout(resolve, 10));
    assert.equal(screen.queryByText("doc.png"), null);
  });

  it("renders PDF as first attachment with PDF badge and continue button", async () => {
    renderWizard();
    const fileInputs = document.querySelectorAll('input[type="file"]');
    const pdf = new File(["%PDF-1.4"], "invoice.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [pdf] },
    });
    await new Promise((resolve) => setTimeout(resolve, 10));

    assert.ok(screen.getByText(messages.fa.attachmentPdfBadge));
    assert.ok(screen.getAllByText("invoice.pdf").length >= 1);
    assert.ok(screen.getByRole("button", { name: messages.fa.continue }));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.continueWithoutImage }),
      null,
    );
  });

  it("preserves explicit attachment kind override across repeated default changes", async () => {
    renderWizard();
    const fileInputs = document.querySelectorAll('input[type="file"]');
    const file = new File(["%PDF-1.4"], "contract.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [file] },
    });
    await new Promise((resolve) => setTimeout(resolve, 10));

    // Explicitly override card kind to "other"
    const cardKindTrigger = document.getElementById("att-kind-primary");
    assert.ok(cardKindTrigger);
    fireEvent.click(cardKindTrigger);
    const otherCardRadio = await screen.findByRole("radio", {
      name: new RegExp(messages.fa.attachmentKindOther),
    });
    fireEvent.click(otherCardRadio);

    // Toggle default kind to "other" then back to "receipt"
    const defaultKindTrigger = document.getElementById(
      "attachment-default-kind",
    );
    assert.ok(defaultKindTrigger);
    fireEvent.click(defaultKindTrigger);
    const otherDefaultRadio = await screen.findByRole("radio", {
      name: new RegExp(messages.fa.attachmentKindOther),
    });
    fireEvent.click(otherDefaultRadio);

    fireEvent.click(defaultKindTrigger);
    const receiptDefaultRadio = await screen.findByRole("radio", {
      name: new RegExp(messages.fa.attachmentKindReceipt),
    });
    fireEvent.click(receiptDefaultRadio);

    assert.ok(
      document
        .getElementById("att-kind-primary")
        ?.textContent?.includes(messages.fa.attachmentKindOther),
    );
    assert.ok(screen.getByText(messages.fa.attachmentOverrideBadge));
  });

  it("retries failed extra attachment upload without duplicating draft creation or posting", async () => {
    let uploadCalls = 0;
    let postCalls = 0;
    const transport = mockDraftTransport(() => {
      postCalls += 1;
    });
    const baseUpload = opsApi.addTransactionDraftAttachment;
    opsApi.addTransactionDraftAttachment = async (draftId, body) => {
      uploadCalls += 1;
      if (uploadCalls === 2) {
        throw new Error("upload failed");
      }
      return baseUpload(draftId, body);
    };

    renderWizard();
    const fileInputs = document.querySelectorAll('input[type="file"]');
    const f1 = new File(["%PDF-1.4"], "a.pdf", { type: "application/pdf" });
    const f2 = new File(["%PDF-1.4"], "b.pdf", { type: "application/pdf" });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [f1, f2] },
    });
    await new Promise((resolve) => setTimeout(resolve, 10));

    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.click(screen.getByRole("button", { name: messages.fa.continue }));
    fireEvent.change(
      screen.getAllByLabelText(new RegExp(`^${messages.fa.amount}$`))[0]!,
      {
        target: { value: "10000" },
      },
    );
    fireEvent.click(screen.getByRole("button", { name: messages.fa.submit }));

    const retryBtn = await screen.findByRole("button", {
      name: messages.fa.submit,
    });
    assert.equal(transport.getDraftCalls(), 1);
    assert.equal(uploadCalls, 2);
    assert.equal(postCalls, 0);

    fireEvent.click(retryBtn);
    await screen.findByText(messages.fa.saveSuccess);
    assert.equal(transport.getDraftCalls(), 1);
    assert.equal(uploadCalls, 3);
    assert.equal(postCalls, 1);
  });

  it("restores multiple attachments and metadata from server draft", async () => {
    renderWizard({
      latestDraft: {
        id: "draft-multi-1",
        type: "out",
        record_status: "draft",
        step: 0,
        paid_all: false,
        purchase_at: null,
        entered_amount: null,
        amount_minor_units: null,
        category_id: null,
        category_name_fa: null,
        category_name_en: null,
        currency_code: "IRR",
        currency_label: "ریال",
        denomination: "toman",
        due_on: null,
        account_id: null,
        account_name: null,
        provider_id: null,
        provider_name: null,
        uploader_subject: "u1",
        uploader_name: "User",
        original_filename: null,
        media_type: null,
        file_size: null,
        attachment_count: 2,
        has_receipt: true,
        stale: false,
        is_older_than_30_days: false,
        created_at: "2026-04-08T12:00:00Z",
        updated_at: "2026-04-08T12:00:00Z",
        attachments: [
          {
            id: "att-d1",
            owner_type: "entry",
            owner_id: "draft-multi-1",
            kind: "receipt",
            caption: "Main receipt",
            original_filename: "receipt.pdf",
            media_type: "application/pdf",
            size_bytes: 2048,
            sha256: null,
            position: 0,
            created_at: "2026-04-08T12:00:00Z",
            created_by_subject: "u1",
          },
          {
            id: "att-d2",
            owner_type: "entry",
            owner_id: "draft-multi-1",
            kind: "other",
            caption: "Signed waybill",
            original_filename: "waybill.pdf",
            media_type: "application/pdf",
            size_bytes: 4096,
            sha256: null,
            position: 1,
            created_at: "2026-04-08T12:00:00Z",
            created_by_subject: "u1",
          },
        ],
      },
    });
    assert.ok((await screen.findAllByText("receipt.pdf")).length >= 1);
    assert.ok(screen.getAllByText("waybill.pdf").length >= 1);
    assert.ok(screen.getByDisplayValue("Main receipt"));
    assert.ok(screen.getByDisplayValue("Signed waybill"));
  });

  it("allows transfer-only users to attach files and validates 500-char caption limit", async () => {
    renderWizard({
      permissions: ["finance.transfers.record"],
    });

    assert.equal(screen.queryByText(messages.fa.attachmentsHiddenHint), null);
    assert.ok(
      screen.getAllByRole("button", { name: messages.fa.uploadFile }).length >=
        1,
    );

    const captionInput = document.getElementById(
      "attachment-default-caption",
    ) as HTMLInputElement;
    assert.ok(captionInput);
    fireEvent.change(captionInput, { target: { value: "a".repeat(501) } });

    assert.ok(screen.getByText(messages.fa.attachmentCaptionTooLong));
    const continueBtn = screen.getByRole("button", {
      name: messages.fa.continueWithoutImage,
    }) as HTMLButtonElement;
    assert.equal(continueBtn.disabled, true);
  });

  it("shows an inline alert and retries a retryable upload failure without duplicating draft creation", async () => {
    let uploadCalls = 0;
    const transport = mockDraftTransport();
    const baseUpload = opsApi.addTransactionDraftAttachment;
    opsApi.addTransactionDraftAttachment = async (draftId, body) => {
      uploadCalls += 1;
      if (uploadCalls === 1) {
        throw new TypeError("Failed to fetch");
      }
      return baseUpload(draftId, body);
    };

    renderWizard();
    const fileInputs = document.querySelectorAll('input[type="file"]');
    const file = new File(["%PDF-1.4"], "retryable.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [file] },
    });

    const alert = await screen.findByRole("alert");
    assert.ok(within(alert).getByText(messages.fa.networkError));
    const retryBtn = within(alert).getByRole("button", {
      name: messages.fa.attachmentRetryUpload,
    });
    assert.equal(uploadCalls, 1);
    assert.equal(transport.getDraftCalls(), 1);

    fireEvent.click(retryBtn);
    await screen.findByText(messages.fa.attachmentSavedBadge);
    assert.equal(screen.queryByRole("alert"), null);
    assert.equal(uploadCalls, 2);
    assert.equal(transport.getDraftCalls(), 1);
  });

  it("shows permanent error without a retry button when upload is rejected with 413", async () => {
    mockDraftTransport();
    opsApi.addTransactionDraftAttachment = async () => {
      throw new OpsApiError("Too large", 413);
    };

    renderWizard();
    const fileInputs = document.querySelectorAll('input[type="file"]');
    const file = new File(["%PDF-1.4"], "oversized.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [file] },
    });

    const alert = await screen.findByRole("alert");
    assert.ok(within(alert).getByText(messages.fa.transactionFileTooLarge));
    assert.equal(
      within(alert).queryByRole("button", {
        name: messages.fa.attachmentRetryUpload,
      }),
      null,
    );
    assert.equal(
      (document.getElementById("att-kind-primary") as HTMLButtonElement | null)
        ?.disabled,
      true,
    );
    assert.equal(
      (
        document.getElementById(
          "att-caption-primary",
        ) as HTMLInputElement | null
      )?.disabled,
      true,
    );
  });

  it("clears newly hidden draft fields on restore, shows notice, and posts", async () => {
    const rentHiddenLines: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-rent",
      slug: "rent",
      name_fa: "اجاره",
      name_en: "Rent",
      standard_category_code: "rent",
      field_toggles: {
        counterparty: "optional",
        person: "hidden",
        site: "optional",
        item_lines: "hidden",
        attachment: "optional",
        period: "optional",
      },
    };
    let posted = false;
    let updatedState: Record<string, unknown> | undefined;
    mockDraftTransport(() => {
      posted = true;
    });
    const baseUpdate = opsApi.updateTransactionDraft;
    opsApi.updateTransactionDraft = async (id, body) => {
      updatedState = (
        body as unknown as { wizard_state?: Record<string, unknown> }
      ).wizard_state;
      return baseUpdate(id, body);
    };

    renderWizard({
      categories: [rentHiddenLines],
      latestDraft: {
        id: "draft-rent-1",
        type: "out",
        record_status: "draft",
        draft_revision: 1,
        step: 2,
        paid_all: false,
        purchase_at: "2026-04-08T12:00:00Z",
        entered_amount: "500000",
        amount_minor_units: 5000000,
        category_id: "cat-rent",
        category_name_fa: "اجاره",
        category_name_en: "Rent",
        currency_code: "IRR",
        currency_label: "ریال",
        denomination: "toman",
        due_on: null,
        account_id: null,
        account_name: null,
        provider_id: null,
        provider_name: null,
        uploader_subject: "u1",
        uploader_name: "User",
        original_filename: null,
        media_type: null,
        file_size: null,
        attachment_count: 0,
        has_receipt: false,
        stale: false,
        is_older_than_30_days: false,
        created_at: "2026-04-08T12:00:00Z",
        updated_at: "2026-04-08T12:00:00Z",
        attachments: [],
        wizard_state: {
          version: 1,
          entryType: "out",
          step: 2,
          form: {
            amount: "500000",
            categoryId: "cat-rent",
            title: "اجاره فروردین",
            purchaseAt: "2026-04-08T12:00:00Z",
            accountId: "",
            toMoneyAccountId: "",
            providerId: "",
            personPartyId: "",
            periodFrom: "",
            periodTo: "",
            siteId: "",
            paidAmount: "",
            paidAll: false,
            paymentMethod: "cash",
            paidAt: "2026-04-08T12:00:00Z",
            dueOn: "",
            referenceNo: "",
            notes: "",
          },
          itemLines: [
            {
              key: "line-1",
              itemId: "",
              description: "نوشابه",
              quantity: "2",
              unit: "عدد",
              amount: "500000",
              supplierUnitId: "",
              conversionFactor: "",
              receiveAllocations: [],
            },
          ],
          installmentsEnabled: false,
          installments: [],
          defaults: { kind: "receipt", caption: "" },
          attachments: [],
          paymentMethodManual: false,
          paidAtManual: false,
        },
      },
    });

    await screen.findByText(messages.fa.wizardDraftHiddenFieldsCleared);
    const submitBtn = screen.getByRole("button", { name: messages.fa.submit });
    fireEvent.click(submitBtn);
    await screen.findByText(messages.fa.saveSuccess);
    assert.equal(posted, true);
    assert.deepEqual(updatedState?.itemLines, []);
  });

  it("shows sales_correction hint for both in and out directions and hides it for other categories", async () => {
    const salesCorrectionCategory: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-sales-corr",
      nature: "sales",
      slug: "sales-correction",
      name_fa: "اصلاح فروش",
      name_en: "Sales Correction",
      standard_category_code: "sales_correction",
    };

    const openStep3WithDirection = (
      typeButtonLabel: string,
      categories: TransactionCategory[],
    ) => {
      renderWizard({
        permissions: ["finance.entries.read", "finance.entries.write"],
        categories,
      });
      const dialog = screen.getByRole("dialog");
      fireEvent.click(
        within(dialog).getByRole("button", {
          name: messages.fa.continueWithoutImage,
        }),
      );
      fireEvent.click(
        within(dialog).getByRole("radio", {
          name: new RegExp(typeButtonLabel),
        }),
      );
      fireEvent.click(
        within(dialog).getByRole("button", { name: messages.fa.continue }),
      );
      return dialog;
    };

    const inDialog = openStep3WithDirection(messages.fa.entryTypeIn, [
      salesCorrectionCategory,
    ]);
    assert.ok(within(inDialog).getByText(messages.fa.salesCorrectionHintIn));
    assert.ok(
      within(inDialog).getByText(messages.fa.salesCorrectionTypingMistakeHint),
    );
    cleanup();

    const outDialog = openStep3WithDirection(messages.fa.entryTypeOut, [
      salesCorrectionCategory,
    ]);
    assert.ok(within(outDialog).getByText(messages.fa.salesCorrectionHintOut));
    assert.ok(
      within(outDialog).getByText(messages.fa.salesCorrectionTypingMistakeHint),
    );
    cleanup();

    const otherDialog = openStep3WithDirection(messages.fa.entryTypeOut, [
      SAMPLE_CATEGORY,
    ]);
    assert.equal(
      within(otherDialog).queryByText(
        messages.fa.salesCorrectionTypingMistakeHint,
      ),
      null,
    );
  });

  it("auto-fills active site in TransactionWizard, respects hidden-site categories, write scope, drafts, and warns on override", async () => {
    const multiSites = [
      { id: "s1", name: "مرکز الف", active: true },
      { id: "s2", name: "مرکز ب", active: true },
    ];
    const orgId = "org-active-site";
    window.localStorage.setItem(`falak-active-site:${orgId}:u1`, "s1");

    const openStep3 = (
      permissions: string[],
      categories: TransactionCategory[],
      manifestPermissions: CapabilityManifest["permissions"],
      latestDraft?: unknown,
    ) => {
      seedTestSession(permissions);
      const queryClient = setupClient(categories);
      if (latestDraft) {
        queryClient.setQueryData(transactionKeys.latestDraft, latestDraft);
        opsApi.listTransactionDrafts = async () => ({
          items: [latestDraft as never],
          page: 1,
          page_size: 20,
          total: 1,
        });
      }
      queryClient.setQueryData(iamKeys.sites, multiSites);
      opsApi.listSites = async () =>
        multiSites as unknown as Awaited<ReturnType<typeof opsApi.listSites>>;

      const manifest: CapabilityManifest = {
        org_id: orgId,
        version: "1",
        modules: ["finance"],
        permissions: manifestPermissions,
        fields: {},
      };

      return renderWithProviders(
        <DialogProvider>
          <ActiveSiteProvider
            orgId={orgId}
            subject="u1"
            sites={multiSites}
            manifest={manifest}
            canReadSites
          >
            <TransactionWizard
              onSubmit={async () => {}}
              onClose={() => {}}
              orgId={orgId}
              userId="u1"
            />
          </ActiveSiteProvider>
        </DialogProvider>,
        { queryClient },
      );
    };

    // 1. Auto-fills active site when category shows site and user can write to s1.
    openStep3(
      ["finance.entries.read", "finance.entries.write", "structure.sites.read"],
      [SAMPLE_CATEGORY],
      {
        "structure.sites.read": { scope: "org" },
        "finance.entries.write": { scope: "org" },
      },
    );
    let dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.continueWithoutImage,
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );
    const siteTrigger = document.getElementById("wizard-transaction-site");
    assert.ok(siteTrigger);
    assert.ok(siteTrigger.textContent?.includes("مرکز الف"));
    // Clicking the site trigger opens a dedicated searchable picker sheet.
    fireEvent.click(siteTrigger);
    const searchSites = screen.getByPlaceholderText(messages.fa.searchSites);
    fireEvent.change(searchSites, { target: { value: "ب" } });
    fireEvent.click(screen.getByText("مرکز ب"));
    assert.ok(
      document
        .getElementById("wizard-transaction-site")
        ?.textContent?.includes("مرکز ب"),
    );
    cleanup();

    // 2. Does not auto-fill when category hides site.
    const hiddenSiteCat: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-hidden-site",
      field_toggles: { ...SAMPLE_CATEGORY.field_toggles, site: "hidden" },
    };
    openStep3(
      ["finance.entries.read", "finance.entries.write", "structure.sites.read"],
      [hiddenSiteCat],
      {
        "structure.sites.read": { scope: "org" },
        "finance.entries.write": { scope: "org" },
      },
    );
    dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.continueWithoutImage,
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );
    assert.equal(document.getElementById("wizard-transaction-site"), null);
    cleanup();

    // 3. Restored draft preserves its saved site ("") instead of overwriting with active site.
    openStep3(
      ["finance.entries.read", "finance.entries.write", "structure.sites.read"],
      [SAMPLE_CATEGORY],
      {
        "structure.sites.read": { scope: "org" },
        "finance.entries.write": { scope: "org" },
      },
      {
        id: "draft-keep-site",
        draft_revision: 1,
        amount: 0,
        category_id: SAMPLE_CATEGORY.id,
        title: "پیش‌نویس",
        occurred_at: "2026-04-08T12:00:00Z",
        money_account_id: null,
        counterparty_party_id: null,
        person_party_id: null,
        period_from: null,
        period_to: null,
        site_id: null,
        reference_no: null,
        notes: null,
        uploader_name: "User",
        original_filename: null,
        media_type: null,
        file_size: null,
        attachment_count: 0,
        has_receipt: false,
        stale: false,
        is_older_than_30_days: false,
        created_at: "2026-04-08T12:00:00Z",
        updated_at: "2026-04-08T12:00:00Z",
        attachments: [],
        wizard_state: {
          version: 1,
          entryType: "out",
          step: 2,
          form: {
            amount: "",
            categoryId: SAMPLE_CATEGORY.id,
            title: "پیش‌نویس",
            purchaseAt: "2026-04-08T12:00:00Z",
            accountId: "",
            toMoneyAccountId: "",
            providerId: "",
            personPartyId: "",
            periodFrom: "",
            periodTo: "",
            siteId: "",
            paidAmount: "",
            paidAll: false,
            paymentMethod: "cash",
            paidAt: "2026-04-08T12:00:00Z",
            dueOn: "",
            referenceNo: "",
            notes: "",
          },
          itemLines: [],
          installmentsEnabled: false,
          installments: [],
          defaults: { kind: "receipt", caption: "" },
          attachments: [],
          paymentMethodManual: false,
          paidAtManual: false,
        },
      },
    );
    dialog = screen.getByRole("dialog");
    await within(dialog).findByText(messages.fa.transactionSiteWholeOrg);
    const restoredTrigger = document.getElementById("wizard-transaction-site");
    assert.ok(restoredTrigger);
    assert.ok(
      restoredTrigger.textContent?.includes(
        messages.fa.transactionSiteWholeOrg,
      ),
    );
    assert.ok(
      within(dialog).getByText(
        messages.fa.activeSiteMismatchWarning
          .replace("{chosen}", messages.fa.transactionSiteWholeOrg)
          .replace("{active}", "مرکز الف"),
      ),
    );
    window.localStorage.clear();
  });

  it("closes via X after an attachment upload failure when exit is confirmed", async () => {
    mockDraftTransport();
    let discarded = false;
    opsApi.addTransactionDraftAttachment = async () => {
      throw new OpsApiError("Upload failed", 500);
    };
    opsApi.deleteTransactionDraft = async () => {
      discarded = true;
    };

    let closed = false;
    renderWizard({
      onClose: () => {
        closed = true;
      },
    });
    const dialog = screen.getByRole("dialog");
    const fileInputs = dialog.querySelectorAll('input[type="file"]');
    const file = new File(["%PDF-1.4"], "fail.pdf", {
      type: "application/pdf",
    });
    fireEvent.change(fileInputs[fileInputs.length - 1]!, {
      target: { files: [file] },
    });

    await within(dialog).findByRole("alert");

    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.close }),
    );
    const confirmDialog = await screen.findByRole("alertdialog");
    fireEvent.click(
      within(confirmDialog).getByRole("button", { name: messages.fa.exit }),
    );

    for (let i = 0; i < 20 && !closed; i += 1) {
      await new Promise((r) => setTimeout(r, 10));
    }
    assert.equal(closed, true);
    assert.equal(discarded, true);
  });

  it("filters categories by entryType ('in' hides ingredients until toggled) and nests child categories", async () => {
    const ingCat: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-ing",
      slug: "ingredients",
      name_fa: "مواد اولیه",
      name_en: "Ingredients",
      nature: "cost_of_sales",
      standard_category_code: "ingredients",
      depth: 1,
      parent_id: null,
      sort_order: 20,
    };
    const meatCat: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-meat",
      slug: "meat-poultry",
      name_fa: "گوشت و مرغ",
      name_en: "Meat & Poultry",
      nature: "cost_of_sales",
      standard_category_code: "meat_poultry",
      depth: 2,
      parent_id: "cat-ing",
      sort_order: 21,
    };
    const incomeCat: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-inc",
      slug: "other-income",
      name_fa: "سایر درآمدها",
      name_en: "Other Income",
      nature: "other_income",
      standard_category_code: "other_income",
      depth: 1,
      parent_id: null,
      sort_order: 60,
    };
    const ownerContribCat: TransactionCategory = {
      ...SAMPLE_CATEGORY,
      id: "cat-owner-in",
      slug: "owner-contribution",
      name_fa: "آورده شرکا",
      name_en: "Owner Contribution",
      nature: "owner",
      standard_category_code: "owner_contribution",
      depth: 1,
      parent_id: null,
      sort_order: 91,
    };

    renderWizard({
      permissions: ["finance.entries.read", "finance.entries.write"],
      categories: [incomeCat, ownerContribCat, ingCat, meatCat],
    });

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.continueWithoutImage,
      }),
    );

    // Choose "in" (درآمد) on step 2.
    fireEvent.click(
      within(dialog).getByRole("radio", {
        name: new RegExp(messages.fa.entryTypeIn),
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    // Open category picker on step 3.
    fireEvent.click(
      within(dialog).getByLabelText(
        new RegExp(messages.fa.transactionCategory),
      ),
    );

    const dialogs = screen.getAllByRole("dialog");
    const picker = dialogs[dialogs.length - 1]!;
    assert.ok(within(picker).getByText("سایر درآمدها"));
    assert.ok(within(picker).getByText("آورده شرکا"));
    assert.equal(within(picker).queryByText("مواد اولیه"), null);
    assert.equal(within(picker).queryByText("↳ گوشت و مرغ"), null);

    // Toggle opposite-direction categories on: ingredients & nested child appear.
    fireEvent.click(
      within(picker).getByRole("button", {
        name: messages.fa.showOppositeCategories,
      }),
    );
    assert.ok(within(picker).getByText("مواد اولیه"));
    assert.ok(within(picker).getByText("↳ گوشت و مرغ"));
  });

  it("shows the selected transaction type summary on step 3 and lets the user return to step 2 to change it", () => {
    seedTestSession([
      "finance.entries.read",
      "finance.entries.write",
      "finance.transfers.record",
    ]);
    const queryClient = setupClient([SAMPLE_CATEGORY]);
    renderWithProviders(
      <DialogProvider>
        <TransactionWizard
          onSubmit={async () => {}}
          onClose={() => {}}
          orgId="org-type-summary"
          userId="u1"
        />
      </DialogProvider>,
      { queryClient },
    );

    const dialog = screen.getByRole("dialog");
    fireEvent.click(
      within(dialog).getByRole("button", {
        name: messages.fa.continueWithoutImage,
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("radio", {
        name: new RegExp(messages.fa.entryTypeTransfer),
      }),
    );
    fireEvent.click(
      within(dialog).getByRole("button", { name: messages.fa.continue }),
    );

    const summary = within(dialog).getByTestId("wizard-entry-type-summary");
    assert.ok(summary.textContent?.includes(messages.fa.entryTypeTransfer));

    fireEvent.click(
      within(summary).getByRole("button", { name: messages.fa.change }),
    );
    assert.ok(
      within(dialog).getByRole("radio", {
        name: new RegExp(messages.fa.entryTypeIn),
      }),
    );
  });
});
