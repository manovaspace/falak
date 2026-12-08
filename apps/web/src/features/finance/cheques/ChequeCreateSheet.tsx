"use client";

import type { Cheque } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  AmountInput,
  Button,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { Textarea, WheelDatePicker } from "@manovaspace/ui/experimental";
import { useState } from "react";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { useMoneyAccounts } from "../api/money-accounts";
import { usePartyOptions } from "../api/parties";
import type { MoneyAccount } from "../model/money-accounts";
import { useCreateReceivedCheque } from "./api/cheques";
import {
  buildReceivedChequeBody,
  EMPTY_RECEIVED_FORM,
  type ReceivedChequeErrors,
  type ReceivedChequeForm,
  SAYAD_ID_DIGITS,
  saveErrorKey,
  validateReceivedCheque,
} from "./model/form";

/** The error a field shows; amount and its toman entry share the one error. */
type ErrorField = keyof ReceivedChequeErrors;

export type ChequeCreateSheetProps = {
  onClose: () => void;
  /** Called with the new cheque id; the caller opens its detail. */
  onCreated: (id: string) => void;
  /** When replacing a cheque, pre-fills party/account and sets replaces_cheque_id. */
  replacesCheque?: Cheque | null;
};

/**
 * Records a received cheque. Only the received form exists here: issued
 * cheques come from a cheque book (owner decision 2026-12-08, question 4).
 * Payment is a second step, so this sheet has no record-payment action.
 */
