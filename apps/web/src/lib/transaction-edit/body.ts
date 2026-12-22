import type { TransactionCategory } from "../api-types";
import { entryFieldVisibility } from "../entry-rules";
import type { Transaction } from "../store";
import {
  type EntryUpdateBody,
  type TransactionEditBody,
  type TransactionEditForm,
  transactionEditAmount,
} from "./form";
import { normalizePurchaseInstant } from "./time";

function sameMinute(a: string, b: string): boolean {
  return (
    Math.floor(Date.parse(a) / 60_000) === Math.floor(Date.parse(b) / 60_000)
  );
}

/**
 * The PUT body for an edit: only the fields that differ from the transaction, and
 * `expected_version` so a stale edit is refused. A cleared optional field is
 * sent as null. Title and notes compare trimmed, since the form trims them.
 */
export function transactionEditBody(
  original: Transaction,
  form: TransactionEditForm,
): TransactionEditBody {
  const body: TransactionEditBody = { expected_version: original.version };
  const title = form.title.trim();
  if (title !== (original.title ?? "").trim()) body.title = title || null;
  if (form.categoryId !== original.categoryId) {
    body.category_id = form.categoryId;
  }
  const amount = transactionEditAmount(form);
  if (amount !== Math.round(original.amount)) body.amount = String(amount);
  const nextPurchaseAt = normalizePurchaseInstant(form.purchaseAt);
  const origPurchaseAt = normalizePurchaseInstant(original.purchaseAt);
  if (
    nextPurchaseAt &&
    (!origPurchaseAt || !sameMinute(nextPurchaseAt, origPurchaseAt))
  ) {
    body.purchase_at = nextPurchaseAt;
  }
  if (form.dueOn !== (original.dueOn ?? "")) {
    body.due_on = form.dueOn || null;
  }
  if (form.accountId !== (original.accountId ?? "")) {
    body.account_id = form.accountId || null;
  }
  if (form.providerId !== (original.providerId ?? "")) {
    body.provider_id = form.providerId || null;
  }
  if (form.siteId !== (original.siteId ?? "")) {
    body.site_id = form.siteId || null;
  }
  const notes = form.notes.trim();
  if (notes !== (original.notes ?? "").trim()) body.notes = notes || null;
  return body;
}

/** True when the edit would change at least one field. */
export function transactionEditHasChanges(
  original: Transaction,
  form: TransactionEditForm,
): boolean {
  const { expected_version: _version, ...changes } = transactionEditBody(
    original,
    form,
  );
  return Object.keys(changes).length > 0;
}

/** Diff body for `PUT /api/v1/entries/:id` supporting out, in, and transfer entries. */
export function entryUpdateBody(
  original: Transaction,
  form: TransactionEditForm,
  category?: Pick<TransactionCategory, "field_toggles"> | null,
): EntryUpdateBody {
  const body: EntryUpdateBody = { expected_version: original.version };
  const entryType = original.type ?? "out";
  const amount = transactionEditAmount(form);
  if (amount !== Math.round(original.amount)) body.amount = String(amount);

  const title = form.title.trim();
  if (title !== (original.title ?? "").trim()) body.title = title || null;

  const nextOccurredAt = normalizePurchaseInstant(form.purchaseAt);
  const origOccurredAt = normalizePurchaseInstant(original.purchaseAt);
  if (
    nextOccurredAt &&
    (!origOccurredAt || !sameMinute(nextOccurredAt, origOccurredAt))
  ) {
    body.occurred_at = nextOccurredAt;
  }

  const notes = form.notes.trim();
  if (notes !== (original.notes ?? "").trim()) body.notes = notes || null;

  if (entryType !== "transfer") {
    const referenceNo = (form.referenceNo ?? "").trim();
    if (referenceNo !== (original.referenceNo ?? "").trim()) {
      body.reference_no = referenceNo || null;
    }
  }

  const origAccountId = original.moneyAccountId ?? original.accountId ?? "";
  if (form.accountId !== origAccountId) {
    body.money_account_id = form.accountId || null;
  }

  if (entryType === "transfer") {
    if ((form.toMoneyAccountId ?? "") !== (original.toMoneyAccountId ?? "")) {
      body.to_money_account_id = form.toMoneyAccountId || null;
    }
    return body;
  }

  const vis = entryFieldVisibility(category, entryType);
  if (form.categoryId !== original.categoryId) {
    body.category_id = form.categoryId;
  }
  if (form.dueOn !== (original.dueOn ?? "")) {
    body.due_on = form.dueOn || null;
  }
  if (vis.counterparty !== "hidden") {
    const origCounterparty =
      original.counterpartyPartyId ?? original.providerId ?? "";
    if (form.providerId !== origCounterparty) {
      body.counterparty_party_id = form.providerId || null;
    }
  }
  if (vis.person !== "hidden") {
    if ((form.personPartyId ?? "") !== (original.personPartyId ?? "")) {
      body.person_party_id = form.personPartyId || null;
    }
  }
  if (vis.site !== "hidden") {
    if (form.siteId !== (original.siteId ?? "")) {
      body.site_id = form.siteId || null;
    }
  }
  if (vis.period !== "hidden") {
    if ((form.periodFrom ?? "") !== (original.periodFrom ?? "")) {
      body.period_from = form.periodFrom || null;
    }
    if ((form.periodTo ?? "") !== (original.periodTo ?? "")) {
      body.period_to = form.periodTo || null;
    }
  }

  return body;
}

export function entryEditHasChanges(
  original: Transaction,
  form: TransactionEditForm,
  category?: Pick<TransactionCategory, "field_toggles"> | null,
): boolean {
  const { expected_version: _version, ...changes } = entryUpdateBody(
    original,
    form,
    category,
  );
  return Object.keys(changes).length > 0;
}
