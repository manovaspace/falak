import type {
  ClosedPaymentMethod,
  SpreadPaymentResult,
} from "@falak/core/api/generated";
import type { Can } from "./capabilities";
import type { MessageKey } from "./i18n";
import type { PaymentMethod } from "./store";

export const CLOSED_PAYMENT_METHODS = [
  "cash",
  "card_on_pos",
  "card_to_card",
  "bank_transfer",
  "cheque",
  "online_gateway",
  "marketplace",
  "wallet",
  "other",
] as const satisfies readonly ClosedPaymentMethod[];

/** Scoped 5-method list for general expense/payment forms that support cheque linking (#1448). */
export const GENERAL_PAYMENT_METHODS = [
  "cash",
  "card_to_card",
  "bank_transfer",
  "cheque",
  "other",
] as const satisfies readonly ClosedPaymentMethod[];

/** Scoped 4-method list for flows without a cheque picker (wizard, payroll, advances, standalone without picker) (#1448). */
export const NON_CHEQUE_PAYMENT_METHODS = [
  "cash",
  "card_to_card",
  "bank_transfer",
  "other",
] as const satisfies readonly ClosedPaymentMethod[];

export const closedPaymentMethodLabelKeys: Record<
  ClosedPaymentMethod,
  MessageKey
> = {
  cash: "paymentMethodCash",
  card_on_pos: "paymentMethodCardOnPos",
  card_to_card: "paymentMethodCardToCard",
  bank_transfer: "paymentMethodBankTransfer",
  cheque: "paymentMethodCheque",
  online_gateway: "paymentMethodOnlineGateway",
  marketplace: "paymentMethodMarketplace",
  wallet: "paymentMethodWallet",
  other: "paymentMethodOther",
};

export function toClosedPaymentMethod(
  method: PaymentMethod | ClosedPaymentMethod,
): ClosedPaymentMethod {
  if (method === "card") return "card_to_card";
  if (method === "transfer") return "bank_transfer";
  return method;
}

export function canReadPayments(can: Can): boolean {
  return can("finance.entries.read") || can("finance.entries.read.own");
}

export function canRecordPayments(can: Can): boolean {
  return can("finance.payments.record");
}

export function canVoidPayment(
  can: Can,
  payment:
    | { voided_at?: string | null; allowed_actions?: readonly string[] }
    | null
    | undefined,
): boolean {
  if (!payment || payment.voided_at) return false;
  if (payment.allowed_actions !== undefined) {
    return payment.allowed_actions.includes("void");
  }
  return can("finance.payments.void");
}

export function canAllocatePrepayment(
  can: Can,
  payment:
    | {
        voided_at?: string | null;
        counterparty_party_id?: string | null;
        unallocated_minor_units?: string;
        allowed_actions?: readonly string[];
      }
    | null
    | undefined,
): boolean {
  if (!payment || payment.voided_at || !payment.counterparty_party_id) {
    return false;
  }
  if (minorUnitsToToman(payment.unallocated_minor_units) <= 0) {
    return false;
  }
  if (payment.allowed_actions !== undefined) {
    return payment.allowed_actions.includes("allocate");
  }
  return can("finance.payments.record");
}

export function minorUnitsToToman(
  minor: string | number | null | undefined,
): number {
  const num = Number(minor ?? 0);
  if (!Number.isFinite(num)) return 0;
  return Math.round(num / 10);
}

export function sumAllocatedToman(
  allocations: readonly { amount: number }[],
): number {
  let sum = 0;
  for (const item of allocations) {
    if (Number.isFinite(item.amount) && item.amount > 0) {
      sum += item.amount;
    }
  }
  return sum;
}

export function unallocatedToman(
  paymentAmount: number,
  allocations: readonly { amount: number }[],
): number {
  if (!Number.isFinite(paymentAmount) || paymentAmount <= 0) return 0;
  return Math.max(0, paymentAmount - sumAllocatedToman(allocations));
}

export type FinancePaymentValidationAllocation = {
  entryId: string;
  amount: number;
  remainingToman?: number;
};

export type FinancePaymentFormErrors = Partial<
  Record<
    "moneyAccountId" | "amount" | "paidAt" | "method" | "allocations",
    MessageKey
  >
>;

export function validateFinancePaymentInput(input: {
  direction: "in" | "out";
  moneyAccountId: string;
  amount: number;
  paidAt: string;
  method: ClosedPaymentMethod;
  allocations: readonly FinancePaymentValidationAllocation[];
}): FinancePaymentFormErrors {
  const errors: FinancePaymentFormErrors = {};
  if (!input.moneyAccountId) {
    errors.moneyAccountId = "transactionAccountRequired";
  }
  if (!Number.isFinite(input.amount) || input.amount <= 0) {
    errors.amount = "paymentAmountRequired";
  }
  if (!input.paidAt.trim()) {
    errors.paidAt = "transactionEditDateRequired";
  }
  if (!CLOSED_PAYMENT_METHODS.includes(input.method)) {
    errors.method = "paymentInvalid";
  }
  for (const row of input.allocations) {
    if (row.amount < 0) {
      errors.allocations = "paymentInvalid";
      break;
    }
    if (row.remainingToman !== undefined && row.amount > row.remainingToman) {
      errors.allocations = "paymentAllocationExceedsRemaining";
      break;
    }
  }
  if (
    !errors.allocations &&
    input.amount > 0 &&
    sumAllocatedToman(input.allocations) > input.amount
  ) {
    errors.allocations = "paymentAllocationExceedsTotal";
  }
  return errors;
}

export function validateAllocatePrepaymentInput(input: {
  unallocatedToman: number;
  allocations: readonly FinancePaymentValidationAllocation[];
}): { allocations?: MessageKey } {
  const positive = input.allocations.filter((item) => item.amount > 0);
  if (positive.length === 0) {
    return { allocations: "paymentAllocationRequired" };
  }
  for (const item of positive) {
    if (
      item.remainingToman !== undefined &&
      item.amount > item.remainingToman
    ) {
      return { allocations: "paymentAllocationExceedsRemaining" };
    }
  }
  if (sumAllocatedToman(positive) > input.unallocatedToman) {
    return { allocations: "paymentAllocationExceedsUnallocated" };
  }
  return {};
}

export type SpreadDraftRow = {
  entryId: string;
  title?: string | null;
  categoryNameFa?: string | null;
  categoryNameEn?: string | null;
  dueOn?: string | null;
  occurredAt: string;
  totalToman: number;
  remainingToman: number;
  allocatedToman: number;
};

export function applySpreadProposal(
  proposal: SpreadPaymentResult,
): SpreadDraftRow[] {
  return (proposal.allocations ?? []).map((item) => ({
    entryId: item.entry_id,
    title: item.entry_title,
    categoryNameFa: item.category_name_fa,
    categoryNameEn: item.category_name_en,
    dueOn: item.due_on,
    occurredAt: item.occurred_at,
    totalToman: minorUnitsToToman(item.total_minor_units),
    remainingToman: minorUnitsToToman(item.remaining_minor_units),
    allocatedToman: minorUnitsToToman(item.amount_minor_units),
  }));
}
