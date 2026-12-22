import type {
  TransactionDraft as ApiTransactionDraft,
  TransactionDraftInput,
  TransactionDraftMultipartInput,
  TransactionDraftPostInput,
} from "./api-types";
import { priceDigits } from "./price-format";
import { normalizePurchaseInstant } from "./transaction-edit";

export type DraftPaymentMethod =
  | "cash"
  | "bank_transfer"
  | "card_on_pos"
  | "other";

function toLegacyDraftMethod(
  method: DraftPaymentMethod,
): "cash" | "card" | "transfer" | "other" {
  if (method === "card_on_pos") return "card";
  if (method === "bank_transfer") return "transfer";
  if (method === "other") return "other";
  return "cash";
}

function fromLegacyDraftMethod(
  method: ApiTransactionDraft["payment_method"],
): DraftPaymentMethod {
  if (method === "card") return "card_on_pos";
  if (method === "transfer") return "bank_transfer";
  if (method === "other") return "other";
  return "cash";
}

/**
 * Transaction wizard draft state backed by the server-side `/api/v1/expenses/drafts`
 * endpoints. Drafts are never persisted in browser storage.
 */
export type TransactionWizardDraft = {
  /** 0 is attachments, 1 is transaction type, 2 is details. */
  step: 0 | 1 | 2;
  amount: string;
  categoryId: string;
  title: string;
  purchaseAt: string;
  /** Paid Toman digits; ignored while `paidAll` is set (the total is paid then). */
  paidAmount: string;
  /** "Paid in full" box: the paid amount follows the total. */
  paidAll: boolean;
  paymentMethod?: DraftPaymentMethod;
  paidAt?: string;
  accountId: string;
  providerId: string;
  siteId: string;
  dueOn: string;
  referenceNo?: string;
  notes: string;
  hasFile: boolean;
  fileName?: string;
  fileSize?: number;
};

/** True when the operator has entered nothing worth saving as a server draft. */
export function isEmptyTransactionDraft(
  draft: TransactionWizardDraft,
): boolean {
  return (
    !draft.amount.trim() &&
    !draft.title.trim() &&
    !draft.notes.trim() &&
    !draft.paidAmount.trim() &&
    !draft.accountId &&
    !draft.providerId &&
    !draft.siteId &&
    !draft.dueOn &&
    !draft.referenceNo?.trim() &&
    !draft.hasFile
  );
}

/** Maps a server draft record into the wizard's controlled form state. */
export function draftFromApi(api: ApiTransactionDraft): TransactionWizardDraft {
  const amount = api.entered_amount ? priceDigits(api.entered_amount) : "";
  const paidAmount = api.paid_amount ? priceDigits(api.paid_amount) : "";
  const purchaseAt = normalizePurchaseInstant(api.purchase_at);
  return {
    step: api.step === 1 ? 1 : 0,
    amount,
    categoryId: api.category_id ?? "",
    title: api.title ?? "",
    purchaseAt,
    paidAmount: api.paid_all ? "" : paidAmount,
    paidAll: api.paid_all,
    paymentMethod: fromLegacyDraftMethod(api.payment_method),
    paidAt: normalizePurchaseInstant(api.paid_at ?? "") || purchaseAt,
    accountId: api.account_id ?? "",
    providerId: api.provider_id ?? "",
    siteId: api.site_id ?? "",
    dueOn: api.due_on ?? "",
    referenceNo: api.reference_no ?? "",
    notes: api.notes ?? "",
    hasFile:
      Boolean(api.original_filename) || (api.attachments?.length ?? 0) > 0,
    ...(api.original_filename ? { fileName: api.original_filename } : {}),
    ...(api.file_size !== null ? { fileSize: api.file_size } : {}),
  };
}

