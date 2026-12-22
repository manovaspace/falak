import type {
  TransactionRevisionChange,
  TransactionRevisionSummary,
} from "../../../lib/api-types";
import type { Locale, MessageKey } from "../../../lib/i18n";
import {
  formatTransactionDate,
  formatTransactionDueDate,
  paymentMethodLabelKeys,
} from "../../../lib/transaction-payments";
import { formatDateTime } from "../../../shared/format-date";

/** Translator for the message catalog; tests pass an identity function. */
export type Translate = (key: MessageKey) => string;

/** Name lookups for the ids a change or snapshot carries. Unknown ids return undefined. */
export type TransactionNameLookup = {
  categoryName: (id: string) => string | undefined;
  accountName: (id: string) => string | undefined;
  providerName: (id: string) => string | undefined;
  siteName?: (id: string) => string | undefined;
};

export type HistoryCopyContext = {
  locale: Locale;
  t: Translate;
  localizeDigits: (value: string) => string;
  names: TransactionNameLookup;
};

/** One side of a field change, ready for the view to render. */
export type ChangeValue =
  | { kind: "empty" }
  | { kind: "toman"; amount: number }
  | { kind: "text"; text: string };

/**
 * One changed field. Value fields read `before → after`. Fields that hold
 * structure (quantity, extras, lines) only say that they changed.
 */
export type ChangeLine =
  | { kind: "value"; label: string; before: ChangeValue; after: ChangeValue }
  | { kind: "changed"; label: string };

export const REVISION_ACTION_LABEL_KEYS: Record<
  TransactionRevisionSummary["action"],
  MessageKey
> = {
  created: "transactionHistoryActionCreated",
  updated: "transactionHistoryActionUpdated",
  restored: "transactionHistoryActionRestored",
  payment_recorded: "transactionHistoryActionPaymentRecorded",
  payment_voided: "transactionHistoryActionPaymentVoided",
  voided: "transactionHistoryActionVoided",
};

/** Label for a field of the snapshot or a change; unknown fields use the generic label. */
const FIELD_LABEL_KEYS: Record<string, MessageKey> = {
  title: "transactionTitle",
  category_id: "transactionCategory",
  amount: "amount",
  purchase_at: "transactionDate",
  due_on: "transactionDueDate",
  account_id: "transactionAccount",
  provider_id: "provider",
  site_id: "transactionSite",
  notes: "transactionNotes",
  quantity: "quantity",
  quantity_unit: "quantity",
  extras: "transactionFieldExtras",
  lines: "transactionFieldLines",
};

/** Fields whose change is reported without a before and after value. */
const STRUCTURAL_FIELDS = new Set([
  "quantity",
  "quantity_unit",
  "extras",
  "lines",
]);

/** Dash shown for an empty value. */
export const EMPTY_MARK = "—";

const EMPTY_VALUE: ChangeValue = { kind: "empty" };

function replaceN(template: string, n: string): string {
  return template.replace("{n}", n);
}

/** Version label (translated template with {n}), with the number in the locale's digits. */
export function revisionVersionText(
  revision: number,
  ctx: Pick<HistoryCopyContext, "t" | "localizeDigits">,
): string {
  return replaceN(
    ctx.t("transactionHistoryVersion"),
    ctx.localizeDigits(String(revision)),
  );
}

/** Action label. A restore names the revision it copied. */
export function revisionActionText(
  entry: Pick<TransactionRevisionSummary, "action" | "restored_from">,
  ctx: Pick<HistoryCopyContext, "t" | "localizeDigits">,
): string {
  const label = ctx.t(REVISION_ACTION_LABEL_KEYS[entry.action]);
  if (entry.action !== "restored") return label;
  const source =
    entry.restored_from === null
      ? EMPTY_MARK
      : ctx.localizeDigits(String(entry.restored_from));
  return replaceN(label, source);
}

/** Name shown for the actor of a revision. */
export function revisionActorText(
  actor: { name: string },
  t: Translate,
): string {
  const name = actor.name.trim();
  return name || t("transactionHistoryUnknownActor");
}

/** Jalali date and time of a revision, in the business time zone. */
export function revisionDateText(createdAt: string, locale: Locale): string {
  return formatDateTime(createdAt, locale);
}

/** Text of a value that is a plain string, or empty for null and blank values. */
function textValue(raw: unknown): ChangeValue {
  if (typeof raw !== "string" || raw.trim() === "") return EMPTY_VALUE;
  return { kind: "text", text: raw };
}

/** Toman readout of an amount string (the snapshot and changes carry Toman decimals). */
function tomanValue(raw: unknown): ChangeValue {
  if (raw === null || raw === undefined || raw === "") return EMPTY_VALUE;
  const amount = Number(raw);
  if (!Number.isFinite(amount)) return EMPTY_VALUE;
  return { kind: "toman", amount };
}