export function ChequeCreateSheet({
  onClose,
  onCreated,
  replacesCheque,
}: ChequeCreateSheetProps) {
  const { t, locale, localizeDigits } = useI18n();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const [form, setForm] = useState<ReceivedChequeForm>(() => ({
    ...EMPTY_RECEIVED_FORM,
    partyId:
      replacesCheque?.drawer_party_id ?? replacesCheque?.payee_party_id ?? "",
    moneyAccountId: replacesCheque?.money_account_id ?? "",
  }));
  const [replaceReason, setReplaceReason] = useState("");
  // A field shows its error after the first submit attempt or once it has been changed.
  const [attempted, setAttempted] = useState(false);
  const [dirty, setDirty] = useState<Partial<Record<ErrorField, boolean>>>({});
  const [saveError, setSaveError] = useState<string | null>(null);
  const create = useCreateReceivedCheque();
  const accounts = useMoneyAccounts();
  const parties = usePartyOptions();
  const errors = validateReceivedCheque(form);

  /** Stores the patch; `touched` is the error field the change belongs to. */
  const update = (patch: Partial<ReceivedChequeForm>, touched?: ErrorField) => {
    setForm((prev) => ({ ...prev, ...patch }));
    if (touched) setDirty((prev) => ({ ...prev, [touched]: true }));
    setSaveError(null);
  };
  const shown = (field: ErrorField) => {
    const key = errors[field];
    return key && (attempted || dirty[field]) ? t(key) : null;
  };

  const submit = () => {
    setAttempted(true);
    if (Object.keys(errors).length > 0 || create.isPending) return;
    create.mutate(
      {
        ...buildReceivedChequeBody(form),
        ...(replacesCheque
          ? {
              replaces_cheque_id: replacesCheque.id,
              ...(replaceReason.trim()
                ? { replace_reason: replaceReason.trim() }
                : {}),
            }
          : {}),
      },
      {
        onSuccess: (cheque) => onCreated(cheque.id),
        onError: (error) => {
          const key = saveErrorKey(error);
          setSaveError(t(key ?? "chequesSaveFailed"));
        },
      },
    );
  };

  return (
    <ResponsiveSheet
      variant="full"
      title={t("chequesNewTitle")}
      subtitle={t("chequesNewHint")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={onClose}
          >
            {t("cancel")}
          </Button>
          <Button
            type="button"
            size="touch"
            disabled={create.isPending}
            onClick={submit}
          >
            {t("chequesFormSubmit")}
          </Button>
        </>
      }
    >
      <form
        className="flex flex-col gap-4"
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          submit();
        }}
      >
        {replacesCheque && (
          <Alert>
            <AlertDescription>
              {t("chequesReplaceBanner").replace(
                "{serial}",
                localizeDigits(replacesCheque.serial),
              )}
            </AlertDescription>
          </Alert>
        )}
        {replacesCheque && (
          <Field
            label={t("chequesReplaceReason")}
            htmlFor="cheque-replace-reason"
          >
            <Input
              id="cheque-replace-reason"
              maxLength={1000}
              value={replaceReason}
              onChange={(e) => setReplaceReason(e.target.value)}
              placeholder={t("chequesReplaceReasonPlaceholder")}
            />
          </Field>
        )}
        {saveError && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {saveError}
          </p>
        )}
        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
          <Field
            label={t("chequesFormSerial")}
            htmlFor="cheque-serial"
            required
          >
            <Input
              id="cheque-serial"
              dir="ltr"
              maxLength={64}
              value={form.serial}
              onChange={(e) => update({ serial: e.target.value }, "serial")}
            />
            {shown("serial") && (
              <FieldMessage variant="error">{shown("serial")}</FieldMessage>
            )}
          </Field>
          <Field
            label={t("chequesFormBankCode")}
            htmlFor="cheque-bank"
            required
          >
            <Input
              id="cheque-bank"
              dir="ltr"
              maxLength={32}
              value={form.bankCode}
              onChange={(e) => update({ bankCode: e.target.value }, "bankCode")}
            />
            {shown("bankCode") && (
              <FieldMessage variant="error">{shown("bankCode")}</FieldMessage>
            )}
          </Field>
          <Field label={t("chequesFormBranch")} htmlFor="cheque-branch">
            <Input
              id="cheque-branch"
              maxLength={120}
              value={form.branch}
              onChange={(e) => update({ branch: e.target.value })}
            />
          </Field>
          <Field label={t("chequesFormSayadId")} htmlFor="cheque-sayad">
            <Input
              id="cheque-sayad"
              dir="ltr"
              inputMode="numeric"
              maxLength={SAYAD_ID_DIGITS}
              value={form.sayadId}
              onChange={(e) => update({ sayadId: e.target.value }, "sayadId")}
            />
            {shown("sayadId") && (
              <FieldMessage variant="error">{shown("sayadId")}</FieldMessage>
            )}
          </Field>
          <Field label={t("chequesFormDrawer")} htmlFor="cheque-drawer">
            <Select
              value={form.drawerPartyId ?? undefined}
              onValueChange={(value) => update({ drawerPartyId: value })}
            >
              <SelectTrigger id="cheque-drawer">
                <SelectValue placeholder={t("chequesFormDrawer")} />
              </SelectTrigger>
              <SelectContent>
                {parties.parties.map((party) => (
                  <SelectItem key={party.id} value={party.id}>
                    {party.displayName}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field
            label={t("chequesFormDepositAccount")}
            htmlFor="cheque-account"
          >
            <Select
              value={form.depositAccountId ?? undefined}
              onValueChange={(value) => update({ depositAccountId: value })}
            >
              <SelectTrigger id="cheque-account">
                <SelectValue placeholder={t("chequesFormDepositAccount")} />
              </SelectTrigger>
              <SelectContent>
                {(accounts.data ?? []).map((account: MoneyAccount) => (
                  <SelectItem key={account.id} value={account.id}>
                    {account.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
          <Field
            label={t("chequesFormAmount")}
            htmlFor="cheque-amount"
            required
          >
            <AmountInput
              id="cheque-amount"
              mode="digits"
              value={form.amountToman}
              onValueChange={(value) =>
                update({ amountToman: value }, "amount")
              }
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
              aria-required="true"
            />
            {shown("amount") && (
              <FieldMessage variant="error">{shown("amount")}</FieldMessage>
            )}
          </Field>
          <Field
            label={t("chequesFormIssueDate")}
            htmlFor="cheque-issue"
            required
          >
            <div id="cheque-issue">
              <WheelDatePicker
                placeholder={t("chequesFormIssueDate")}
                value={form.issueDate || undefined}
                onValueChange={(value) =>
                  update({ issueDate: value }, "issueDate")
                }
                className="w-full"
              />
            </div>
            {shown("issueDate") && (
              <FieldMessage variant="error">{shown("issueDate")}</FieldMessage>
            )}
          </Field>
          <Field label={t("chequesFormDueDate")} htmlFor="cheque-due" required>
            <div id="cheque-due">
              <WheelDatePicker
                placeholder={t("chequesFormDueDate")}
                value={form.dueDate || undefined}
                onValueChange={(value) => update({ dueDate: value }, "dueDate")}
                className="w-full"
              />
            </div>
            {shown("dueDate") && (
              <FieldMessage variant="error">{shown("dueDate")}</FieldMessage>
            )}
          </Field>
        </div>
        <Field label={t("chequesFieldNote")} htmlFor="cheque-note">
          <Textarea
            id="cheque-note"
            maxLength={2000}
            value={form.note}
            onChange={(e) => update({ note: e.target.value })}
          />
        </Field>
      </form>
    </ResponsiveSheet>
  );
}