function normalizedAmounts(draft: TransactionWizardDraft) {
  const amountDigits = priceDigits(draft.amount);
  const amountNum = Number.parseInt(amountDigits, 10) || 0;
  const paidDigits = draft.paidAll
    ? amountDigits
    : priceDigits(draft.paidAmount);
  const paidNum = Number.parseInt(paidDigits, 10) || 0;
  return { amountNum, paidNum };
}

/** JSON payload for creating or updating a server draft without a new file. */
export function draftToJsonInput(
  draft: TransactionWizardDraft,
  options: { removeFile?: boolean } = {},
): TransactionDraftInput {
  const { amountNum, paidNum } = normalizedAmounts(draft);
  return {
    step: draft.step === 0 ? 0 : 1,
    title: draft.title.trim() || null,
    category_id: draft.categoryId || null,
    amount: amountNum > 0 ? String(amountNum) : null,
    purchase_at: normalizePurchaseInstant(draft.purchaseAt) || null,
    account_id: draft.accountId || null,
    provider_id: draft.providerId || null,
    site_id: draft.siteId || null,
    paid_amount: paidNum > 0 ? String(paidNum) : null,
    payment_method:
      paidNum > 0 ? toLegacyDraftMethod(draft.paymentMethod ?? "cash") : null,
    paid_at:
      paidNum > 0
        ? normalizePurchaseInstant(draft.paidAt || draft.purchaseAt) || null
        : null,
    paid_all: draft.paidAll,
    due_on: draft.dueOn || null,
    reference_no: draft.referenceNo?.trim() || null,
    notes: draft.notes.trim() || null,
    ...(options.removeFile ? { remove_file: true } : {}),
  };
}

/** Multipart payload for creating or updating a server draft with a file upload. */
export function draftToMultipartInput(
  draft: TransactionWizardDraft,
  file: File,
): TransactionDraftMultipartInput {
  const { amountNum, paidNum } = normalizedAmounts(draft);
  return {
    file,
    step: draft.step === 0 ? 0 : 1,
    title: draft.title.trim(),
    ...(draft.categoryId ? { category_id: draft.categoryId } : {}),
    amount: amountNum > 0 ? String(amountNum) : "",
    purchase_at: normalizePurchaseInstant(draft.purchaseAt),
    account_id: draft.accountId,
    provider_id: draft.providerId,
    site_id: draft.siteId,
    paid_amount: paidNum > 0 ? String(paidNum) : "",
    ...(paidNum > 0
      ? {
          payment_method: toLegacyDraftMethod(draft.paymentMethod ?? "cash"),
          paid_at: normalizePurchaseInstant(draft.paidAt || draft.purchaseAt),
        }
      : {}),
    paid_all: draft.paidAll,
    due_on: draft.dueOn,
    ...(draft.referenceNo?.trim()
      ? { reference_no: draft.referenceNo.trim() }
      : {}),
    notes: draft.notes.trim(),
  };
}

/** Full posting payload sent to `POST /expenses/drafts/:id/post`. */
export function draftToPostInput(
  draft: TransactionWizardDraft,
): TransactionDraftPostInput {
  const { amountNum, paidNum } = normalizedAmounts(draft);
  const showDueDate = amountNum > 0 && paidNum < amountNum;
  return {
    title: draft.title.trim() || null,
    category_id: draft.categoryId || null,
    amount: amountNum > 0 ? String(amountNum) : null,
    purchase_at: normalizePurchaseInstant(draft.purchaseAt) || null,
    account_id: draft.accountId || null,
    provider_id: draft.providerId || null,
    site_id: draft.siteId || null,
    paid_amount: paidNum > 0 ? String(paidNum) : null,
    payment_method:
      paidNum > 0 ? toLegacyDraftMethod(draft.paymentMethod ?? "cash") : null,
    paid_at:
      paidNum > 0
        ? normalizePurchaseInstant(draft.paidAt || draft.purchaseAt) || null
        : null,
    due_on: showDueDate && draft.dueOn ? draft.dueOn : null,
    reference_no: draft.referenceNo?.trim() || null,
    notes: draft.notes.trim() || null,
  };
}
