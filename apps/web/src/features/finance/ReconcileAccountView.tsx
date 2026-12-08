"use client";

import type { ReconcileMoneyAccountInput } from "@falak/core/api/generated";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AmountInput,
  Field,
  Stat,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { type FormEvent, useEffect, useState } from "react";
import { ToneBadge } from "../../components/ui";
import { useI18n } from "../../lib/i18n";
import {
  canSubmitReconcile,
  countedMinorFromDigits,
  reasonRequired,
  reconcileDifference,
  reconcileRequestBody,
} from "./model/money-account-reconcile";
import type { MoneyAccount } from "./model/money-accounts";
import { MoneyAccountBalance } from "./money-account-helpers";

const DIFFERENCE_LABEL = {
  clean: "reconcileDiffClean",
  surplus: "reconcileDiffSurplus",
  shortage: "reconcileDiffShortage",
} as const;

const DIFFERENCE_TONE = {
  clean: "neutral",
  surplus: "default",
  shortage: "danger",
} as const;

/**
 * Reconcile form of one non-tip-box account: read-only system balance, the
 * counted balance, a live difference, and a reason only when the difference
 * is not zero. A difference opens a confirmation dialog that names the amount.
 */
export function ReconcileAccountView({
  account,
  formId,
  pending,
  onCanSubmitChange,
  onSubmit,
}: {
  account: MoneyAccount;
  formId: string;
  pending: boolean;
  onCanSubmitChange: (canSubmit: boolean) => void;
  onSubmit: (body: ReconcileMoneyAccountInput) => void;
}) {
  const { t, locale } = useI18n();
  const [digits, setDigits] = useState("");
  const [reason, setReason] = useState("");
  const [confirmOpen, setConfirmOpen] = useState(false);

  const countedMinor = countedMinorFromDigits(digits, account.currency);
  const difference = reconcileDifference(
    countedMinor,
    account.balanceMinorUnits,
  );
  const requiresReason = reasonRequired(difference);
  const canSubmit = canSubmitReconcile(countedMinor, difference, reason);

  useEffect(() => {
    onCanSubmitChange(canSubmit && !pending);
  }, [canSubmit, pending, onCanSubmitChange]);

  const submitBody = () =>
    countedMinor === null
      ? null
      : reconcileRequestBody(countedMinor, difference, reason);

  const handleSubmit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (!canSubmit || pending) return;
    if (requiresReason) {
      setConfirmOpen(true);
      return;
    }
    const body = submitBody();
    if (body) onSubmit(body);
  };

  const confirm = () => {
    setConfirmOpen(false);
    const body = submitBody();
    if (body) onSubmit(body);
  };

  return (
    <form id={formId} onSubmit={handleSubmit} className="space-y-4">
      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
        <Stat
          label={t("reconcileSystemBalance")}
          value={
            <MoneyAccountBalance
              balanceMinorUnits={account.balanceMinorUnits}
              currency={account.currency}
              locale={locale}
            />
          }
        />
        <Field
          label={t("reconcileCountedBalance")}
          htmlFor={`${formId}-counted`}
          required
          hint={t("reconcileCountedHint")}
        >
          <AmountInput
            id={`${formId}-counted`}
            mode="digits"
            value={digits}
            onValueChange={setDigits}
            unit={t("toman")}
            locale={locale}
            words={false}
            size="touch"
            aria-required="true"
            disabled={pending}
          />
        </Field>
      </div>

      <div className="flex flex-wrap items-center gap-2 text-sm">
        <span className="text-muted-foreground">
          {t("reconcileDifference")}
        </span>
        {difference ? (
          <>
            <ToneBadge tone={DIFFERENCE_TONE[difference.tone]}>
              {t(DIFFERENCE_LABEL[difference.tone])}
            </ToneBadge>
            <MoneyAccountBalance
              balanceMinorUnits={difference.minor}
              currency={account.currency}
              locale={locale}
            />
          </>
        ) : (
          <span className="text-muted-foreground">—</span>
        )}
      </div>

      {requiresReason && (
        <Field
          label={t("reconcileReason")}
          htmlFor={`${formId}-reason`}
          required
          error={
            reason.trim() === "" ? t("reconcileReasonRequired") : undefined
          }
        >
          <Textarea
            id={`${formId}-reason`}
            rows={3}
            value={reason}
            onChange={(event) => setReason(event.target.value)}
            disabled={pending}
            aria-required="true"
          />
        </Field>
      )}

      <AlertDialog open={confirmOpen} onOpenChange={setConfirmOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("reconcileConfirmTitle")}</AlertDialogTitle>
            <AlertDialogDescription>
              {t("reconcileConfirmBody")}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {difference && (
            <p className="px-4 text-sm">
              <span className="text-muted-foreground">
                {t("reconcileConfirmAmount")}:{" "}
              </span>
              <MoneyAccountBalance
                balanceMinorUnits={difference.minor}
                currency={account.currency}
                locale={locale}
              />
            </p>
          )}
          <AlertDialogFooter>
            <AlertDialogCancel>{t("cancel")}</AlertDialogCancel>
            <AlertDialogAction
              onClick={(event) => {
                event.preventDefault();
                confirm();
              }}
            >
              {t("reconcileConfirmAction")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </form>
  );
}
