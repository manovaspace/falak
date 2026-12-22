"use client";

import { Badge, Button, cn, Row, RowList } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { PriceValue } from "../../../components/PriceValue";
import { displayName } from "../../../lib/display-name";
import { useI18n } from "../../../lib/i18n";
import type { Transaction, TransactionPayment } from "../../../lib/store";
import { paymentMethodLabelKeys } from "../../../lib/transaction-payments";
import { formatDateTime } from "../../../shared/format-date";
import { PaymentAttachmentChips } from "../payments/PaymentAttachmentChips";

export type TransactionPaymentsTimelineProps = {
  transaction: Transaction;
  /** True when the role may record and void payments. */
  canVoid: boolean;
  onVoid: (payment: TransactionPayment) => void;
  /** Opens the stacked payment detail & attachment management sheet. */
  onOpenPayment?: (payment: TransactionPayment) => void;
  /** The ledger is still loading; list rows arrive without payments. */
  loading?: boolean;
  /** The detail query failed, so an empty ledger is unknown, not empty. */
  error?: boolean;
  onRetry?: () => void;
};

/** A row's void button follows the server's `void` action when the row names its actions, else the screen's check. */
function rowCanVoid(payment: TransactionPayment, fallback: boolean): boolean {
  if (payment.allowedActions === undefined) return fallback;
  return payment.allowedActions.includes("void");
}

/** Every ledger entry, oldest first; voided rows stay visible and muted. */
export function TransactionPaymentsTimeline({
  transaction,
  canVoid,
  onVoid,
  onOpenPayment,
  loading = false,
  error = false,
  onRetry,
}: TransactionPaymentsTimelineProps) {
  const { locale, t, localizeDigits } = useI18n();
  const payments = transaction.payments;
  const activeCount = payments.filter((payment) => !payment.voidedAt).length;

  return (
    <section className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-semibold text-muted-foreground">
          {t("payments")}
        </span>
        {payments.length > 0 && (
          <span className="text-xs text-muted-foreground tabular-nums">
            {localizeDigits(String(activeCount))}
          </span>
        )}
      </div>

      {error && (
        <div className="flex flex-col items-center gap-2 rounded-xl border border-destructive/30 bg-destructive/5 p-3 text-center">
          <p className="m-0 text-xs text-destructive">
            {t("paymentsLoadFailed")}
          </p>
          {onRetry && (
            <Button
              type="button"
              variant="outline"
              size="touch"
              className="min-h-11"
              onClick={onRetry}
            >
              <span className="text-xs">{t("retry")}</span>
            </Button>
          )}
        </div>
      )}

      {payments.length === 0 ? (
        error ? null : (
          <p className="m-0 rounded-xl border border-dashed border-border p-3 text-center text-xs text-muted-foreground">
            {loading ? t("commonLoading") : t("noPaymentsYet")}
          </p>
        )
      ) : (
        <RowList variant="inset">
          {payments.map((payment) => {
            const voided = Boolean(payment.voidedAt);
            return (
              <Row
                key={payment.id}
                trailing={
                  <span
                    className={cn(
                      "shrink-0 text-sm font-bold tabular-nums",
                      voided
                        ? "text-muted-foreground line-through"
                        : "text-foreground",
                    )}
                  >
                    <PriceValue amount={payment.amount} locale={locale} />
                  </span>
                }
              >
                <div className="min-w-0 space-y-1">
                  <div className="flex min-w-0 flex-wrap items-center gap-1.5">
                    <span
                      className={cn(
                        "text-xs font-semibold tabular-nums",
                        voided && "text-muted-foreground line-through",
                      )}
                    >
                      {formatDateTime(payment.paidAt, locale)}
                    </span>
                    <Badge variant="secondary">
                      {t(paymentMethodLabelKeys[payment.method])}
                    </Badge>
                    {voided && (
                      <Badge variant="outline">
                        <span className="text-muted-foreground">
                          {t("voidedPayment")}
                        </span>
                      </Badge>
                    )}
                  </div>

                  <div className="space-y-0.5 text-xs text-muted-foreground">
                    {payment.recordedByName && (
                      <p className="m-0">
                        {t("operator")}:{" "}
                        {displayName(payment.recordedByName)[locale]}
                      </p>
                    )}
                    {payment.reference && (
                      <p className="m-0">
                        {t("paymentReference")}:{" "}
                        <span className="tabular-nums">
                          {localizeDigits(payment.reference)}
                        </span>
                      </p>
                    )}
                    {payment.note && (
                      <p className="m-0 whitespace-pre-wrap">{payment.note}</p>
                    )}
                    {voided && (
                      <p className="m-0 text-destructive">
                        {t("voidedReason")}: {payment.voidReason || "—"}
                      </p>
                    )}
                  </div>

                  <PaymentAttachmentChips
                    paymentId={payment.id}
                    attachments={payment.attachments}
                    voided={voided}
                  />

                  <div className="flex flex-wrap items-center gap-1">
                    {onOpenPayment && (
                      <Button
                        type="button"
                        variant="ghost"
                        size="touch"
                        onClick={() => onOpenPayment(payment)}
                      >
                        <Icon
                          name="paperclip"
                          className="size-3.5 text-muted-foreground"
                        />
                        <span className="text-xs font-medium text-muted-foreground">
                          {t("paymentOpenDetail")}
                        </span>
                      </Button>
                    )}
                    {rowCanVoid(payment, canVoid) && !voided && (
                      <Button
                        type="button"
                        variant="ghost"
                        size="touch"
                        onClick={() => onVoid(payment)}
                        className="min-h-11"
                      >
                        <span className="text-xs font-semibold text-destructive">
                          {t("voidPayment")}
                        </span>
                      </Button>
                    )}
                  </div>
                </div>
              </Row>
            );
          })}
        </RowList>
      )}
    </section>
  );
}
