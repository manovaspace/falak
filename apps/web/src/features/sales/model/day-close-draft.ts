import type {
  CloseDayCloseInput,
  CreateDayCloseInput,
  DayClose,
  DayCloseLineInput,
  DayCloseTipInput,
  UpdateDayCloseInput,
} from "@falak/core/api/generated";
import { minorToToman, parseTomanInput, tomanToMinor } from "./money";

/** One sales line as the form holds it; amounts stay as typed digits until sent. */
export type LineDraft = {
  key: string;
  channelId: string | null;
  paymentMethod: string;
  amount: string;
  orderCount: string;
};

export type TipDraft = {
  key: string;
  paymentMethod: string;
  splitMode: "shared" | "person";
  personPartyId: string | null;
  amount: string;
};

/** The whole day close as the sheet edits it. Empty strings mean "not entered". */
export type DayCloseDraft = {
  siteId: string;
  businessDate: string;
  lines: LineDraft[];
  openingCash: string;
  countedCash: string;
  tipBoxOpening: string;
  tipBoxCounted: string;
  tips: TipDraft[];
};

export function emptyDraft(
  siteId: string,
  businessDate: string,
): DayCloseDraft {
  return {
    siteId,
    businessDate,
    lines: [],
    openingCash: "",
    countedCash: "",
    tipBoxOpening: "",
    tipBoxCounted: "",
    tips: [],
  };
}

function minorOrNull(raw: string): number | undefined {
  const toman = parseTomanInput(raw);
  return toman === null ? undefined : tomanToMinor(toman);
}

function linesToInput(lines: readonly LineDraft[]): DayCloseLineInput[] {
  return lines.map((line) => {
    const orderDigits = line.orderCount.replace(/\D/g, "");
    return {
      channel_id: line.channelId,
      payment_method: line.paymentMethod,
      amount_minor: tomanToMinor(parseTomanInput(line.amount) ?? 0),
      order_count: orderDigits === "" ? null : Number(orderDigits),
    };
  });
}

function tipsToInput(tips: readonly TipDraft[]): DayCloseTipInput[] {
  return tips.map((tip) => ({
    payment_method: tip.paymentMethod,
    split_mode: tip.splitMode,
    person_party_id: tip.splitMode === "person" ? tip.personPartyId : null,
    amount_minor: tomanToMinor(parseTomanInput(tip.amount) ?? 0),
  }));
}

/** Body of the create call; the first save of a new day close. */
export function toCreateInput(draft: DayCloseDraft): CreateDayCloseInput {
  return {
    site_id: draft.siteId,
    business_date: draft.businessDate,
    lines: linesToInput(draft.lines),
    tips: tipsToInput(draft.tips),
    opening_cash_minor: minorOrNull(draft.openingCash) ?? null,
    counted_cash_minor: minorOrNull(draft.countedCash) ?? null,
    tip_box_opening_minor: minorOrNull(draft.tipBoxOpening) ?? null,
    tip_box_counted_minor: minorOrNull(draft.tipBoxCounted) ?? null,
  };
}

/** Body of a save to an open day close, guarded by the version the sheet holds. */
export function toUpdateInput(
  draft: DayCloseDraft,
  expectedVersion: number,
): UpdateDayCloseInput {
  return {
    expected_version: expectedVersion,
    lines: linesToInput(draft.lines),
    tips: tipsToInput(draft.tips),
    opening_cash_minor: minorOrNull(draft.openingCash) ?? null,
    counted_cash_minor: minorOrNull(draft.countedCash) ?? null,
    tip_box_opening_minor: minorOrNull(draft.tipBoxOpening) ?? null,
    tip_box_counted_minor: minorOrNull(draft.tipBoxCounted) ?? null,
  };
}

/**
 * Body of the close call. It carries no lines: the sheet saves the lines first,
 * then closes with the version that save returned.
 */
export function toCloseInput(
  draft: DayCloseDraft,
  expectedVersion: number,
  differenceNote: string,
): CloseDayCloseInput {
  const note = differenceNote.trim();
  return {
    expected_version: expectedVersion,
    difference_note: note === "" ? null : note,
    opening_cash_minor: minorOrNull(draft.openingCash) ?? null,
    counted_cash_minor: minorOrNull(draft.countedCash) ?? null,
    tip_box_opening_minor: minorOrNull(draft.tipBoxOpening) ?? null,
    tip_box_counted_minor: minorOrNull(draft.tipBoxCounted) ?? null,
    tips: tipsToInput(draft.tips),
  };
}

/** The form values of a saved day close, in whole toman. */
export function draftFromDayClose(dc: DayClose): DayCloseDraft {
  const toText = (minor: number | null | undefined) =>
    minor === null || minor === undefined ? "" : String(minorToToman(minor));
  return {
    siteId: dc.site_id,
    businessDate: dc.business_date,
    lines: dc.lines.map((line) => ({
      key: `line-${line.id}`,
      channelId: line.channel_id ?? null,
      paymentMethod: line.payment_method,
      amount: toText(line.amount_minor),
      orderCount:
        line.order_count === null || line.order_count === undefined
          ? ""
          : String(line.order_count),
    })),
    openingCash: toText(dc.opening_cash_minor),
    countedCash: toText(dc.counted_cash_minor),
    tipBoxOpening: toText(dc.tip_box_opening_minor),
    tipBoxCounted: toText(dc.tip_box_counted_minor),
    tips: dc.tips.map((tip) => ({
      key: `tip-${tip.id}`,
      paymentMethod: tip.payment_method,
      splitMode: tip.split_mode,
      personPartyId: tip.person_party_id ?? null,
      amount: toText(tip.amount_minor),
    })),
  };
}
