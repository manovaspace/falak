"use client";

import type { Guarantee } from "@falak/core/api/generated";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  Field,
  FieldMessage,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea } from "@manovaspace/ui/experimental";
import { useI18n } from "../../../../lib/i18n";
import { useMoneyAccounts } from "../../api/money-accounts";

export type GuaranteeTransitionDialogProps = {
  guarantee: Guarantee | null;
  confirmKind: "return" | "enforce" | null;
  partyLabel: string;
  toman: number;
  reason: string;
  moneyAccountId: string;
  accountError: string | null;
  pending: boolean;
  onReasonChange: (value: string) => void;
  onMoneyAccountChange: (value: string) => void;
  onClose: () => void;
  onConfirm: () => void;
};

/** Confirmation dialog for returning or enforcing a held guarantee cheque. */
export function GuaranteeTransitionDialog({
  guarantee,
  confirmKind,
  partyLabel,
  toman,
  reason,
  moneyAccountId,
  accountError,
  pending,
  onReasonChange,
  onMoneyAccountChange,
  onClose,
  onConfirm,
}: GuaranteeTransitionDialogProps) {
  const { t, localizeDigits } = useI18n();
  const accounts = useMoneyAccounts({
    enabled: confirmKind === "enforce",
  });
  const activeAccounts = (accounts.data ?? []).filter((a) => a.isActive);

  const descriptionKey =
    confirmKind === "enforce"
      ? guarantee?.direction === "received"
        ? "guaranteesEnforceConfirmIn"
        : guarantee?.direction === "issued"
          ? "guaranteesEnforceConfirmOut"
          : "guaranteesEnforceConfirm"
      : "guaranteesReturnConfirm";

  return (
    <AlertDialog
      open={Boolean(confirmKind)}
      onOpenChange={(open) => {
        if (!open && !pending) onClose();
      }}
    >
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>
            {t(
              confirmKind === "enforce"
                ? "guaranteesEnforce"
                : "guaranteesReturn",
            )}
          </AlertDialogTitle>
          <AlertDialogDescription>
            {t(descriptionKey)
              .replace("{party}", partyLabel)
              .replace(
                "{amount}",
                `${localizeDigits(String(toman))} ${t("toman")}`,
              )}
          </AlertDialogDescription>
        </AlertDialogHeader>
        {confirmKind === "enforce" && (
          <Field
            label={t("guaranteesEnforceAccount")}
            htmlFor="g-enforce-account"
            required
          >
            <Select value={moneyAccountId} onValueChange={onMoneyAccountChange}>
              <SelectTrigger id="g-enforce-account">
                <SelectValue
                  placeholder={t("guaranteesEnforceAccountPlaceholder")}
                />
              </SelectTrigger>
              <SelectContent>
                {activeAccounts.map((acc) => (
                  <SelectItem key={acc.id} value={acc.id}>
                    {acc.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            {accountError && (
              <FieldMessage variant="error">{accountError}</FieldMessage>
            )}
          </Field>
        )}
        <Field label={t("guaranteesTransitionReason")} htmlFor="g-reason">
          <Textarea
            id="g-reason"
            rows={2}
            maxLength={1000}
            value={reason}
            onChange={(e) => onReasonChange(e.target.value)}
          />
        </Field>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending} onClick={onClose}>
            {t("cancel")}
          </AlertDialogCancel>
          <AlertDialogAction
            disabled={pending}
            onClick={(e) => {
              e.preventDefault();
              onConfirm();
            }}
          >
            {t(
              confirmKind === "enforce"
                ? "guaranteesEnforce"
                : "guaranteesReturn",
            )}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
