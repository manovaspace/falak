import type { Transaction } from "../../../lib/store";

export type EntryRowStatus = "paid" | "partial" | "unpaid" | "overdue" | "void";

export type EntryAmountSign = "+" | "−" | "";

export type EntryRowSlot =
  | { kind: "text"; text: string }
  | { kind: "route"; from: string; to: string };

const NO_PAYMENT_STATUS_TYPES = new Set<NonNullable<Transaction["type"]>>([
  "transfer",
  "opening",
  "adjustment",
  "reversal",
]);

/** Derives the single status pill for a list row, or `null` when no pill applies. */
export function entryRowStatus(
  transaction: Pick<
    Transaction,
    "recordStatus" | "type" | "isOverdue" | "status"
  >,
): EntryRowStatus | null {
  if (transaction.recordStatus === "void") return "void";
  if (transaction.type && NO_PAYMENT_STATUS_TYPES.has(transaction.type))
    return null;
  if (transaction.isOverdue) return "overdue";
  if (transaction.status === "paid") return "paid";
  if (transaction.status === "partial") return "partial";
  return "unpaid";
}

/** Returns the display sign (`"+"`, U+2212 `"−"`, or `""`) for an entry amount. */
export function entryAmountSign(
  transaction: Pick<Transaction, "type" | "adjustmentDirection">,
): EntryAmountSign {
  switch (transaction.type ?? "out") {
    case "out":
      return "−";
    case "in":
      return "+";
    case "adjustment":
      return transaction.adjustmentDirection === "out" ? "−" : "+";
    case "transfer":
    case "opening":
    case "reversal":
      return "";
  }
}

export const ACCOUNT_LABEL_SEPARATORS = [
  " — ",
  " – ",
  " · ",
  " - ",
  " | ",
] as const;

/** Splits an account label on the earliest known separator into `{ head, tail }`. */
export function splitAccountLabel(label: string): {
  head: string;
  tail: string;
} {
  const value = label.trim();
  let best = -1;
  let sep = "";
  for (const s of ACCOUNT_LABEL_SEPARATORS) {
    const i = value.indexOf(s);
    if (i > 0 && (best === -1 || i < best)) {
      best = i;
      sep = s;
    }
  }
  return best === -1
    ? { head: value, tail: "" }
    : {
        head: value.slice(0, best).trim(),
        tail: value.slice(best + sep.length).trim(),
      };
}

const norm = (s: string) =>
  s
    .normalize("NFKC")
    .replace(/\u200c/g, " ")
    .replace(/\s+/g, " ")
    .trim()
    .toLowerCase();

/** Shortens a transfer route by dropping a shared prefix when both sides share one. */
export function shortenTransferRoute(
  from?: string,
  to?: string,
): { from: string; to: string } {
  const f = from?.trim() || "—";
  const t = to?.trim() || "—";
  if (f === "—" || t === "—") return { from: f, to: t };
  const a = splitAccountLabel(f);
  const b = splitAccountLabel(t);
  // Shared prefix (same holder / same head): drop it, keep the distinguishing part.
  if (a.tail && b.tail && norm(a.head) === norm(b.head)) {
    return { from: a.tail, to: b.tail };
  }
  // Different prefixes (or no separator): fall back to the full names.
  return { from: f, to: t };
}

/** Resolves the primary row title without falling back to a generic transaction label. */
export function entryRowTitle(params: {
  type?: Transaction["type"];
  title?: string;
  categoryLabel?: string;
  typeLabel: string;
}): string {
  const trimmedTitle = params.title?.trim();
  if (trimmedTitle) return trimmedTitle;
  const type = params.type ?? "out";
  if ((type === "out" || type === "in") && params.categoryLabel?.trim()) {
    return params.categoryLabel.trim();
  }
  return params.typeLabel;
}

/** Resolves the secondary slot after the title, never duplicating the title. */
export function entryRowSlot(params: {
  type?: Transaction["type"];
  title?: string;
  categoryLabel?: string;
  typeLabel: string;
  fromAccountName?: string;
  toAccountName?: string;
}): EntryRowSlot | null {
  const type = params.type ?? "out";
  const resolvedTitle = entryRowTitle(params);
  const category = params.categoryLabel?.trim();
  if (type === "out" || type === "in") {
    return category && category !== resolvedTitle
      ? { kind: "text", text: category }
      : null;
  }

  if (type === "transfer") {
    const label = params.typeLabel.trim();
    return label && label !== resolvedTitle
      ? { kind: "text", text: label }
      : null;
  }

  const candidate = category || params.typeLabel.trim();
  return candidate && candidate !== resolvedTitle
    ? { kind: "text", text: candidate }
    : null;
}

/** Builds the ordered, locale-joined accessible name for an entry row button. */
export function entryRowAriaLabel(params: {
  locale: "fa" | "en";
  typeLabel: string;
  title: string;
  categoryOrRoute?: string;
  directionLabel?: string;
  amountLabel: string;
  statusLabel?: string;
  remainingLabel?: string;
  dateLabel?: string;
  attachmentLabel?: string;
}): string {
  const amountPart = [params.directionLabel, params.amountLabel]
    .map((s) => s?.trim())
    .filter(Boolean)
    .join(" ");
  const parts = [
    params.typeLabel,
    params.title,
    params.categoryOrRoute,
    amountPart,
    params.statusLabel,
    params.remainingLabel,
    params.dateLabel,
    params.attachmentLabel,
  ]
    .map((s) => s?.trim())
    .filter((s): s is string => Boolean(s));
  return parts.join(params.locale === "fa" ? "\u060c " : ", ");
}
