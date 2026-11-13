"use client";

import { Badge, Button, cn } from "@manovaspace/ui";
import { displayName } from "../lib/display-name";
import { useI18n } from "../lib/i18n";
import {
  formatReceiptDate,
  paymentMethodLabelKeys,
} from "../lib/receipt-payments";
import type { Receipt, ReceiptPayment } from "../lib/store";
import { PriceValue } from "./PriceValue";

export type ReceiptPaymentsTimelineProps = {
  receipt: Receipt;
  /** True when the role may record and void payments. */
  canVoid: boolean;
  onVoid: (payment: ReceiptPayment) => void;
  /** The ledger is still loading; list rows arrive without payments. */
  loading?: boolean;
  /** The detail query failed, so an empty ledger is unknown, not empty. */
  error?: boolean;
  onRetry?: () => void;
};

/** Every ledger entry, oldest first; voided rows stay visible and muted. */
export function ReceiptPaymentsTimeline({
  receipt,
  canVoid,
  onVoid,
  loading = false,
  error = false,
  onRetry,
}: ReceiptPaymentsTimelineProps) {
  const { locale, t, localizeDigits } = useI18n();
  const payments = receipt.payments;
  const activeCount = payments.filter((payment) => !payment.voidedAt).length;

  return (
    <section className="space-y-2">
      <div className="flex items-center justify-between gap-2">
        <span className="text-xs font-semibold text-muted-foreground">
          {t("payments")}
        </span>
        {payments.length > 0 && (
          <span className="text-[11px] text-muted-foreground tabular-nums">
            {localizeDigits(String(activeCount))}
          </span>
        )}
      </div>

      {error && (
        <div className="flex flex-col items-center gap-2 rounded-xl border border-destructive/30 bg-destructive/5 p-3 text-center">
          <p className="m-0 text-[11px] text-destructive">
            {t("paymentsLoadFailed")}
          </p>
          {onRetry && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="h-7 min-h-11 touch-target px-3 text-[11px]"
              onClick={onRetry}
            >
              {t("retry")}
            </Button>
          )}
        </div>
      )}

      {payments.length === 0 ? (
        error ? null : (
          <p className="m-0 rounded-xl border border-dashed border-border p-3 text-center text-[11px] text-muted-foreground">
            {loading ? t("commonLoading") : t("noPaymentsYet")}
          </p>
        )
      ) : (
        <ol className="m-0 list-none divide-y divide-border rounded-xl border border-border p-0">
          {payments.map((payment) => {
            const voided = Boolean(payment.voidedAt);
            return (
              <li key={payment.id} className="p-3">
                <div className="flex items-start justify-between gap-3">
                  <div className="flex min-w-0 flex-wrap items-center gap-1.5">
                    <span
                      className={cn(
                        "text-xs font-semibold tabular-nums",
                        voided && "text-muted-foreground line-through",
                      )}
                    >
                      {formatReceiptDate(payment.paidAt, locale)}
                    </span>
                    <Badge
                      variant="secondary"
                      className="py-0 px-1.5 text-[10px] font-normal"
                    >
                      {t(paymentMethodLabelKeys[payment.method])}
                    </Badge>
                    {voided && (
                      <Badge
                        variant="outline"
                        className="py-0 px-1.5 text-[10px] font-normal text-muted-foreground"
                      >
                        {t("voidedPayment")}
                      </Badge>
                    )}
                  </div>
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
                </div>

                <div className="mt-1 space-y-0.5 text-[11px] text-muted-foreground">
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

                {canVoid && !voided && (
                  <button
                    type="button"
                    onClick={() => onVoid(payment)}
                    className="mt-1.5 text-[11px] font-semibold text-destructive hover:underline cursor-pointer"
                  >
                    {t("voidPayment")}
                  </button>
                )}
              </li>
            );
          })}
        </ol>
      )}
    </section>
  );
}
