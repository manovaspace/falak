"use client";

import type { DayClose, SalesPaymentMethod } from "@falak/core/api/generated";
import {
  AmountInput,
  Button,
  Field,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import Icon from "../../components/Icon";
import { PriceValue } from "../../components/PriceValue";
import { IconButton } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import type { PersonOption } from "./api/people";
import { DayCloseDifference } from "./DayCloseRow";
import { newLineKey } from "./DayCloseSalesSection";
import type { DayCloseDraft, TipDraft } from "./model/day-close-draft";
import {
  draftTipRows,
  liveExpectedTipBox,
  minorFromDraftField,
} from "./model/day-close-live";
import { type TipRow, tipsSplit } from "./model/day-close-math";
import { minorToToman } from "./model/money";

export type DayCloseTipsProps = {
  draft: DayCloseDraft;
  onChange: (next: DayCloseDraft) => void;
  editable: boolean;
  record: DayClose | null;
  paymentMethods: SalesPaymentMethod[];
  /** People the tips can be split to; empty when the caller may not read parties. */
  people: PersonOption[];
};

/** Tips per payment method with the shared or per-person split, and the tip box count. */
export default function DayCloseTips({
  draft,
  onChange,
  editable,
  record,
  paymentMethods,
  people,
}: DayCloseTipsProps) {
  const { t, locale } = useI18n();
  const personName = (id: string | null) =>
    people.find((p) => p.id === id)?.displayName ?? id ?? "";
  const rows: TipRow[] = draftTipRows(draft);
  const split = tipsSplit(rows);

  const update = (key: string, patch: Partial<TipDraft>) =>
    onChange({
      ...draft,
      tips: draft.tips.map((tip) =>
        tip.key === key ? { ...tip, ...patch } : tip,
      ),
    });
  const add = () =>
    onChange({
      ...draft,
      tips: [
        ...draft.tips,
        {
          key: newLineKey(),
          paymentMethod: paymentMethods[0]?.key ?? "cash",
          splitMode: "shared",
          personPartyId: null,
          amount: "",
        },
      ],
    });
  const remove = (key: string) =>
    onChange({ ...draft, tips: draft.tips.filter((tip) => tip.key !== key) });

  const expectedTip = liveExpectedTipBox(record, draft);
  const countedTip = minorFromDraftField(draft.tipBoxCounted);
  const tipDifference =
    countedTip === null || expectedTip === null
      ? null
      : countedTip - expectedTip;
  const intlLocale = locale === "fa" ? "fa-IR" : "en-US";

  return (
    <section
      className="flex flex-col gap-3 rounded-xl border border-border bg-card p-3"
      aria-labelledby="day-close-tips"
    >
      <h3 id="day-close-tips" className="text-sm font-bold text-foreground">
        {t("dayCloseTipsSection")}
      </h3>
      {draft.tips.map((tip) => (
        <div
          key={tip.key}
          className="grid gap-2 rounded-lg border border-border p-2 md:grid-cols-5 md:items-end"
        >
          <Field
            label={t("dayClosePaymentMethod")}
            htmlFor={`tip-method-${tip.key}`}
          >
            <Select
              value={tip.paymentMethod}
              disabled={!editable}
              onValueChange={(value) =>
                update(tip.key, { paymentMethod: value })
              }
            >
              <SelectTrigger
                id={`tip-method-${tip.key}`}
                size="touch"
                className="w-full"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {paymentMethods.map((m) => (
                  <SelectItem key={m.key} value={m.key}>
                    {locale === "fa" ? m.name_fa : m.name_en}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label={t("dayCloseTipSplit")} htmlFor={`tip-split-${tip.key}`}>
            <Select
              value={tip.splitMode}
              disabled={!editable}
              onValueChange={(value) =>
                update(tip.key, {
                  splitMode: value === "person" ? "person" : "shared",
                  personPartyId: value === "person" ? tip.personPartyId : null,
                })
              }
            >
              <SelectTrigger
                id={`tip-split-${tip.key}`}
                size="touch"
                className="w-full"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="shared">{t("dayCloseTipShared")}</SelectItem>
                <SelectItem value="person">{t("dayCloseTipPerson")}</SelectItem>
              </SelectContent>
            </Select>
          </Field>
          {tip.splitMode === "person" && (
            <Field
              label={t("dayCloseTipPerson")}
              htmlFor={`tip-person-${tip.key}`}
            >
              <Select
                value={tip.personPartyId ?? ""}
                disabled={!editable}
                onValueChange={(value) =>
                  update(tip.key, { personPartyId: value })
                }
              >
                <SelectTrigger
                  id={`tip-person-${tip.key}`}
                  size="touch"
                  className="w-full"
                >
                  <SelectValue>
                    {personName(tip.personPartyId) ||
                      t("dayCloseTipPersonPick")}
                  </SelectValue>
                </SelectTrigger>
                <SelectContent>
                  {people.map((p) => (
                    <SelectItem key={p.id} value={p.id}>
                      {p.displayName}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
          )}
          <Field
            label={t("dayCloseTipAmount")}
            htmlFor={`tip-amount-${tip.key}`}
          >
            <AmountInput
              id={`tip-amount-${tip.key}`}
              mode="digits"
              value={tip.amount}
              disabled={!editable}
              onValueChange={(digits) => update(tip.key, { amount: digits })}
              unit={t("toman")}
              locale={intlLocale}
              words={false}
              size="touch"
            />
          </Field>
          {editable && (
            <IconButton
              type="button"
              icon="waste"
              label={t("dayCloseRemoveTip")}
              className="size-11 justify-self-end"
              onClick={() => remove(tip.key)}
            />
          )}
        </div>
      ))}
      {editable && (
        <Button
          type="button"
          variant="secondary"
          size="touch"
          className="self-start"
          onClick={add}
        >
          <Icon name="plus" className="size-5 shrink-0" />
          {t("dayCloseAddTip")}
        </Button>
      )}
      <div className="grid gap-1 text-sm">
        <SplitLine label={t("dayCloseTipShared")} amount={split.shared} />
        {[...split.persons.entries()].map(([id, amount]) => (
          <SplitLine key={id} label={personName(id)} amount={amount} />
        ))}
      </div>
      <div className="flex flex-col gap-3 border-t border-border pt-3">
        <span className="text-sm font-semibold">
          {t("dayCloseTipBoxSection")}
        </span>
        <Field label={t("dayCloseTipBoxOpening")} htmlFor="tipbox-opening">
          <AmountInput
            id="tipbox-opening"
            mode="digits"
            value={draft.tipBoxOpening}
            disabled={!editable}
            onValueChange={(digits) =>
              onChange({ ...draft, tipBoxOpening: digits })
            }
            unit={t("toman")}
            locale={intlLocale}
            words={false}
            size="touch"
          />
        </Field>
        <Field label={t("dayCloseTipBoxCounted")} htmlFor="tipbox-counted">
          <AmountInput
            id="tipbox-counted"
            mode="digits"
            value={draft.tipBoxCounted}
            disabled={!editable}
            onValueChange={(digits) =>
              onChange({ ...draft, tipBoxCounted: digits })
            }
            unit={t("toman")}
            locale={intlLocale}
            words={false}
            size="touch"
          />
        </Field>
        <div className="flex items-center justify-between gap-3 text-sm">
          <span className="text-muted-foreground">
            {t("dayCloseTipBoxExpected")}
          </span>
          <span className="tabular-nums">
            {expectedTip === null ? (
              "—"
            ) : (
              <PriceValue amount={minorToToman(expectedTip)} locale={locale} />
            )}
          </span>
        </div>
        <div className="flex items-center justify-between gap-3 text-sm">
          <span className="font-semibold">{t("dayCloseTipBoxOverShort")}</span>
          <DayCloseDifference amount={tipDifference} />
        </div>
      </div>
    </section>
  );
}

function SplitLine({ label, amount }: { label: string; amount: number }) {
  const { locale } = useI18n();
  return (
    <div className="flex items-center justify-between gap-2">
      <span className="truncate text-muted-foreground">{label}</span>
      <PriceValue amount={minorToToman(amount)} locale={locale} />
    </div>
  );
}
