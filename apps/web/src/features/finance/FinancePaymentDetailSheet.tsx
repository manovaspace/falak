"use client";

import { OpsApiError } from "@falak/core";
import type { FinancePayment } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  AmountInput,
  Badge,
  Button,
  Field,
  FieldMessage,
  Row,
  RowList,
  Stat,
} from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import { PriceValue } from "../../components/PriceValue";
import ResponsiveSheet from "../../components/Sheet";
import { usePermissions } from "../../lib/auth";
import {
  financePaymentDetailQueryOptions,
  useAllocateFinancePayment,
  useFinancePaymentDetail,
  useSpreadFinancePayment,
  useVoidFinancePayment,
} from "../../lib/data/payments";
import {
  formatExpenseDate,
  paymentMethodLabelKeys,
} from "../../lib/expense-payments";
import { useI18n } from "../../lib/i18n";
import {
  applySpreadProposal,
  canAllocatePrepayment,
  canVoidPayment,
  minorUnitsToToman,
  type SpreadDraftRow,
  sumAllocatedToman,
  validateAllocatePrepaymentInput,
} from "../../lib/payment-rules";
import { apiErrorMessageKey } from "../../shared/errors";
import { formatDateTime } from "../../shared/format-date";
import { VoidPaymentSheet } from "./expenses/VoidPaymentSheet";
import { PartyFact } from "./PartyFact";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";

export { financePaymentDetailQueryOptions };

