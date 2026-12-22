"use client";

import type { Entry, EntryInstallment } from "@falak/core/api/generated";
import {
  AmountInput,
  Badge,
  Button,
  DataValue,
  Field,
  FieldMessage,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import { useEffect, useMemo, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { PriceValue } from "../../components/PriceValue";
import ResponsiveSheet from "../../components/Sheet";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { minorUnitsToToman } from "../../lib/payment-rules";
import { formatPrice } from "../../lib/price-format";
import type { Transaction } from "../../lib/store";
import { formatTransactionDueDate } from "../../lib/transaction-payments";
import { apiErrorMessageKey } from "../../shared/errors";
import { formatDateTime } from "../../shared/format-date";
import {
  useCreateEntryCreditAllocation,
  useOpenCounterpartyBills,
} from "./api/credit-allocations";

export type CreditAllocationSheetProps = {
  open: boolean;
  onClose: () => void;
  creditEntry: Transaction;
};

function billTitle(entry: Entry, locale: "fa" | "en"): string {
  if (entry.title?.trim()) return entry.title.trim();
  const catName =
    locale === "fa"
      ? (entry.category_name_fa ?? entry.category_name_en)
      : (entry.category_name_en ?? entry.category_name_fa);
  return catName ?? entry.id.slice(0, 8);
}

/**
 * Bottom sheet for allocating an open `in` credit/refund entry
 * against an open `out` bill of the same counterparty.
 */
export function CreditAllocationSheet({
  open,
  onClose,
  creditEntry,
}: CreditAllocationSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const kitLocale = locale === "fa" ? "fa" : "en";
  const [selectedBillId, setSelectedBillId] = useState<string | null>(null);
  const [amountDigits, setAmountDigits] = useState("");
  const [submitError, setSubmitError] = useState<string | null>(null);

  const billsQuery = useOpenCounterpartyBills(
    creditEntry.counterpartyPartyId,
    open,
  );
  const createMutation = useCreateEntryCreditAllocation();

  const bills = useMemo(() => billsQuery.data ?? [], [billsQuery.data]);
  const selectedBill = useMemo(
    () => bills.find((b) => b.id === selectedBillId) ?? null,
    [bills, selectedBillId],
  );

  const selectedBillRemainingToman = selectedBill
    ? minorUnitsToToman(selectedBill.amount_remaining_units)
    : 0;
  const maxAllocToman = selectedBill
    ? Math.max(0, Math.min(creditEntry.remaining, selectedBillRemainingToman))
    : Math.max(0, creditEntry.remaining);

  useEffect(() => {
    if (!open) return;
    setSelectedBillId(null);
    setAmountDigits("");
    setSubmitError(null);
  }, [open]);

  function handleSelectBill(bill: Entry) {
    setSelectedBillId(bill.id);
    setSubmitError(null);
    const billRemaining = minorUnitsToToman(bill.amount_remaining_units);
    const cap = Math.floor(Math.min(creditEntry.remaining, billRemaining));
    setAmountDigits(cap > 0 ? String(cap) : "");
  }

  const parsedAmount = Number(amountDigits || "0");
  const amountValid =
    Number.isFinite(parsedAmount) &&
    parsedAmount > 0 &&
    parsedAmount <= maxAllocToman;

  async function handleSubmit() {
    if (!selectedBill) return;
    if (!Number.isFinite(parsedAmount) || parsedAmount <= 0) {
      setSubmitError(t("creditAllocationAmountRequired"));
      return;
    }
    if (parsedAmount > maxAllocToman) {
      setSubmitError(t("creditAllocationExceedsMax"));
      return;
    }
    setSubmitError(null);
    try {
      await createMutation.mutateAsync({
        creditEntryId: creditEntry.id,
        body: {
          target_entry_id: selectedBill.id,
          amount_minor_units: String(Math.round(parsedAmount * 10)),
        },
      });
      onClose();
    } catch (err) {
      setSubmitError(t(apiErrorMessageKey(err)));
    }
  }

  return (
    <ResponsiveSheet
      open={open}
      onClose={onClose}
      variant="bottom"
      pinned
      title={t("allocateCreditTitle")}
      subtitle={t("allocateCreditSubtitle")}
      footer={
        <>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={onClose}
            disabled={createMutation.isPending}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={createMutation.isPending || !selectedBill || !amountValid}
            onClick={() => void handleSubmit()}
          >
            {createMutation.isPending
              ? t("commonLoading")
              : t("creditAllocationSubmit")}
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <div className="flex items-center justify-between rounded-xl border border-border bg-muted/30 px-3 py-2.5 text-xs">
          <span className="text-muted-foreground">
            {t("creditAllocationAvailable")}
          </span>
          <span className="font-bold text-foreground tabular-nums">
            <PriceValue amount={creditEntry.remaining} locale={locale} />{" "}
            {t("toman")}
          </span>
        </div>

        <div className="space-y-2">
          <span className="block text-xs font-semibold text-muted-foreground">
            {t("creditAllocationSelectBill")}
          </span>

          {billsQuery.isLoading ? (
            <div className="space-y-2">
              <Skeleton className="w-full" />
              <Skeleton className="w-full" />
            </div>
          ) : billsQuery.isError ? (
            <InlineLoadError
              message={t(apiErrorMessageKey(billsQuery.error))}
              onRetry={() => void billsQuery.refetch()}
            />
          ) : bills.length === 0 ? (
            <p className="m-0 rounded-xl border border-dashed border-border p-4 text-center text-xs text-muted-foreground">
              {t("creditAllocationNoOpenBills")}
            </p>
          ) : (
            <RowList variant="inset">
              {bills.map((bill) => {
                const billRemaining = minorUnitsToToman(
                  bill.amount_remaining_units,
                );
                const isSelected = bill.id === selectedBillId;
                return (
                  <Row
                    key={bill.id}
                    onPress={() => handleSelectBill(bill)}
                    leading={
                      <span
                        aria-hidden="true"
                        className={
                          isSelected ? "text-primary" : "text-transparent"
                        }
                      >
                        <Icon name="check" className="size-4" />
                      </span>
                    }
                    trailing={
                      <span className="shrink-0 text-xs font-bold tabular-nums text-foreground">
                        <PriceValue amount={billRemaining} locale={locale} />{" "}
                        {t("toman")}
                      </span>
                    }
                  >
                    <div className="min-h-11 min-w-0 space-y-0.5 py-1.5">
                      <p className="m-0 truncate text-xs font-semibold text-foreground">
                        {billTitle(bill, locale)}
                      </p>
                      <p className="m-0 text-xs text-muted-foreground tabular-nums">
                        {formatDateTime(
                          bill.occurred_at || bill.purchase_at,
                          locale,
                          { date: true, time: false },
                        )}
                      </p>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          )}
        </div>

        {selectedBill && (
          <Field
            label={t("creditAllocationAmount")}
            hint={t("creditAllocationMaxHint").replace(
              "{amount}",
              localizeDigits(
                formatPrice(String(Math.round(maxAllocToman)), locale),
              ),
            )}
          >
            <AmountInput
              mode="digits"
              value={amountDigits}
              onValueChange={(digits) => {
                setAmountDigits(digits);
                setSubmitError(null);
              }}
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
            />
          </Field>
        )}

        {submitError && (
          <FieldMessage variant="error">{submitError}</FieldMessage>
        )}
      </div>
    </ResponsiveSheet>
  );
}

const INSTALLMENT_STATUS_META: Record<
  EntryInstallment["status"],
  {
    variant: "default" | "secondary" | "outline" | "destructive";
    labelKey: MessageKey;
  }
> = {
  paid: { variant: "default", labelKey: "statusPaid" },
  partial: { variant: "secondary", labelKey: "statusPartial" },
  unpaid: { variant: "outline", labelKey: "statusUnpaid" },
  overdue: { variant: "destructive", labelKey: "transactionStatusOverdue" },
};

/** Renders an entry's installment schedule (`RowList`) when non-empty. */
export function EntryInstallmentsSection({
  installments,
}: {
  installments: readonly EntryInstallment[];
}) {
  const { locale, t, localizeDigits } = useI18n();
  const sorted = useMemo(
    () => [...installments].sort((a, b) => a.installment_no - b.installment_no),
    [installments],
  );
  if (sorted.length === 0) return null;
  return (
    <section className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <h3 className="m-0 text-xs font-semibold text-muted-foreground">
          {t("installmentScheduleTitle")}
        </h3>
        <span className="text-xs text-muted-foreground tabular-nums">
          {localizeDigits(String(sorted.length))}
        </span>
      </div>
      <RowList variant="inset">
        {sorted.map((inst) => {
          const statusMeta = INSTALLMENT_STATUS_META[inst.status];
          return (
            <Row
              key={inst.id}
              trailing={
                <span className="shrink-0 text-xs font-bold tabular-nums text-foreground">
                  <PriceValue
                    amount={minorUnitsToToman(inst.amount_minor_units)}
                    locale={locale}
                  />{" "}
                  {t("toman")}
                </span>
              }
            >
              <div className="min-w-0 space-y-1">
                <div className="flex flex-wrap items-center gap-1.5">
                  <span className="text-xs font-semibold text-foreground tabular-nums">
                    {t("installmentNumberPrefix")}{" "}
                    {localizeDigits(String(inst.installment_no))}
                  </span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    <DataValue
                      dir="auto"
                      locale={locale === "fa" ? "fa-IR" : "en-US"}
                    >
                      {formatTransactionDueDate(inst.due_on, locale)}
                    </DataValue>
                  </span>
                  <Badge variant={statusMeta.variant}>
                    {t(statusMeta.labelKey)}
                  </Badge>
                </div>
                <div className="flex flex-wrap items-center gap-3 text-xs text-muted-foreground tabular-nums">
                  <span>
                    {t("installmentPaidLabel")}:{" "}
                    <PriceValue
                      amount={minorUnitsToToman(inst.paid_minor_units)}
                      locale={locale}
                    />{" "}
                    {t("toman")}
                  </span>
                  <span>
                    {t("installmentRemainingLabel")}:{" "}
                    <PriceValue
                      amount={minorUnitsToToman(inst.remaining_minor_units)}
                      locale={locale}
                    />{" "}
                    {t("toman")}
                  </span>
                </div>
              </div>
            </Row>
          );
        })}
      </RowList>
    </section>
  );
}
