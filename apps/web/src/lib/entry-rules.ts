import type {
  CoreFieldMode,
  EntryType,
  ExpenseCategory,
} from "@falak/core/api/generated";
import type { MessageKey } from "./i18n";

export const MAX_ENTRY_ATTACHMENTS = 20;
export const MAX_ATTACHMENT_CAPTION = 500;
export const VOID_REASON_MIN = 3;
export const VOID_REASON_MAX = 200;

export type CreateEntryKind = "out" | "in" | "transfer";

export type EntryPermissionSubject = {
  type?: EntryType;
  recordStatus?: "draft" | "posted" | "void";
  paid?: number;
  allowedActions?: readonly string[];
};

export function canReadEntries(permissions: ReadonlySet<string>): boolean {
  return (
    permissions.has("finance.entries.read") ||
    permissions.has("finance.entries.read.own")
  );
}

export function canReadAllEntries(permissions: ReadonlySet<string>): boolean {
  return permissions.has("finance.entries.read");
}

export function canWriteEntries(permissions: ReadonlySet<string>): boolean {
  return (
    permissions.has("finance.entries.write") ||
    permissions.has("finance.entries.write.own")
  );
}

export function canRecordTransfers(permissions: ReadonlySet<string>): boolean {
  return permissions.has("finance.transfers.record");
}

export function canOpenEntryCreate(permissions: ReadonlySet<string>): boolean {
  return canWriteEntries(permissions) || canRecordTransfers(permissions);
}

export function allowedCreateEntryTypes(
  permissions: ReadonlySet<string>,
): CreateEntryKind[] {
  const types: CreateEntryKind[] = [];
  if (canWriteEntries(permissions)) {
    types.push("out", "in");
  }
  if (canRecordTransfers(permissions)) {
    types.push("transfer");
  }
  return types;
}

export function canEditEntry(
  permissions: ReadonlySet<string>,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry) return canWriteEntries(permissions);
  if (entry.recordStatus === "void") return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("edit");
  }
  if (entry.type === "transfer") {
    return canWriteEntries(permissions) && canRecordTransfers(permissions);
  }
  return canWriteEntries(permissions);
}

export function canVoidEntry(
  permissions: ReadonlySet<string>,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry || entry.recordStatus === "void") return false;
  if ((entry.paid ?? 0) > 0) return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("void");
  }
  if (!permissions.has("finance.entries.void")) return false;
  if (entry.type === "transfer") {
    return canRecordTransfers(permissions);
  }
  return true;
}

export function canAttachToEntry(
  permissions: ReadonlySet<string>,
  entry: EntryPermissionSubject | null | undefined,
  category?: Pick<ExpenseCategory, "field_toggles"> | null,
): boolean {
  if (!entry || entry.recordStatus === "void" || entry.type === "transfer") {
    return false;
  }
  if (category?.field_toggles?.attachment === "hidden") return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("attach");
  }
  return canWriteEntries(permissions);
}

export function canOverrideEntryRate(
  permissions: ReadonlySet<string>,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry || entry.recordStatus === "void") return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("override_rate");
  }
  return permissions.has("finance.rates.override");
}

export function canReadEntryHistory(
  permissions: ReadonlySet<string>,
  _entry?: EntryPermissionSubject | null | undefined,
): boolean {
  return permissions.has("finance.history.read");
}

export function canRestoreEntryHistory(
  permissions: ReadonlySet<string>,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!permissions.has("finance.history.restore")) return false;
  if (entry?.recordStatus === "void") return false;
  if (entry?.allowedActions !== undefined) {
    return entry.allowedActions.includes("restore");
  }
  return (
    !entry?.type ||
    entry.type === "out" ||
    entry.type === "in" ||
    entry.type === "transfer"
  );
}

export type EntryCoreFieldVisibility = {
  counterparty: CoreFieldMode;
  person: CoreFieldMode;
  site: CoreFieldMode;
  attachment: CoreFieldMode;
  period: CoreFieldMode;
};