export function FinancePaymentDetailSheet({
  paymentId,
  row,
  onClose,
  onMissing,
}: {
  paymentId: string | null;
  row: FinancePayment | undefined;
  onClose: () => void;
  onMissing: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const router = useRouter();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const permissions = usePermissions();
  const detail = useFinancePaymentDetail(paymentId ?? "", paymentId !== null);
  const spreadMutation = useSpreadFinancePayment();
  const allocateMutation = useAllocateFinancePayment();
  const voidMutation = useVoidFinancePayment();

  const [allocating, setAllocating] = useState(false);
  const [allocRows, setAllocRows] = useState<SpreadDraftRow[]>([]);
  const [allocError, setAllocError] = useState<string | null>(null);
  const [voidOpen, setVoidOpen] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);

  const payment = detail.data ?? row;
  const isVoided = Boolean(payment?.voided_at);
  const totalToman = minorUnitsToToman(payment?.amount_minor_units);
  const allocatedToman = minorUnitsToToman(payment?.allocated_minor_units);
  const unallocatedToman = minorUnitsToToman(payment?.unallocated_minor_units);

  const canAllocate = canAllocatePrepayment(permissions, payment);
  const canVoid = canVoidPayment(permissions, payment);

  useEffect(() => {
    void paymentId;
    setAllocating(false);
    setAllocRows([]);
    setAllocError(null);
    setVoidOpen(false);
    setNotice(null);
  }, [paymentId]);

  useEffect(() => {
    if (detail.error instanceof OpsApiError && detail.error.status === 404) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  async function openAllocationPlanner() {
    if (!payment?.counterparty_party_id || unallocatedToman <= 0) return;
    setAllocError(null);
    try {
      const proposal = await spreadMutation.mutateAsync({
        direction: payment.direction,
        counterparty_party_id: payment.counterparty_party_id,
        amount: String(unallocatedToman),
      });
      setAllocRows(applySpreadProposal(proposal));
      setAllocating(true);
    } catch (failure) {
      setAllocError(t(apiErrorMessageKey(failure)));
    }
  }

  async function savePrepaymentAllocation() {
    if (!payment) return;
    const validation = validateAllocatePrepaymentInput({
      unallocatedToman,
      allocations: allocRows.map((r) => ({
        entryId: r.entryId,
        amount: r.allocatedToman,
        remainingToman: r.remainingToman,
      })),
    });
    if (validation.allocations) {
      setAllocError(t(validation.allocations));
      return;
    }
    setAllocError(null);
    try {
      await allocateMutation.mutateAsync({
        id: payment.id,
        body: {
          allocations: allocRows
            .filter((r) => r.allocatedToman > 0)
            .map((r) => ({
              entry_id: r.entryId,
              amount: String(r.allocatedToman),
            })),
        },
      });
      setAllocating(false);
      setAllocRows([]);
      setNotice(t("paymentAllocatedNotice"));
    } catch (failure) {
      setAllocError(t(apiErrorMessageKey(failure)));
    }
  }

  const title = payment
    ? payment.counterparty_name || t("paymentNoCounterparty")
    : t("recordStandalonePayment");

  return (
    <>
      <ResponsiveSheet
        variant="full"
        open={paymentId !== null}
        title={title}
        subtitle={
          payment ? formatExpenseDate(payment.paid_at, locale) : undefined
        }
        onClose={onClose}
        footer={
          payment && (canAllocate || canVoid) && !allocating ? (
            <>
              {canAllocate && (
                <Button
                  type="button"
                  variant="outline"
                  disabled={spreadMutation.isPending}
                  onClick={() => void openAllocationPlanner()}
                >
                  <Icon name="sort" className="size-4" />
                  <span>{t("allocatePrepaymentAction")}</span>
                </Button>
              )}
              {canVoid && (
                <Button
                  type="button"
                  variant="destructive"
                  onClick={() => setVoidOpen(true)}
                >
                  {t("voidPayment")}
                </Button>
              )}
            </>
          ) : undefined
        }
      >
        {detail.isError && !payment ? (
          <InlineLoadError
            message={t("paymentsLoadFailed")}
            onRetry={() => void detail.refetch()}
          />
        ) : !payment ? (
          <PartyFactsSkeleton cells={["full", "half", "half"]} />
        ) : (
          <div className="space-y-4">
            {notice && (
              <Alert>
                <AlertDescription>{notice}</AlertDescription>
              </Alert>
            )}

            <div className="flex flex-wrap items-center gap-2">
              <Badge variant="secondary">
                {payment.direction === "in"
                  ? t("paymentDirectionIn")
                  : t("paymentDirectionOut")}
              </Badge>
              <Badge variant="outline">
                {t(paymentMethodLabelKeys[payment.method])}
              </Badge>
              {isVoided && (
                <Badge variant="destructive">{t("voidedPayment")}</Badge>
              )}
              {!isVoided && unallocatedToman > 0 && (
                <Badge variant="outline">
                  {t("unallocatedPrepaymentBadge")}
                </Badge>
              )}
            </div>

            {isVoided && payment.void_reason && (
              <Alert variant="destructive">
                <AlertDescription>
                  {t("voidedReason")}: {payment.void_reason}
                </AlertDescription>
              </Alert>
            )}

            <div className="grid grid-cols-1 gap-2 sm:grid-cols-3">
              <Stat
                label={t("paymentAmount")}
                value={
                  <span className="tabular-nums">
                    <PriceValue amount={totalToman} locale={locale} />{" "}
                    {t("toman")}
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
              <PartyFact label={t("expenseAccount")}>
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

            {allocating && (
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
                          {item.title ||
                            (locale === "fa"
                              ? item.categoryNameFa
                              : item.categoryNameEn) ||
                            item.entryId}
                        </p>
                        <Field label={t("paymentAmount")}>
                          <AmountInput
                            mode="digits"
                            value={
                              item.allocatedToman > 0
                                ? String(item.allocatedToman)
                                : ""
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

                {allocError && (
                  <FieldMessage variant="error">{allocError}</FieldMessage>
                )}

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
                    disabled={
                      allocateMutation.isPending || allocRows.length === 0
                    }
                    onClick={() => void savePrepaymentAllocation()}
                  >
                    {t("save")}
                  </Button>
                </div>
              </section>
            )}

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
                          `/finance/expenses?expense=${encodeURIComponent(alloc.entry_id)}`,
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
                      <div className="min-w-0 space-y-0.5 py-2.5">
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
          </div>
        )}
      </ResponsiveSheet>

      {payment && voidOpen && (
        <VoidPaymentSheet
          payment={{
            id: payment.id,
            amount: totalToman,
            paidAt: payment.paid_at,
            recordedAt: payment.recorded_at,
            method: "other",
            reference: payment.reference ?? undefined,
            note: payment.note ?? undefined,
            recordedByName: payment.recorded_by_name,
            voidedAt: payment.voided_at ?? undefined,
            voidReason: payment.void_reason ?? undefined,
          }}
          onClose={() => setVoidOpen(false)}
          onSubmit={async (reason) => {
            await voidMutation.mutateAsync({ id: payment.id, reason });
            setNotice(t("paymentVoidedNotice"));
          }}
        />
      )}
    </>
  );
}
