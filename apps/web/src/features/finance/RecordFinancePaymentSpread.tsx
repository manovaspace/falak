import { AmountInput, Badge, Button, Field } from "@manovaspace/ui";
import Icon from "../../components/Icon";
import { PriceValue } from "../../components/PriceValue";
import { formatTransactionDate } from "../../lib/transaction-payments";
import { spreadRowTitle } from "./model/spread-row-title";
import type { RecordFinancePaymentState } from "./use-record-finance-payment-sheet";

/** Bill spread for the counterparty: preview the bills and enter the amount for each one. */
export function RecordPaymentSpread({
  sheet,
}: {
  sheet: RecordFinancePaymentState;
}) {
  const {
    t,
    locale,
    localizeDigits,
    kitLocale,
    spreadRows,
    spreadLoaded,
    parsedAmount,
    spreadMutation,
    runSpreadPreview,
    allocatedSum,
    unallocatedSum,
    updateRowAllocation,
  } = sheet;
  return (
    <section className="space-y-3 rounded-xl border border-border bg-muted/30 p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3 className="m-0 text-xs font-semibold text-foreground">
          {t("spreadBillsTitle")}
        </h3>
        <Button
          type="button"
          variant="outline"
          size="touch"
          disabled={parsedAmount <= 0 || spreadMutation.isPending}
          onClick={() => void runSpreadPreview()}
        >
          <Icon name="sort" className="size-4" />
          <span>{t("spreadBillsAction")}</span>
        </Button>
      </div>

      {spreadLoaded && spreadRows.length === 0 && (
        <p className="m-0 text-xs text-muted-foreground">
          {t("spreadBillsEmpty")}
        </p>
      )}

      {spreadRows.length > 0 && (
        <div className="space-y-2.5">
          {spreadRows.map((row) => (
            <div
              key={row.entryId}
              className="rounded-lg border border-border bg-card p-3 space-y-2"
            >
              <div className="flex flex-wrap items-center justify-between gap-2">
                <div className="min-w-0">
                  <p className="m-0 text-xs font-semibold text-foreground truncate">
                    {spreadRowTitle(row, locale)}
                  </p>
                  <p className="m-0 text-xs text-muted-foreground tabular-nums">
                    {formatTransactionDate(row.occurredAt, locale)} ·{" "}
                    {t("billRemainingLabel")}:{" "}
                    <PriceValue amount={row.remainingToman} locale={locale} />{" "}
                    {t("toman")}
                  </p>
                </div>
                <Badge variant="outline">
                  <PriceValue amount={row.totalToman} locale={locale} />
                </Badge>
              </div>
              <Field label={t("paymentAmount")}>
                <AmountInput
                  mode="digits"
                  value={
                    row.allocatedToman > 0 ? String(row.allocatedToman) : ""
                  }
                  onValueChange={(v) => updateRowAllocation(row.entryId, v)}
                  unit={t("toman")}
                  locale={kitLocale}
                  words={false}
                  size="touch"
                  placeholder={localizeDigits("0")}
                />
              </Field>
            </div>
          ))}
        </div>
      )}

      {parsedAmount > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-2 border-t border-border pt-2 text-xs">
          <span className="text-muted-foreground tabular-nums">
            {t("spreadAllocatedSummary")}:{" "}
            <PriceValue amount={allocatedSum} locale={locale} /> {t("toman")}
          </span>
          <span className="font-semibold text-foreground tabular-nums">
            {t("unallocatedPrepaymentHint")}:{" "}
            <PriceValue amount={unallocatedSum} locale={locale} /> {t("toman")}
          </span>
        </div>
      )}
    </section>
  );
}
