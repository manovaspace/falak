import type { CoreFieldMode, EntryType } from "@falak/core/api/generated";
import type { TransactionCategory } from "./api-types";
import type { Can } from "./capabilities";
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

export function canReadEntries(can: Can): boolean {
  return can("finance.entries.read") || can("finance.entries.read.own");
}

export function canReadAllEntries(can: Can): boolean {
  return can("finance.entries.read");
}

export function canWriteEntries(can: Can): boolean {
  return can("finance.entries.write") || can("finance.entries.write.own");
}

export function canRecordTransfers(can: Can): boolean {
  return can("finance.transfers.record");
}

export function canOpenEntryCreate(can: Can): boolean {
  return canWriteEntries(can) || canRecordTransfers(can);
}

export function allowedCreateEntryTypes(can: Can): CreateEntryKind[] {
  const types: CreateEntryKind[] = [];
  if (canWriteEntries(can)) {
    types.push("out", "in");
  }
  if (canRecordTransfers(can)) {
    types.push("transfer");
  }
  return types;
}

export function canEditEntry(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry) return canWriteEntries(can);
  if (entry.recordStatus === "void") return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("edit");
  }
  if (entry.type === "transfer") {
    return canWriteEntries(can) && canRecordTransfers(can);
  }
  return canWriteEntries(can);
}

export function canVoidEntry(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry || entry.recordStatus === "void") return false;
  if ((entry.paid ?? 0) > 0) return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("void");
  }
  if (!can("finance.entries.void")) return false;
  if (entry.type === "transfer") {
    return canRecordTransfers(can);
  }
  return true;
}

export function canAttachToEntry(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
  category?: Pick<TransactionCategory, "field_toggles"> | null,
): boolean {
  if (!entry || entry.recordStatus === "void" || entry.type === "transfer") {
    return false;
  }
  if (category?.field_toggles?.attachment === "hidden") return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("attach");
  }
  return canWriteEntries(can);
}

export function canOverrideEntryRate(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!entry || entry.recordStatus === "void") return false;
  if (entry.allowedActions !== undefined) {
    return entry.allowedActions.includes("override_rate");
  }
  return can("finance.rates.override");
}

export function canReadEntryHistory(
  can: Can,
  _entry?: EntryPermissionSubject | null | undefined,
): boolean {
  return can("finance.history.read");
}

export function canRestoreEntryHistory(
  can: Can,
  entry: EntryPermissionSubject | null | undefined,
): boolean {
  if (!can("finance.history.restore")) return false;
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
  category: Pick<TransactionCategory, "field_toggles"> | null | undefined,
  entryType: EntryType,
): EntryCoreFieldVisibility {
  if (entryType === "transfer") {
    return {
      counterparty: "hidden",
      person: "hidden",
      site: "hidden",
      attachment: "optional",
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
    | Pick<TransactionCategory, "field_toggles" | "nature">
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
    errors.fromAccountId = "transactionAccountRequired";
  }
  if (!input.toAccountId) {
    errors.toAccountId = "transactionAccountRequired";
  } else if (input.fromAccountId && input.fromAccountId === input.toAccountId) {
    errors.toAccountId = "transferAccountsMustDiffer";
  }
  if (!Number.isFinite(input.amount) || input.amount <= 0) {
    errors.amount = "transactionEditAmountInvalid";
  }
  if (!input.occurredAt.trim()) {
    errors.occurredAt = "transactionEditDateRequired";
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