/** Value of one field, formatted for its kind. */
export function fieldValue(
  field: string,
  raw: unknown,
  ctx: HistoryCopyContext,
): ChangeValue {
  if (raw === null || raw === undefined) return EMPTY_VALUE;
  switch (field) {
    case "amount":
      return tomanValue(raw);
    case "purchase_at":
      return typeof raw === "string" && raw
        ? textValue(formatTransactionDate(raw, ctx.locale))
        : EMPTY_VALUE;
    case "due_on":
      return typeof raw === "string" && raw
        ? textValue(formatTransactionDueDate(raw, ctx.locale))
        : EMPTY_VALUE;
    case "category_id":
      return idValue(raw, ctx.names.categoryName);
    case "account_id":
      return idValue(raw, ctx.names.accountName);
    case "provider_id":
      return idValue(raw, ctx.names.providerName);
    case "site_id":
      return idValue(raw, (id) => ctx.names.siteName?.(id));
    default:
      return textValue(raw);
  }
}

function idValue(
  raw: unknown,
  lookup: (id: string) => string | undefined,
): ChangeValue {
  if (typeof raw !== "string" || !raw) return EMPTY_VALUE;
  const name = lookup(raw);
  return name ? { kind: "text", text: name } : EMPTY_VALUE;
}

/** One changed field of a revision: a before and after pair, or a bare "changed" line. */
export function changeLine(
  change: TransactionRevisionChange,
  ctx: HistoryCopyContext,
): ChangeLine {
  const label = ctx.t(
    FIELD_LABEL_KEYS[change.field] ?? "transactionHistoryOtherField",
  );
  if (
    !(change.field in FIELD_LABEL_KEYS) ||
    STRUCTURAL_FIELDS.has(change.field)
  ) {
    return { kind: "changed", label };
  }
  return {
    kind: "value",
    label,
    before: fieldValue(change.field, change.before, ctx),
    after: fieldValue(change.field, change.after, ctx),
  };
}

/** Amount of a payment action in Toman: amount_minor_units is Rial, so ten Rial make one Toman. */
export function paymentAmountToman(
  details: Record<string, unknown> | undefined,
): number | null {
  if (!details) return null;
  const minor = details.amount_minor_units;
  if (typeof minor === "string" && minor !== "") {
    const rial = Number(minor);
    if (Number.isFinite(rial)) return rial / 10;
  }
  const entered = details.entered_amount;
  if (typeof entered === "string" && entered !== "") {
    const toman = Number(entered);
    if (Number.isFinite(toman)) return toman;
  }
  return null;
}

/** Method label of a recorded payment, or null when the details name none. */
export function paymentMethodText(
  details: Record<string, unknown> | undefined,
  t: Translate,
): string | null {
  const method = details?.method;
  if (typeof method !== "string") return null;
  const key =
    paymentMethodLabelKeys[method as keyof typeof paymentMethodLabelKeys];
  return key ? t(key) : null;
}

/** Void reason of a voided payment, or null when none was given. */
export function voidReasonText(
  details: Record<string, unknown> | undefined,
): string | null {
  const reason = details?.reason;
  return typeof reason === "string" && reason.trim() ? reason : null;
}

/** Summary line under the revision title: the state at that version and when it was written. */
export function revisionStateLine(
  revision: number,
  createdAt: string,
  ctx: HistoryCopyContext,
): string {
  return ctx
    .t("transactionRevisionStateLine")
    .replace("{n}", ctx.localizeDigits(String(revision)))
    .replace("{date}", revisionDateText(createdAt, ctx.locale));
}

/** Id-to-name lists the views have loaded. Labels are already in the active locale. */
export type TransactionNameLists = {
  categories: ReadonlyArray<{ id: string; label: string }>;
  accounts: ReadonlyArray<{ id: string; label: string }>;
  providers: ReadonlyArray<{ id: string; label: string }>;
  sites?: ReadonlyArray<{ id: string; label: string }>;
};

/**
 * Name lookups over the loaded lists. An id missing from them reads as unknown,
 * so the view shows the dash instead of a raw id.
 */
export function transactionNameLookup(
  lists: TransactionNameLists,
): TransactionNameLookup {
  const find =
    (rows: ReadonlyArray<{ id: string; label: string }>) => (id: string) =>
      rows.find((row) => row.id === id)?.label;
  return {
    categoryName: find(lists.categories),
    accountName: find(lists.accounts),
    providerName: find(lists.providers),
    siteName: find(lists.sites ?? []),
  };
}

/** Snapshot keys the revision view shows, in display order. */
export type SnapshotRow = {
  field:
    | "title"
    | "amount"
    | "category_id"
    | "purchase_at"
    | "due_on"
    | "account_id"
    | "provider_id"
    | "notes";
  label: string;
  value: ChangeValue;
};

const SNAPSHOT_ROWS: SnapshotRow["field"][] = [
  "title",
  "amount",
  "category_id",
  "purchase_at",
  "due_on",
  "account_id",
  "provider_id",
  "notes",
];

/** Display rows for one snapshot. Missing snapshot keys read as empty. */
export function snapshotRows(
  snapshot: Record<string, unknown> | undefined,
  ctx: HistoryCopyContext,
): SnapshotRow[] {
  return SNAPSHOT_ROWS.map((field) => ({
    field,
    label: ctx.t(FIELD_LABEL_KEYS[field] as MessageKey),
    value: fieldValue(field, snapshot?.[field], ctx),
  }));
}
