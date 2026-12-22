"use client";

import type { FinancePayment } from "@falak/core/api/generated";
import { Alert, AlertDescription, Badge, Button } from "@manovaspace/ui";
import Icon from "../../components/Icon";
import { InlineLoadError } from "../../components/InlineLoadError";
import ResponsiveSheet from "../../components/Sheet";
import {
  formatTransactionDate,
  paymentMethodLabelKeys,
} from "../../lib/transaction-payments";
import { financePaymentDetailQueryOptions } from "./api/payments";
import {
  PaymentAllocationPlanner,
  PaymentAllocationsList,
  PaymentSummary,
} from "./FinancePaymentDetailSections";
import { PartyFactsSkeleton } from "./PartyFactsSkeleton";
import { PaymentAttachmentsSection } from "./payments/PaymentAttachmentsSection";
import { VoidPaymentSheet } from "./transactions/VoidPaymentSheet";
import { useFinancePaymentDetailSheet } from "./use-finance-payment-detail-sheet";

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
  const sheet = useFinancePaymentDetailSheet({ paymentId, row, onMissing });
  const {
    t,
    locale,
    detail,
    spreadMutation,
    voidMutation,
    payment,
    isVoided,
    totalToman,
    unallocatedToman,
    notice,
    setNotice,
    canAllocate,
    canVoid,
    canAttach,
    allocating,
    openAllocationPlanner,
    voidOpen,
    setVoidOpen,
    title,
  } = sheet;

  return (
    <>
      <ResponsiveSheet
        variant="full"
        open={paymentId !== null}
        title={title}
        subtitle={
          payment ? formatTransactionDate(payment.paid_at, locale) : undefined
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
            <PaymentSummary sheet={sheet} payment={payment} />

            {allocating && <PaymentAllocationPlanner sheet={sheet} />}

            <PaymentAllocationsList sheet={sheet} payment={payment} />

            <PaymentAttachmentsSection
              paymentId={payment.id}
              attachments={payment.attachments ?? []}
              canAttach={canAttach}
            />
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