export function entryFieldVisibility(
  category: Pick<ExpenseCategory, "field_toggles"> | null | undefined,
  entryType: EntryType,
): EntryCoreFieldVisibility {
  if (entryType === "transfer") {
    return {
      counterparty: "hidden",
      person: "hidden",
      site: "hidden",
      attachment: "hidden",
      period: "hidden",
    };
  }
  const toggles = category?.field_toggles;
  return {
    counterparty: toggles?.counterparty ?? "optional",
    person: toggles?.person ?? "optional",
    site: toggles?.site ?? "optional",
    attachment: toggles?.attachment ?? "optional",
    period: toggles?.period ?? "optional",
  };
}

export type EntryCoreFieldKey = keyof EntryCoreFieldVisibility;

export function entryCoreFieldErrors(
  category:
    | Pick<ExpenseCategory, "field_toggles" | "nature">
    | null
    | undefined,
  state: {
    hasCounterparty: boolean;
    hasPerson: boolean;
    hasSite: boolean;
    hasAttachment: boolean;
    periodFrom: string;
    periodTo: string;
    multiSite: boolean;
  },
): Partial<Record<EntryCoreFieldKey, MessageKey>> {
  const vis = entryFieldVisibility(category, "out");
  const errors: Partial<Record<EntryCoreFieldKey, MessageKey>> = {};
  if (vis.counterparty === "required" && !state.hasCounterparty) {
    errors.counterparty = "entryCoreFieldRequired";
  }
  if (vis.person === "required" && !state.hasPerson) {
    errors.person = "entryCoreFieldRequired";
  }
  if (vis.site === "required" && state.multiSite && !state.hasSite) {
    errors.site = "entryCoreFieldRequired";
  }
  if (vis.attachment === "required" && !state.hasAttachment) {
    errors.attachment = "entryCoreFieldRequired";
  }
  if (vis.period === "required" && !state.periodFrom && !state.periodTo) {
    errors.period = "entryCoreFieldRequired";
  } else if (
    state.periodFrom &&
    state.periodTo &&
    state.periodTo < state.periodFrom
  ) {
    errors.period = "entryPeriodInvalid";
  }
  return errors;
}

export type TransferErrors = Partial<
  Record<"fromAccountId" | "toAccountId" | "amount" | "occurredAt", MessageKey>
>;

export function validateTransferInput(input: {
  fromAccountId: string;
  toAccountId: string;
  amount: number;
  occurredAt: string;
}): TransferErrors {
  const errors: TransferErrors = {};
  if (!input.fromAccountId) {
    errors.fromAccountId = "expenseAccountRequired";
  }
  if (!input.toAccountId) {
    errors.toAccountId = "expenseAccountRequired";
  } else if (input.fromAccountId && input.fromAccountId === input.toAccountId) {
    errors.toAccountId = "transferAccountsMustDiffer";
  }
  if (!Number.isFinite(input.amount) || input.amount <= 0) {
    errors.amount = "expenseEditAmountInvalid";
  }
  if (!input.occurredAt.trim()) {
    errors.occurredAt = "expenseEditDateRequired";
  }
  return errors;
}

export function hasReceiptFromAttachments(
  attachments: readonly { kind: "receipt" | "other" }[],
): boolean {
  return attachments.some((att) => att.kind === "receipt");
}

export function remainingAttachmentSlots(currentCount: number): number {
  return Math.max(0, MAX_ENTRY_ATTACHMENTS - currentCount);
}

export function validateAttachmentCaption(
  caption: string,
): MessageKey | undefined {
  if (caption.trim().length > MAX_ATTACHMENT_CAPTION) {
    return "attachmentCaptionTooLong";
  }
  return undefined;
}

export function isValidVoidReason(reason: string): boolean {
  const len = reason.trim().length;
  return len >= VOID_REASON_MIN && len <= VOID_REASON_MAX;
}

export type RateOverrideErrors = Partial<
  Record<"rateInIrr" | "reason", MessageKey>
>;

export function validateRateOverrideInput(input: {
  rateInIrr: string;
  reason: string;
}): RateOverrideErrors {
  const errors: RateOverrideErrors = {};
  const trimmedRate = input.rateInIrr.trim();
  const parsed = Number(trimmedRate);
  if (!trimmedRate || !Number.isFinite(parsed) || parsed <= 0) {
    errors.rateInIrr = "valuationRateInvalid";
  }
  if (!isValidVoidReason(input.reason)) {
    errors.reason = "voidReasonTooShort";
  }
  return errors;
}
