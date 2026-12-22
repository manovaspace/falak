import type {
  Entry as ApiEntry,
  EntryPayment as ApiEntryPayment,
} from "@falak/core/api/generated";
import type {
  TransactionSummary as ApiPartySummary,
  Transaction as ApiTransaction,
  TransactionPayment as ApiTransactionPayment,
  CreateTransactionData,
} from "../../../lib/api-types";
import type {
  Transaction,
  TransactionDraft,
  TransactionPayment,
} from "../../../lib/store";
import { tehranCalendarDay } from "../../../lib/transaction-edit";

export function optionalNumber(
  value: string | null | undefined,
): number | undefined {
  if (value === null || value === undefined || value === "") return undefined;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : undefined;
}

/** Maps one ledger row; voided rows stay in the list for audit. */
export function paymentToUi(
  payment: ApiTransactionPayment,
): TransactionPayment {
  return {
    id: payment.id,
    amount: optionalNumber(payment.entered_amount) ?? 0,
    paidAt: payment.paid_at,
    recordedAt: payment.recorded_at,
    method: payment.method,
    reference: payment.reference ?? undefined,
    note: payment.note ?? undefined,
    recordedByName: payment.recorded_by_name,
    voidedAt: payment.voided_at ?? undefined,
    voidReason: payment.void_reason ?? undefined,
    allowedActions: payment.allowed_actions,
  };
}

function mapClosedPaymentMethod(method: string): TransactionPayment["method"] {
  switch (method) {
    case "cash":
    case "card":
    case "transfer":
    case "card_on_pos":
    case "card_to_card":
    case "bank_transfer":
    case "cheque":
    case "online_gateway":
    case "marketplace":
    case "wallet":
    case "other":
      return method;
    default:
      return "other";
  }
}

/** Maps an M1 EntryPayment row into the UI payment shape. */
export function entryPaymentToUi(payment: ApiEntryPayment): TransactionPayment {
  const allocatedMinor = optionalNumber(payment.allocated_minor_units);
  const amount =
    allocatedMinor !== undefined
      ? allocatedMinor / 10
      : (optionalNumber(payment.entered_amount) ?? 0);
  return {
    id: payment.id,
    amount,
    paidAt: payment.paid_at,
    recordedAt: payment.recorded_at,
    method: mapClosedPaymentMethod(payment.method),
    reference: payment.reference ?? undefined,
    note: payment.note ?? undefined,
    recordedByName: payment.recorded_by_name,
    voidedAt: payment.voided_at ?? undefined,
    voidReason: payment.void_reason ?? undefined,
    allowedActions: payment.allowed_actions,
    attachments: payment.attachments,
  };
}

/** Totals of the transactions that name one finance account or provider, in Toman. */
export type PartySummary = {
  transactionCount: number;
  total: number;
  paid: number;
  remaining: number;
  unpaidCount: number;
};

/** Maps the API summary with the same Toman converter the transaction amounts use. */
export function partySummaryToUi(summary: ApiPartySummary): PartySummary {
  return {
    transactionCount: summary.expense_count,
    total: optionalNumber(summary.total_entered_amount) ?? 0,
    paid: optionalNumber(summary.paid_entered_amount) ?? 0,
    remaining: optionalNumber(summary.remaining_entered_amount) ?? 0,
    unpaidCount: summary.unpaid_count,
  };
}

export function transactionToUi(transaction: ApiTransaction): Transaction {
  return {
    id: transaction.id,
    version: transaction.version,
    recordStatus: transaction.record_status ?? undefined,
    title: transaction.title ?? undefined,
    categoryId: transaction.category_id,
    categoryNameFA: transaction.category_name_fa,
    categoryNameEN: transaction.category_name_en,
    amount: optionalNumber(transaction.entered_amount) ?? 0,
    dueOn: transaction.due_on ?? undefined,
    // Rows written before the payment ledger existed have no totals; default
    // rather than emit NaN.
    paid: optionalNumber(transaction.paid_entered_amount) ?? 0,
    remaining: optionalNumber(transaction.remaining_entered_amount) ?? 0,
    status: transaction.status ?? "unpaid",
    isOverdue: transaction.is_overdue ?? false,
    payments: (transaction.payments ?? []).map(paymentToUi),
    quantity: optionalNumber(transaction.quantity),
    quantityUnit: transaction.quantity_unit ?? undefined,
    notes: transaction.notes ?? undefined,
    purchaseAt: transaction.purchase_at,
    uploaderSubject: transaction.uploader_subject,
    uploaderName: transaction.uploader_name,
    accountId: transaction.account_id ?? undefined,
    accountName: transaction.account_name ?? undefined,
    providerId: transaction.provider_id ?? undefined,
    providerName: transaction.provider_name ?? undefined,
    siteId: transaction.site_id ?? undefined,
    originalFilename: transaction.original_filename ?? undefined,
    mediaType: transaction.media_type ?? undefined,
    fileSize: transaction.file_size ?? undefined,
    createdAt: transaction.created_at,
  };
}

function minorUnitsToToman(
  minor: string | null | undefined,
  fallback = 0,
): number {
  const parsed = optionalNumber(minor);
  return parsed !== undefined ? parsed / 10 : fallback;
}

