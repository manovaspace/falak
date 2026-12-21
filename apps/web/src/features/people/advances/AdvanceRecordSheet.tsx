"use client";

import type { CurrentAccountDetail } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Button,
  EmptyState,
  Field,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { WheelDatePicker } from "@manovaspace/ui/experimental";
import { useEffect, useState } from "react";
import { PriceValue } from "../../../components/PriceValue";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import {
  closedPaymentMethodLabelKeys,
  minorUnitsToToman,
  NON_CHEQUE_PAYMENT_METHODS,
} from "../../../lib/payment-rules";
import { currentJalaliMonthRange } from "../../../lib/people/jalali-period";
import { useCan } from "../../../shared/capabilities";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useMoneyAccounts } from "../../finance";
import { useRecordAdvance } from "../api/advances";
import {
  advanceErrorKey,
  parseWholeTomanPositiveMinorUnits,
} from "./model/advance-helpers";

/** Sheet to record a staff advance from an employee's page. */
export function AdvanceRecordSheet({
  open,
  onClose,
  partyId,
  employeeName,
  account,
}: {
  open: boolean;
  onClose: () => void;
  partyId: string;
  employeeName: string;
  account?: CurrentAccountDetail;
}) {
  if (!open) return null;
  return (
    <AdvanceRecordBody
      onClose={onClose}
      partyId={partyId}
      employeeName={employeeName}
      account={account}
    />
  );
}

function AdvanceRecordBody({
  onClose,
  partyId,
  employeeName,
  account,
}: {
  onClose: () => void;
  partyId: string;
  employeeName: string;
  account?: CurrentAccountDetail;
}) {
  const { locale, t } = useI18n();
  const can = useCan();
  const canReadOwed = can("finance.entries.read");
  const canPay = can("finance.payments.record");

  const moneyAccounts = useMoneyAccounts({ enabled: canPay });
  const activeAccounts = (moneyAccounts.data ?? []).filter((a) => a.isActive);
  const recordAdvance = useRecordAdvance(partyId);

  const [amountToman, setAmountToman] = useState("");
  const [accountId, setAccountId] = useState("");
  const [method, setMethod] = useState<string>("cash");
  const [paidDate, setPaidDate] = useState(
    () => currentJalaliMonthRange().from,
  );
  const [note, setNote] = useState("");
  const [amountError, setAmountError] = useState<string | null>(null);
  const [submitError, setSubmitError] = useState<string | null>(null);

  useEffect(() => {
    if (!accountId && activeAccounts.length > 0) {
      setAccountId(activeAccounts[0]!.id);
    }
  }, [accountId, activeAccounts]);

  const handleSubmit = async () => {
    setAmountError(null);
    setSubmitError(null);
    const minorUnits = parseWholeTomanPositiveMinorUnits(amountToman);
    if (minorUnits === null) {
      setAmountError(t("advanceAmountRule"));
      return;
    }
    if (!accountId) {
      setSubmitError(t("advanceRefusedAccount"));
      return;
    }
    try {
      await recordAdvance.mutateAsync({
        party_id: partyId,
        amount_minor_units: minorUnits,
        money_account_id: accountId,
        method,
        paid_at: paidDate ? `${paidDate}T12:00:00Z` : undefined,
        note: note.trim() ? note.trim() : null,
      });
      onClose();
    } catch (err) {
      const key = advanceErrorKey(err);
      setSubmitError(key ? t(key) : t(apiErrorMessageKey(err)));
    }
  };

  return (
    <ResponsiveSheet open onClose={onClose} title={t("advanceTitle")}>
      <div className="flex flex-col gap-4">
        <div className="flex items-center justify-between text-sm">
          <span className="text-muted-foreground">{t("advanceEmployee")}</span>
          <span className="font-medium">{employeeName}</span>
        </div>

        {canReadOwed && account && (
          <div className="flex items-center justify-between rounded-lg border border-border p-3 text-sm">
            <span className="text-muted-foreground">{t("advanceOwed")}</span>
            <PriceValue
              amount={minorUnitsToToman(account.balance_minor_units)}
              locale={locale}
            />
          </div>
        )}

        {submitError && (
          <Alert variant="destructive">
            <AlertDescription>{submitError}</AlertDescription>
          </Alert>
        )}

        <Field
          label={t("advanceAmount")}
          htmlFor="advance-amount-input"
          error={amountError ?? undefined}
        >
          <Input
            id="advance-amount-input"
            size="touch"
            inputMode="decimal"
            value={amountToman}
            onChange={(e) => setAmountToman(e.target.value)}
          />
        </Field>

        {moneyAccounts.isSuccess && activeAccounts.length === 0 ? (
          <EmptyState title={t("advanceNoAccount")} />
        ) : (
          <Field label={t("advanceAccount")} htmlFor="advance-account-select">
            <Select value={accountId} onValueChange={setAccountId}>
              <SelectTrigger id="advance-account-select">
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
        )}

        <Field label={t("advanceMethod")} htmlFor="advance-method-select">
          <Select value={method} onValueChange={setMethod}>
            <SelectTrigger id="advance-method-select">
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

        <Field label={t("advancePaidAt")} htmlFor="advance-paid-at">
          <WheelDatePicker
            value={paidDate}
            onValueChange={setPaidDate}
            locale={locale === "fa" ? "fa" : undefined}
            className="w-full"
          />
        </Field>

        <Field label={t("advanceNote")} htmlFor="advance-note">
          <Input
            id="advance-note"
            size="touch"
            maxLength={500}
            value={note}
            onChange={(e) => setNote(e.target.value)}
          />
        </Field>

        <div className="flex items-center justify-end gap-2 border-t border-border pt-3">
          <Button
            type="button"
            size="touch"
            variant="outline"
            disabled={recordAdvance.isPending}
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={recordAdvance.isPending || activeAccounts.length === 0}
            onClick={() => void handleSubmit()}
          >
            {t("advanceSubmit")}
          </Button>
        </div>
      </div>
    </ResponsiveSheet>
  );
}
