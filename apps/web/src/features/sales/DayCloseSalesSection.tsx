"use client";

import type {
  PaymentMethodAccount,
  SalesChannel,
  SalesPaymentMethod,
} from "@falak/core/api/generated";
import {
  AmountInput,
  Button,
  Field,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { PriceValue } from "../../components/PriceValue";
import { IconButton } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import type { DayCloseDraft, LineDraft } from "./model/day-close-draft";
import { draftLineAmounts, subtotalsBy } from "./model/day-close-live";
import {
  type MappingCandidate,
  resolveLineMapping,
} from "./model/day-close-math";
import { minorToToman } from "./model/money";

export const NO_CHANNEL = "none";

export type DayCloseSalesSectionProps = {
  draft: DayCloseDraft;
  onChange: (next: DayCloseDraft) => void;
  editable: boolean;
  channels: SalesChannel[];
  paymentMethods: SalesPaymentMethod[];
  mappings: PaymentMethodAccount[];
  siteId?: string;
  canFixMapping?: boolean;
};

export function toMappingCandidates(
  mappings: readonly PaymentMethodAccount[],
): MappingCandidate[] {
  return mappings.map((m) => ({
    channelId: m.channel_id ?? null,
    paymentMethod: m.payment_method,
    moneyAccountId: m.money_account_id,
    moneyAccountName: m.money_account_name ?? null,
  }));
}

let nextKey = 0;
export function newLineKey(): string {
  nextKey += 1;
  return `new-${nextKey}`;
}

/** Sales lines: channel, payment method, amount and order count on every row, with the mapped account or "not mapped". */
export default function DayCloseSalesSection({
  draft,
  onChange,
  editable,
  channels,
  paymentMethods,
  mappings,
  siteId = "",
  canFixMapping = false,
}: DayCloseSalesSectionProps) {
  const settingsHref = siteId
    ? `/sales/settings?site=${encodeURIComponent(siteId)}`
    : "/sales/settings";
  const { t, locale } = useI18n();
  const candidates = toMappingCandidates(mappings);
  const channelName = (id: string | null) =>
    id === null
      ? t("dayCloseNoChannel")
      : (channels.find((c) => c.id === id)?.name ?? id);
  const methodName = (key: string) => {
    const found = paymentMethods.find((m) => m.key === key);
    if (!found) return key;
    return locale === "fa" ? found.name_fa : found.name_en;
  };

  const updateLine = (key: string, patch: Partial<LineDraft>) =>
    onChange({
      ...draft,
      lines: draft.lines.map((line) =>
        line.key === key ? { ...line, ...patch } : line,
      ),
    });

  const addLine = () =>
    onChange({
      ...draft,
      lines: [
        ...draft.lines,
        {
          key: newLineKey(),
          channelId: null,
          paymentMethod: paymentMethods[0]?.key ?? "cash",
          amount: "",
          orderCount: "",
        },
      ],
    });

  const removeLine = (key: string) =>
    onChange({ ...draft, lines: draft.lines.filter((l) => l.key !== key) });

  const amounts = draftLineAmounts(draft);
  const byChannel = subtotalsBy(
    draft.lines.map((line, index) => ({
      key: line.channelId ?? NO_CHANNEL,
      amountMinor: amounts[index]?.amountMinor ?? 0,
    })),
  );
  const byMethod = subtotalsBy(
    draft.lines.map((line, index) => ({
      key: line.paymentMethod,
      amountMinor: amounts[index]?.amountMinor ?? 0,
    })),
  );
  const total = amounts.reduce((sum, row) => sum + row.amountMinor, 0);

  return (
    <section className="flex flex-col gap-3" aria-labelledby="day-close-sales">
      <h3 id="day-close-sales" className="text-sm font-bold text-foreground">
        {t("dayCloseSalesSection")}
      </h3>
      {draft.lines.map((line, index) => {
        const mapping = resolveLineMapping(
          { channelId: line.channelId, paymentMethod: line.paymentMethod },
          candidates,
        );
        return (
          <div
            key={line.key}
            className="grid gap-2 rounded-xl border border-border bg-card p-3 md:grid-cols-4 md:items-end"
            data-line-index={index}
          >
            <Field
              label={t("dayCloseChannel")}
              htmlFor={`line-channel-${line.key}`}
            >
              <Select
                value={line.channelId ?? NO_CHANNEL}
                disabled={!editable}
                onValueChange={(value) =>
                  updateLine(line.key, {
                    channelId: value === NO_CHANNEL ? null : value,
                  })
                }
              >
                <SelectTrigger
                  id={`line-channel-${line.key}`}
                  size="touch"
                  className="w-full"
                >
                  <SelectValue>{channelName(line.channelId)}</SelectValue>
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value={NO_CHANNEL}>
                    {t("dayCloseNoChannel")}
                  </SelectItem>
                  {channels
                    .filter((c) => c.is_active || c.id === line.channelId)
                    .map((c) => (
                      <SelectItem key={c.id} value={c.id}>
                        {c.name}
                      </SelectItem>
                    ))}
                </SelectContent>
              </Select>
            </Field>
            <Field
              label={t("dayClosePaymentMethod")}
              htmlFor={`line-method-${line.key}`}
            >
              <Select
                value={line.paymentMethod}
                disabled={!editable}
                onValueChange={(value) =>
                  updateLine(line.key, { paymentMethod: value })
                }
              >
                <SelectTrigger
                  id={`line-method-${line.key}`}
                  size="touch"
                  className="w-full"
                >
                  <SelectValue>{methodName(line.paymentMethod)}</SelectValue>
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
            <Field
              label={t("dayCloseLineAmount")}
              htmlFor={`line-amount-${line.key}`}
            >
              <AmountInput
                id={`line-amount-${line.key}`}
                mode="digits"
                value={line.amount}
                disabled={!editable}
                onValueChange={(digits) =>
                  updateLine(line.key, { amount: digits })
                }
                unit={t("toman")}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
                words={false}
                size="touch"
              />
            </Field>
            <Field
              label={t("dayCloseOrderCount")}
              htmlFor={`line-orders-${line.key}`}
            >
              <Input
                id={`line-orders-${line.key}`}
                inputMode="numeric"
                value={line.orderCount}
                disabled={!editable}
                onChange={(event) =>
                  updateLine(line.key, {
                    orderCount: event.target.value.replace(/\D/g, ""),
                  })
                }
                size="touch"
              />
            </Field>
            <p className="flex flex-wrap items-center gap-x-2 text-xs text-muted-foreground md:col-span-4">
              {mapping.mapped ? (
                t("dayCloseMappedAccount").replace(
                  "{name}",
                  mapping.moneyAccountName ?? "",
                )
              ) : (
                <>
                  <span>{t("dayCloseNotMapped")}</span>
                  {canFixMapping && (
                    <Link
                      href={settingsHref}
                      className="inline-flex min-h-11 items-center font-semibold text-primary underline"
                    >
                      {t("dayCloseFixMapping")}
                    </Link>
                  )}
                </>
              )}
            </p>
            {editable && (
              <IconButton
                type="button"
                icon="waste"
                label={t("dayCloseRemoveLine")}
                onClick={() => removeLine(line.key)}
                className="size-11 justify-self-end"
              />
            )}
          </div>
        );
      })}
      {editable && (
        <Button
          type="button"
          variant="secondary"
          size="touch"
          className="self-start"
          onClick={addLine}
        >
          <Icon name="plus" className="size-5 shrink-0" />
          {t("dayCloseAddLine")}
        </Button>
      )}
      <div className="grid gap-2 rounded-xl bg-muted/30 p-3 text-sm md:grid-cols-2">
        {[...byChannel.entries()].map(([key, amount]) => (
          <SubtotalRow
            key={`c-${key}`}
            label={
              key === NO_CHANNEL ? t("dayCloseNoChannel") : channelName(key)
            }
            amount={amount}
          />
        ))}
        {[...byMethod.entries()].map(([key, amount]) => (
          <SubtotalRow
            key={`m-${key}`}
            label={methodName(key)}
            amount={amount}
          />
        ))}
      </div>
      <div className="flex items-center justify-between gap-3 border-t border-border pt-3">
        <span className="font-semibold">{t("dayCloseTotalSales")}</span>
        <span className="font-bold tabular-nums">
          <PriceValue amount={minorToToman(total)} locale={locale} />{" "}
          <span className="text-xs font-normal text-muted-foreground">
            {t("toman")}
          </span>
        </span>
      </div>
    </section>
  );
}

function SubtotalRow({ label, amount }: { label: string; amount: number }) {
  const { locale } = useI18n();
  return (
    <div className="flex items-center justify-between gap-2">
      <span className="truncate text-muted-foreground">{label}</span>
      <PriceValue amount={minorToToman(amount)} locale={locale} />
    </div>
  );
}
