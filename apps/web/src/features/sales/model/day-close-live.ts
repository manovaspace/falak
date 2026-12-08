import type { DayClose } from "@falak/core/api/generated";
import type { DayCloseDraft } from "./day-close-draft";
import {
  type CountedDifferences,
  cashSalesMinor,
  cashTipsMinor,
  type MethodAmount,
  overOrShort,
  type TipRow,
} from "./day-close-math";
import { parseTomanInput, tomanToMinor } from "./money";

/**
 * Live figures while the user types. The server computes expected cash on
 * every read; the screen does not repeat that formula from scratch. Expected
 * cash is linear, so the server's value moves by exactly the change in the
 * terms the user edits: opening and cash sales (cash box), or the tip-box
 * opening and cash tips (tip box). Cash in and cash out stay as the server
 * read them. The result equals ExpectedCash on the edited values.
 */

/** Draft lines and tips as minor-unit rows, the shape the sums take. */
export function draftLineAmounts(draft: DayCloseDraft): MethodAmount[] {
  return draft.lines.map((line) => ({
    paymentMethod: line.paymentMethod,
    amountMinor: tomanToMinor(parseTomanInput(line.amount) ?? 0),
  }));
}

export function draftTipAmounts(draft: DayCloseDraft): MethodAmount[] {
  return draft.tips.map((tip) => ({
    paymentMethod: tip.paymentMethod,
    amountMinor: tomanToMinor(parseTomanInput(tip.amount) ?? 0),
  }));
}

/** Draft tips as the split and validation rules read them. */
export function draftTipRows(draft: DayCloseDraft): TipRow[] {
  return draft.tips.map((tip) => ({
    paymentMethod: tip.paymentMethod,
    splitMode: tip.splitMode,
    personPartyId: tip.splitMode === "person" ? tip.personPartyId : null,
    amountMinor: tomanToMinor(parseTomanInput(tip.amount) ?? 0),
  }));
}

/** A typed toman amount in minor units, or null when the field is empty. */
export function minorFromDraftField(raw: string): number | null {
  const toman = parseTomanInput(raw);
  return toman === null ? null : tomanToMinor(toman);
}

/**
 * Expected cash box balance for the draft, or null when the day is not saved
 * yet (the system movements are unknown until the server has read them).
 */
export function liveExpectedCash(
  record: DayClose | null,
  draft: DayCloseDraft,
): number | null {
  if (!record || record.expected_cash_minor == null) return null;
  const opening = minorFromDraftField(draft.openingCash) ?? 0;
  const salesNow = cashSalesMinor(draftLineAmounts(draft));
  const openingWas = record.opening_cash_minor ?? 0;
  const salesWas = record.cash_sales_minor ?? 0;
  return (
    record.expected_cash_minor + (opening - openingWas) + (salesNow - salesWas)
  );
}

/** Expected tip box balance for the draft, or null when the day is not saved. */
export function liveExpectedTipBox(
  record: DayClose | null,
  draft: DayCloseDraft,
): number | null {
  if (!record || record.tip_box_expected_minor == null) return null;
  const opening = minorFromDraftField(draft.tipBoxOpening) ?? 0;
  const tipsNow = cashTipsMinor(draftTipAmounts(draft));
  const openingWas = record.tip_box_opening_minor ?? 0;
  const tipsWas = cashTipsMinor(
    record.tips.map((tip) => ({
      paymentMethod: tip.payment_method,
      amountMinor: tip.amount_minor,
    })),
  );
  return (
    record.tip_box_expected_minor + (opening - openingWas) + (tipsNow - tipsWas)
  );
}

/** Counted minus expected for the cash box and the tip box; null until each is counted and expected. */
export function liveDifferences(
  record: DayClose | null,
  draft: DayCloseDraft,
): CountedDifferences {
  const countedCash = minorFromDraftField(draft.countedCash);
  const expectedCash = liveExpectedCash(record, draft);
  const countedTip = minorFromDraftField(draft.tipBoxCounted);
  const expectedTip = liveExpectedTipBox(record, draft);
  return {
    cash:
      countedCash === null || expectedCash === null
        ? null
        : overOrShort(countedCash, expectedCash),
    tipBox:
      countedTip === null || expectedTip === null
        ? null
        : overOrShort(countedTip, expectedTip),
  };
}

/** Subtotal of the sales lines per key (channel or payment method), in minor units. */
export function subtotalsBy(
  lines: readonly { key: string; amountMinor: number }[],
): Map<string, number> {
  const totals = new Map<string, number>();
  for (const line of lines) {
    totals.set(line.key, (totals.get(line.key) ?? 0) + line.amountMinor);
  }
  return totals;
}
