import type { FinancePayment } from "@falak/core/api/generated";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { useI18n } from "../../lib/i18n";
import {
  applySpreadProposal,
  canAllocatePrepayment,
  canVoidPayment,
  minorUnitsToToman,
  type SpreadDraftRow,
  validateAllocatePrepaymentInput,
} from "../../lib/payment-rules";
import { useCan } from "../../shared/capabilities";
import { apiErrorMessageKey, isNotFound } from "../../shared/errors";
import {
  useAllocateFinancePayment,
  useFinancePaymentDetail,
  useSpreadFinancePayment,
  useVoidFinancePayment,
} from "./api/payments";

/** State, queries and handlers of the payment detail sheet. */
export function useFinancePaymentDetailSheet({
  paymentId,
  row,
  onMissing,
}: {
  paymentId: string | null;
  row: FinancePayment | undefined;
  onMissing: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const router = useRouter();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const can = useCan();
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

  const canAllocate = canAllocatePrepayment(can, payment);
  const canVoid = canVoidPayment(can, payment);
  const canAttach =
    Boolean(payment) &&
    !isVoided &&
    (payment?.allowed_actions !== undefined
      ? payment.allowed_actions.includes("attach")
      : can("finance.payments.record"));

  useEffect(() => {
    void paymentId;
    setAllocating(false);
    setAllocRows([]);
    setAllocError(null);
    setVoidOpen(false);
    setNotice(null);
  }, [paymentId]);

  useEffect(() => {
    if (isNotFound(detail.error)) {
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

  return {
    locale,
    t,
    localizeDigits,
    kitLocale,
    router,
    detail,
    spreadMutation,
    allocateMutation,
    voidMutation,
    allocating,
    setAllocating,
    allocRows,
    setAllocRows,
    allocError,
    voidOpen,
    setVoidOpen,
    notice,
    setNotice,
    payment,
    isVoided,
    totalToman,
    allocatedToman,
    unallocatedToman,
    canAllocate,
    canVoid,
    canAttach,
    openAllocationPlanner,
    savePrepaymentAllocation,
    title,
  };
}

export type FinancePaymentDetailState = ReturnType<
  typeof useFinancePaymentDetailSheet
>;
