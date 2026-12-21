"use client";

import type { PayslipDetail } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  Field,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useEffect, useState } from "react";
import { useDialog } from "../../../components/Dialog";
import { PriceValue } from "../../../components/PriceValue";
import { useI18n } from "../../../lib/i18n";
import {
  closedPaymentMethodLabelKeys,
  minorUnitsToToman,
  NON_CHEQUE_PAYMENT_METHODS,
} from "../../../lib/payment-rules";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useMoneyAccounts } from "../../finance";
import {
  useApprovePayslip,
  usePayPayslip,
  useVoidPayslip,
  useVoidPayslipPayment,
} from "../api/payslips";
import {
  cashToPayMinorUnits,
  payslipErrorMessageKey,
} from "./model/payslip-helpers";

type Mode = "idle" | "void" | "reverse" | "pay";

/** Action footer and inline pay/void/reverse forms for a server payslip. */
export function PayslipActionPanel({
  detail,
  period,
}: {
  detail: PayslipDetail;
  period: string;
}) {
  const { locale, t } = useI18n();
  const can = useCan();
  const { confirm } = useDialog();

  const canApprove = can("finance.entries.write");
  const canVoid = can("finance.entries.void");
  const canPay = can("finance.payments.record");
  const canReverse = can("finance.payments.void");

  const approveMutation = useApprovePayslip(detail.id, period);
  const voidMutation = useVoidPayslip(detail.id, period);
  const payMutation = usePayPayslip(detail.id, period);
  const reverseMutation = useVoidPayslipPayment(detail.id, period);

  const moneyAccounts = useMoneyAccounts({
    enabled: detail.status === "approved" && canPay,
  });
  const activeAccounts = (moneyAccounts.data ?? []).filter((a) => a.isActive);

  const [mode, setMode] = useState<Mode>("idle");
  const [reason, setReason] = useState("");
  const [reasonError, setReasonError] = useState<string | null>(null);
  const [accountId, setAccountId] = useState("");
  const [method, setMethod] = useState<string>("bank_transfer");
  const [actionError, setActionError] = useState<string | null>(null);

  useEffect(() => {
    setMode("idle");
    setReason("");
    setReasonError(null);
    setActionError(null);
  }, [detail.id, detail.status, detail.version]);

  useEffect(() => {
    if (!accountId && activeAccounts.length > 0) {
      setAccountId(activeAccounts[0]!.id);
    }
  }, [accountId, activeAccounts]);

  const cashMinor = cashToPayMinorUnits(
    detail.net_minor_units,
    detail.advance_settlement_minor_units,
  );
  const cashToman = minorUnitsToToman(cashMinor);
  const isNetPayable = BigInt(detail.net_minor_units || "0") > 0n;

  const showError = (err: unknown) => {
    const key = payslipErrorMessageKey(err);
    setActionError(key ? t(key) : t(apiErrorMessageKey(err)));
  };

  const handleApprove = async () => {
    setActionError(null);
    const ok = await confirm({
      title: t("payslipsApprove"),
      body: t("payslipsConfirmApprove"),
      confirmLabel: t("payslipsApprove"),
    });
    if (!ok) return;
    try {
      await approveMutation.mutateAsync(detail.version);
    } catch (err) {
      showError(err);
    }
  };

  const handleReasonSubmit = async () => {
    const trimmed = reason.trim();
    if (!trimmed) {
      setReasonError(t("payslipsReasonRequired"));
      return;
    }
    setReasonError(null);
    setActionError(null);
    try {
      if (mode === "void") {
        await voidMutation.mutateAsync({
          version: detail.version,
          reason: trimmed,
        });
      } else if (mode === "reverse") {
        await reverseMutation.mutateAsync({
          version: detail.version,
          reason: trimmed,
        });
      }
      setMode("idle");
    } catch (err) {
      showError(err);
    }
  };

  const handlePaySubmit = async () => {
    if (!accountId) return;
    const selectedAccount = activeAccounts.find((a) => a.id === accountId);
    const ok = await confirm({
      title: t("payslipsPay"),
      body: t("payslipsConfirmPay")
        .replace("{amount}", String(cashToman))
        .replace("{account}", selectedAccount?.label ?? accountId),
      confirmLabel: t("payslipsPay"),
    });
    if (!ok) return;
    setActionError(null);
    try {
      await payMutation.mutateAsync({
        version: detail.version,
        money_account_id: accountId,
        method,
      });
      setMode("idle");
    } catch (err) {
      showError(err);
    }
  };

  const busy =
    approveMutation.isPending ||
    voidMutation.isPending ||
    payMutation.isPending ||
    reverseMutation.isPending;

  return (
    <div className="flex flex-col gap-3 border-t border-border pt-4">
      {actionError && (
        <Alert variant="destructive">
          <AlertDescription>{actionError}</AlertDescription>
        </Alert>
      )}

      {(mode === "void" || mode === "reverse") && (
        <div className="flex flex-col gap-2 rounded-lg border border-border p-3">
          <Field
            label={t("payslipsReasonLabel")}
            htmlFor="payslip-action-reason"
            error={reasonError ?? undefined}
          >
            <Input
              id="payslip-action-reason"
              size="touch"
              value={reason}
              onChange={(e) => setReason(e.target.value)}
            />
          </Field>
          <div className="flex items-center gap-2">
            <Button
              size="touch"
              variant="destructive"
              disabled={busy}
              onClick={() => void handleReasonSubmit()}
            >
              {mode === "void"
                ? t("payslipsVoid")
                : t("payslipsReversePayment")}
            </Button>
            <Button
              size="touch"
              variant="ghost"
              disabled={busy}
              onClick={() => setMode("idle")}
            >
              {t("cancel")}
            </Button>
          </div>
        </div>
      )}

      {mode === "pay" && (
        <div className="flex flex-col gap-3 rounded-lg border border-border p-3">
          <div className="flex items-center justify-between text-sm">
            <span className="text-muted-foreground">
              {t("payslipsCashToPay")}
            </span>
            <PriceValue amount={cashToman} locale={locale} />
          </div>
          <Field label={t("payslipsPayAccount")} htmlFor="payslip-pay-account">
            <Select value={accountId} onValueChange={setAccountId}>
              <SelectTrigger id="payslip-pay-account">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {activeAccounts.map((acc) => (
                  <SelectItem key={acc.id} value={acc.id}>
                    {acc.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field label={t("payslipsPayMethod")} htmlFor="payslip-pay-method">
            <Select value={method} onValueChange={setMethod}>
              <SelectTrigger id="payslip-pay-method">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {NON_CHEQUE_PAYMENT_METHODS.map((m) => (
                  <SelectItem key={m} value={m}>
                    {t(closedPaymentMethodLabelKeys[m])}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <div className="flex items-center gap-2">
            <Button
              size="touch"
              disabled={busy || !accountId}
              onClick={() => void handlePaySubmit()}
            >
              {t("payslipsPay")}
            </Button>
            <Button
              size="touch"
              variant="ghost"
              disabled={busy}
              onClick={() => setMode("idle")}
            >
              {t("cancel")}
            </Button>
          </div>
        </div>
      )}

      {mode === "idle" && (
        <div className="flex flex-wrap items-center gap-2">
          {detail.status === "draft" && canApprove && (
            <Button
              size="touch"
              disabled={busy}
              onClick={() => void handleApprove()}
            >
              {t("payslipsApprove")}
            </Button>
          )}
          {detail.status === "approved" && canPay && isNetPayable && (
            <Button size="touch" disabled={busy} onClick={() => setMode("pay")}>
              {t("payslipsPay")}
            </Button>
          )}
          {(detail.status === "draft" || detail.status === "approved") &&
            canVoid && (
              <Button
                size="touch"
                variant="outline"
                disabled={busy}
                onClick={() => setMode("void")}
              >
                {t("payslipsVoid")}
              </Button>
            )}
          {detail.status === "paid" && canReverse && (
            <Button
              size="touch"
              variant="outline"
              disabled={busy}
              onClick={() => setMode("reverse")}
            >
              {t("payslipsReversePayment")}
            </Button>
          )}
        </div>
      )}
    </div>
  );
}
