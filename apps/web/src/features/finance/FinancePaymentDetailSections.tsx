import type { FinancePayment } from "@falak/core/api/generated";
import {
  AmountInput,
  Button,
  Field,
  FieldMessage,
  Row,
  RowList,
  Stat,
} from "@manovaspace/ui";
import { PriceValue } from "../../components/PriceValue";
import { minorUnitsToToman, sumAllocatedToman } from "../../lib/payment-rules";
import { formatDateTime } from "../../shared/format-date";
import { spreadRowTitle } from "./model/spread-row-title";
import { PartyFact } from "./PartyFact";
import type { FinancePaymentDetailState } from "./use-finance-payment-detail-sheet";

/** Amount, allocated and unallocated stats with the party, account and date facts. */
export function PaymentSummary({
  sheet,
  payment,
}: {
  sheet: FinancePaymentDetailState;
  payment: FinancePayment;
}) {
  const {
    locale,
    t,
    localizeDigits,
    totalToman,
    allocatedToman,
    unallocatedToman,
  } = sheet;
  return (
    <>
      <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
        <Stat
          label={t("paymentAmount")}
          value={
            <span className="tabular-nums">
              <PriceValue amount={totalToman} locale={locale} /> {t("toman")}
            </span>
          }
        />
        <Stat
          label={t("spreadAllocatedSummary")}
          value={
            <span className="tabular-nums">
              <PriceValue amount={allocatedToman} locale={locale} />{" "}
              {t("toman")}
            </span>
          }
        />
        <Stat
          label={t("unallocatedPrepaymentHint")}
          value={
            <span className="tabular-nums">
              <PriceValue amount={unallocatedToman} locale={locale} />{" "}
              {t("toman")}
            </span>
          }
        />
      </div>

      <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
        <PartyFact label={t("transactionAccount")}>
          {payment.money_account_label || "—"}
        </PartyFact>
        <PartyFact label={t("paymentCounterparty")}>
          {payment.counterparty_name || t("paymentNoCounterparty")}
        </PartyFact>
        <PartyFact label={t("paymentDate")} ltr>
          {formatDateTime(payment.paid_at, locale)}
        </PartyFact>
        <PartyFact label={t("paymentRecordedBy")}>
          {payment.recorded_by_name}
        </PartyFact>
        {payment.reference && (
          <PartyFact label={t("paymentReference")} ltr>
            {localizeDigits(payment.reference)}
          </PartyFact>
        )}
        {payment.note && (
          <PartyFact label={t("paymentNote")} className="sm:col-span-2">
            {payment.note}
          </PartyFact>
        )}
      </div>
    </>
  );
}

/** The prepayment allocation planner: one amount input per bill the payment can cover. */
export function PaymentAllocationPlanner({
  sheet,
}: {
  sheet: FinancePaymentDetailState;
}) {
  const {
    locale,
    t,
    kitLocale,
    unallocatedToman,
    allocRows,
    setAllocRows,
    allocError,
    allocateMutation,
    savePrepaymentAllocation,
    setAllocating,
  } = sheet;
  return (
    <section className="space-y-3 rounded-xl border border-border bg-muted/30 p-3">
      <div className="flex items-center justify-between gap-2">
        <h3 className="m-0 text-xs font-semibold text-foreground">
          {t("allocatePrepaymentTitle")}
        </h3>
        <span className="text-xs text-muted-foreground tabular-nums">
          {t("spreadAllocatedSummary")}:{" "}
          <PriceValue
            amount={sumAllocatedToman(
              allocRows.map((r) => ({ amount: r.allocatedToman })),
            )}
            locale={locale}
          />{" "}
          / <PriceValue amount={unallocatedToman} locale={locale} />{" "}
          {t("toman")}
        </span>
      </div>

      {allocRows.length === 0 ? (
        <p className="m-0 text-xs text-muted-foreground">
          {t("spreadBillsEmpty")}
        </p>
      ) : (
        <div className="space-y-2">
          {allocRows.map((item) => (
            <div
              key={item.entryId}
              className="rounded-lg border border-border bg-card p-3 space-y-2"
            >
              <p className="m-0 text-xs font-semibold text-foreground">
                {spreadRowTitle(item, locale)}
              </p>
              <Field label={t("paymentAmount")}>
                <AmountInput
                  mode="digits"
                  value={
                    item.allocatedToman > 0 ? String(item.allocatedToman) : ""
                  }
                  onValueChange={(digits) => {
                    const next = Math.max(0, Number(digits || "0"));
                    setAllocRows((prev) =>
                      prev.map((r) =>
                        r.entryId === item.entryId
                          ? { ...r, allocatedToman: next }
                          : r,
                      ),
                    );
                  }}
                  unit={t("toman")}
                  locale={kitLocale}
                  words={false}
                  size="touch"
                />
              </Field>
            </div>
          ))}
        </div>
      )}

      {allocError && <FieldMessage variant="error">{allocError}</FieldMessage>}

      <div className="flex items-center justify-end gap-2">
        <Button
          type="button"
          variant="secondary"
          onClick={() => {
            setAllocating(false);
            setAllocRows([]);
          }}
        >
          {t("cancel")}
        </Button>
        <Button
          type="button"
          disabled={allocateMutation.isPending || allocRows.length === 0}
          onClick={() => void savePrepaymentAllocation()}
        >
          {t("save")}
        </Button>
      </div>
    </section>
  );
}

/** The bills a payment is allocated to. Each row links to its transaction. */
export function PaymentAllocationsList({
  sheet,
  payment,
}: {
  sheet: FinancePaymentDetailState;
  payment: FinancePayment;
}) {
  const { locale, t, router } = sheet;
  return (
    <section className="space-y-2">
      <h3 className="m-0 text-xs font-semibold text-muted-foreground">
        {t("paymentAllocationsTitle")}
      </h3>
      {(payment.allocations ?? []).length === 0 ? (
        <p className="m-0 rounded-xl border border-dashed border-border p-3 text-center text-xs text-muted-foreground">
          {t("paymentNoAllocations")}
        </p>
      ) : (
        <RowList variant="inset">
          {payment.allocations.map((alloc) => (
            <Row
              key={alloc.id}
              onPress={() =>
                router.push(
                  `/finance/transactions?transaction=${encodeURIComponent(alloc.entry_id)}`,
                )
              }
              trailing={
                <span className="shrink-0 text-sm font-bold tabular-nums">
                  <PriceValue
                    amount={minorUnitsToToman(alloc.amount_minor_units)}
                    locale={locale}
                  />{" "}
                  {t("toman")}
                </span>
              }
            >
              <div className="min-h-11 min-w-0 space-y-0.5 py-1.5">
                <p className="m-0 text-sm font-semibold text-foreground truncate">
                  {alloc.restricted
                    ? t("accountBindingUnavailable")
                    : alloc.entry_title ||
                      (locale === "fa"
                        ? alloc.category_name_fa
                        : alloc.category_name_en)}
                </p>
                {!alloc.restricted && (
                  <p className="m-0 text-xs text-muted-foreground">
                    {locale === "fa"
                      ? alloc.category_name_fa
                      : alloc.category_name_en}
                  </p>
                )}
              </div>
            </Row>
          ))}
        </RowList>
      )}
    </section>
  );
}
