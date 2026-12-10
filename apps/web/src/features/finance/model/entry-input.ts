import type { EntryCreateLineInput, EntryCreateWithLines } from "@falak/core";
import type {
  ClosedPaymentMethod,
  EntryCreate,
  EntryCreateMultipartInput,
  EntryInstallmentInput,
} from "@falak/core/api/generated";
import type { PaymentMethod } from "../../../lib/store";

/** One ledger entry to record; the key makes retries idempotent server-side. */
export type PaymentInput = {
  /** Positive Toman amount. */
  amount: number;
  paidAt: string;
  method: PaymentMethod | ClosedPaymentMethod;
  moneyAccountId?: string;
  chequeId?: string;
  counterpartyPartyId?: string;
  direction?: "in" | "out";
  reference?: string;
  note?: string;
  idempotencyKey: string;
};

export function toLegacyMethod(
  method: PaymentMethod | ClosedPaymentMethod,
): PaymentMethod {
  if (method === "card_on_pos" || method === "card_to_card") return "card";
  if (
    method === "bank_transfer" ||
    method === "online_gateway" ||
    method === "marketplace"
  ) {
    return "transfer";
  }
  if (method === "wallet") return "other";
  return method;
}

export type EntryCreateAttachment = {
  file: File;
  kind: "receipt" | "other";
  caption?: string;
  sha256?: string;
};

export type EntryCreateFormInput = {
  type: "in" | "out";
  categoryId: string;
  amount: string;
  title?: string;
  occurredAt: string;
  periodFrom?: string;
  periodTo?: string;
  dueOn?: string;
  moneyAccountId?: string;
  chequeId?: string;
  counterpartyPartyId?: string;
  personPartyId?: string;
  siteId?: string;
  referenceNo?: string;
  notes?: string;
  lines?: EntryCreateLineInput[];
  installments?: EntryInstallmentInput[];
  payment?: {
    moneyAccountId: string;
    method: ClosedPaymentMethod;
    amount: string;
    paidAt: string;
  };
  attachment?: EntryCreateAttachment;
};

/**
 * Builds the entry create payload: multipart form input when a file is
 * attached, or the JSON `EntryCreate` body otherwise.
 */
export function buildCreateEntryBody(
  input: EntryCreateFormInput,
): EntryCreate | EntryCreateWithLines | EntryCreateMultipartInput {
  const trimmedTitle = input.title?.trim();
  const trimmedRef = input.referenceNo?.trim();
  const trimmedNotes = input.notes?.trim();
  const payment = input.payment
    ? {
        money_account_id: input.payment.moneyAccountId,
        method: input.payment.method,
        amount: input.payment.amount,
        paid_at: input.payment.paidAt,
      }
    : undefined;
  const base = {
    type: input.type,
    category_id: input.categoryId,
    amount: input.amount,
    ...(trimmedTitle ? { title: trimmedTitle } : {}),
    occurred_at: input.occurredAt,
    ...(input.periodFrom ? { period_from: input.periodFrom } : {}),
    ...(input.periodTo ? { period_to: input.periodTo } : {}),
    ...(input.dueOn ? { due_on: input.dueOn } : {}),
    ...(input.moneyAccountId ? { money_account_id: input.moneyAccountId } : {}),
    ...(input.counterpartyPartyId
      ? { counterparty_party_id: input.counterpartyPartyId }
      : {}),
    ...(input.personPartyId ? { person_party_id: input.personPartyId } : {}),
    ...(input.siteId ? { site_id: input.siteId } : {}),
    ...(trimmedRef ? { reference_no: trimmedRef } : {}),
    ...(trimmedNotes ? { notes: trimmedNotes } : {}),
  };
  const lines = input.lines && input.lines.length > 0 ? input.lines : undefined;
  const installments =
    input.installments && input.installments.length > 0
      ? input.installments
      : undefined;
  if (input.attachment?.file) {
    const caption = input.attachment.caption?.trim();
    return {
      ...base,
      ...(lines ? { lines: JSON.stringify(lines) } : {}),
      ...(installments ? { installments: JSON.stringify(installments) } : {}),
      ...(payment ? { payment: JSON.stringify(payment) } : {}),
      file: input.attachment.file,
      kind: input.attachment.kind,
      ...(caption ? { caption } : {}),
      ...(input.attachment.sha256 ? { sha256: input.attachment.sha256 } : {}),
    };
  }
  return {
    ...base,
    ...(lines ? { lines } : {}),
    ...(installments ? { installments } : {}),
    ...(payment ? { payment } : {}),
  };
}