/** Maps a unified M1 Entry (`in`, `out`, `transfer`, or system entry) to the UI shape. */
export function entryToUi(entry: ApiEntry): Transaction {
  const amount = optionalNumber(entry.entered_amount) ?? 0;
  const paid = minorUnitsToToman(entry.amount_paid_units, 0);
  const remaining = minorUnitsToToman(
    entry.amount_remaining_units,
    Math.max(0, amount - paid),
  );
  const adjustmentDirection = (
    entry as ApiEntry & { adjustment_direction?: string | null }
  ).adjustment_direction;
  const todayTehran = tehranCalendarDay();
  const isOverdue = Boolean(
    entry.type !== "transfer" &&
      entry.type !== "opening" &&
      entry.type !== "adjustment" &&
      entry.type !== "reversal" &&
      entry.record_status !== "void" &&
      entry.due_on &&
      remaining > 0 &&
      entry.due_on < todayTehran,
  );
  const firstAttachment = entry.attachments?.[0];
  return {
    id: entry.id,
    type: entry.type,
    adjustmentDirection:
      adjustmentDirection === "in" || adjustmentDirection === "out"
        ? adjustmentDirection
        : undefined,
    nature: entry.nature ?? undefined,
    version: entry.version,
    recordStatus: entry.record_status,
    title: entry.title ?? undefined,
    categoryId: entry.category_id ?? "",
    categoryNameFA: entry.category_name_fa ?? undefined,
    categoryNameEN: entry.category_name_en ?? undefined,
    amount,
    dueOn: entry.due_on ?? undefined,
    periodFrom: entry.period_from ?? undefined,
    periodTo: entry.period_to ?? undefined,
    paid,
    remaining,
    status: entry.payment_status ?? "unpaid",
    isOverdue,
    payments: (entry.payments ?? []).map(entryPaymentToUi),
    quantity: optionalNumber(entry.quantity),
    quantityUnit: entry.quantity_unit ?? undefined,
    referenceNo: entry.reference_no ?? undefined,
    notes: entry.notes ?? undefined,
    purchaseAt: entry.occurred_at || entry.purchase_at,
    uploaderSubject: entry.uploader_subject || entry.recorded_by_subject,
    uploaderName: entry.uploader_name || entry.recorded_by_name,
    accountId: entry.money_account_id ?? entry.account_id ?? undefined,
    accountName: entry.money_account_name ?? entry.account_name ?? undefined,
    moneyAccountId: entry.money_account_id ?? entry.account_id ?? undefined,
    moneyAccountName:
      entry.money_account_name ?? entry.account_name ?? undefined,
    toMoneyAccountId: entry.to_money_account_id ?? undefined,
    toMoneyAccountName: entry.to_money_account_name ?? undefined,
    providerId: entry.provider_id ?? entry.counterparty_party_id ?? undefined,
    providerName: entry.provider_name ?? entry.counterparty_name ?? undefined,
    counterpartyPartyId:
      entry.counterparty_party_id ?? entry.provider_id ?? undefined,
    counterpartyName:
      entry.counterparty_name ?? entry.provider_name ?? undefined,
    personPartyId: entry.person_party_id ?? undefined,
    personName: entry.person_name ?? undefined,
    siteId: entry.site_id ?? undefined,
    originalFilename:
      entry.original_filename ??
      firstAttachment?.original_filename ??
      undefined,
    mediaType: entry.media_type ?? firstAttachment?.media_type ?? undefined,
    fileSize: entry.file_size ?? firstAttachment?.size_bytes ?? undefined,
    attachments: entry.attachments ?? [],
    attachmentCount: entry.attachment_count ?? entry.attachments?.length ?? 0,
    hasReceipt: entry.has_receipt ?? false,
    ...(entry.lines ? { lines: entry.lines } : {}),
    valuations: entry.valuations ?? [],
    allowedActions: entry.allowed_actions,
    voidedAt: entry.voided_at ?? undefined,
    voidReason: entry.void_reason ?? undefined,
    createdAt: entry.created_at,
  };
}

/** Multipart body for the transaction upload; amounts travel as exact decimal strings. */
export function transactionDraftToBody(
  draft: TransactionDraft,
): CreateTransactionData["body"] {
  return {
    category_id: draft.categoryId,
    amount: String(draft.amount),
    purchase_at: draft.purchaseAt,
    ...(draft.file ? { file: draft.file } : {}),
    ...(draft.title ? { title: draft.title } : {}),
    ...(draft.notes ? { notes: draft.notes } : {}),
    ...(draft.dueOn ? { due_on: draft.dueOn } : {}),
    ...(draft.accountId ? { account_id: draft.accountId } : {}),
    ...(draft.providerId ? { provider_id: draft.providerId } : {}),
    ...(draft.siteId ? { site_id: draft.siteId } : {}),
    // A zero first payment means "unpaid", not a zero-amount ledger row.
    ...(draft.paidAmount !== undefined && draft.paidAmount > 0
      ? {
          paid_amount: String(draft.paidAmount),
          payment_method: draft.paymentMethod ?? "cash",
          ...(draft.paidAt ? { paid_at: draft.paidAt } : {}),
        }
      : {}),
    ...(draft.quantity !== undefined && draft.quantityUnit
      ? { quantity: String(draft.quantity), quantity_unit: draft.quantityUnit }
      : {}),
  };
}
