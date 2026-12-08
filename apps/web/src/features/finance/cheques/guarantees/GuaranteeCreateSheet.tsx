"use client";

import type {
  ChequeDirection,
  GuaranteeReason,
} from "@falak/core/api/generated";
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
import {
  PickerTrigger,
  Textarea,
  WheelDatePicker,
} from "@manovaspace/ui/experimental";
import { useState } from "react";
import ResponsiveSheet from "../../../../components/Sheet";
import { EntityPickerSheet } from "../../../../components/wizards/EntityPicker";
import { useI18n } from "../../../../lib/i18n";
import { useMoneyAccounts } from "../../api/money-accounts";
import { usePartyOptions } from "../../api/parties";
import { useCreateGuarantee } from "./api/guarantees";
import {
  buildGuaranteeCreateBody,
  EMPTY_GUARANTEE_FORM,
  type GuaranteeForm,
  type GuaranteeFormErrors,
  guaranteeReasonLabelKey,
  validateGuaranteeForm,
} from "./model/guarantee-helpers";

type ErrorField = keyof GuaranteeFormErrors;

export type GuaranteeCreateSheetProps = {
  open: boolean;
  onClose: () => void;
  onCreated: (id: string) => void;
};

/** Full sheet for recording a guarantee cheque (no default direction). */
export function GuaranteeCreateSheet({
  open,
  onClose,
  onCreated,
}: GuaranteeCreateSheetProps) {
  const { locale, t, localizeDigits } = useI18n();
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const pickerLocale = locale === "fa" ? "fa" : undefined;

  const [form, setForm] = useState<GuaranteeForm>(EMPTY_GUARANTEE_FORM);
  const [attempted, setAttempted] = useState(false);
  const [dirty, setDirty] = useState<Partial<Record<ErrorField, boolean>>>({});
  const [saveError, setSaveError] = useState<string | null>(null);
  const [partyPickerOpen, setPartyPickerOpen] = useState(false);
  const [partyQuery, setPartyQuery] = useState("");

  const create = useCreateGuarantee();
  const parties = usePartyOptions({ enabled: open });
  const accounts = useMoneyAccounts({ enabled: open });
  const errors = validateGuaranteeForm(form);

  if (!open) return null;

  const update = (patch: Partial<GuaranteeForm>, touched?: ErrorField) => {
    setForm((prev) => ({ ...prev, ...patch }));
    if (touched) setDirty((prev) => ({ ...prev, [touched]: true }));
    setSaveError(null);
  };

  const shown = (field: ErrorField) => {
    const key = errors[field];
    return key && (attempted || dirty[field]) ? t(key) : null;
  };

  const selectedParty = parties.parties.find((p) => p.id === form.partyId);

  function submit() {
    setAttempted(true);
    if (Object.keys(errors).length > 0 || create.isPending) return;
    create.mutate(buildGuaranteeCreateBody(form), {
      onSuccess: (created) => {
        setForm(EMPTY_GUARANTEE_FORM);
        setAttempted(false);
        setDirty({});
        onCreated(created.id);
      },
      onError: () => {
        setSaveError(t("guaranteesSaveFailed"));
      },
    });
  }

  return (
    <ResponsiveSheet
      variant="full"
      open={open}
      title={t("guaranteesNew")}
      onClose={onClose}
      footer={
        <>
          <Button
            type="button"
            variant="outline"
            size="touch"
            disabled={create.isPending}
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
            {t("guaranteesSubmit")}
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        <Alert>
          <AlertDescription>{t("guaranteesNotPayment")}</AlertDescription>
        </Alert>

        {saveError && (
          <Alert variant="destructive">
            <AlertDescription>{saveError}</AlertDescription>
          </Alert>
        )}

        <div className="grid grid-cols-1 gap-3.5 sm:grid-cols-2">
          <Field label={t("guaranteesDirection")} required>
            <Select
              value={form.direction}
              onValueChange={(v) =>
                update({ direction: v as ChequeDirection }, "direction")
              }
            >
              <SelectTrigger>
                <SelectValue
                  placeholder={t("guaranteesDirectionPlaceholder")}
                />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="received">
                  {t("guaranteesDirectionReceived")}
                </SelectItem>
                <SelectItem value="issued">
                  {t("guaranteesDirectionIssued")}
                </SelectItem>
              </SelectContent>
            </Select>
            {shown("direction") && (
              <FieldMessage variant="error">{shown("direction")}</FieldMessage>
            )}
          </Field>

          <Field label={t("guaranteesReason")} required>
            <Select
              value={form.reason}
              onValueChange={(v) =>
                update({ reason: v as GuaranteeReason }, "reason")
              }
            >
              <SelectTrigger>
                <SelectValue placeholder={t("guaranteesReasonPlaceholder")} />
              </SelectTrigger>
              <SelectContent>
                {(["rent_deposit", "employment", "contract"] as const).map(
                  (r) => (
                    <SelectItem key={r} value={r}>
                      {t(guaranteeReasonLabelKey(r))}
                    </SelectItem>
                  ),
                )}
              </SelectContent>
            </Select>
            {shown("reason") && (
              <FieldMessage variant="error">{shown("reason")}</FieldMessage>
            )}
          </Field>

          <Field label={t("guaranteesParty")} required>
            <PickerTrigger
              size="touch"
              label={selectedParty?.displayName}
              placeholder={t("guaranteesPartyPlaceholder")}
              changeLabel={t("change")}
              onClick={() => {
                setPartyQuery("");
                setPartyPickerOpen(true);
              }}
            />
            {shown("partyId") && (
              <FieldMessage variant="error">{shown("partyId")}</FieldMessage>
            )}
          </Field>

          <Field label={t("guaranteesExpectedReturn")} required>
            <WheelDatePicker
              value={form.expectedReturnOn}
              onValueChange={(next) =>
                update({ expectedReturnOn: next ?? "" }, "expectedReturnOn")
              }
              locale={pickerLocale}
              size="touch"
              className="w-full"
            />
            {shown("expectedReturnOn") && (
              <FieldMessage variant="error">
                {shown("expectedReturnOn")}
              </FieldMessage>
            )}
          </Field>

          <Field
            label={t("guaranteesAmount")}
            htmlFor="guarantee-amount"
            required
          >
            <AmountInput
              id="guarantee-amount"
              mode="digits"
              value={form.amountToman}
              onValueChange={(next) =>
                update({ amountToman: next }, "amountToman")
              }
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
            />
            {shown("amountToman") && (
              <FieldMessage variant="error">
                {shown("amountToman")}
              </FieldMessage>
            )}
          </Field>

          <Field
            label={t("guaranteesSerial")}
            htmlFor="guarantee-serial"
            required
          >
            <Input
              id="guarantee-serial"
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
            label={t("guaranteesBankCode")}
            htmlFor="guarantee-bank"
            required
          >
            <Input
              id="guarantee-bank"
              dir="ltr"
              maxLength={32}
              value={form.bankCode}
              onChange={(e) => update({ bankCode: e.target.value }, "bankCode")}
            />
            {shown("bankCode") && (
              <FieldMessage variant="error">{shown("bankCode")}</FieldMessage>
            )}
          </Field>

          <Field label={t("guaranteesBranch")} htmlFor="guarantee-branch">
            <Input
              id="guarantee-branch"
              maxLength={120}
              value={form.branch}
              onChange={(e) => update({ branch: e.target.value })}
            />
          </Field>

          <Field label={t("guaranteesSayadId")} htmlFor="guarantee-sayad">
            <Input
              id="guarantee-sayad"
              dir="ltr"
              inputMode="numeric"
              maxLength={16}
              value={form.sayadId}
              onChange={(e) => update({ sayadId: e.target.value }, "sayadId")}
            />
            {shown("sayadId") && (
              <FieldMessage variant="error">{shown("sayadId")}</FieldMessage>
            )}
          </Field>

          <Field label={t("guaranteesIssueDate")}>
            <WheelDatePicker
              value={form.issueDate}
              onValueChange={(next) =>
                update({ issueDate: next ?? "" }, "dueDate")
              }
              locale={pickerLocale}
              size="touch"
              className="w-full"
            />
          </Field>

          <Field label={t("guaranteesDueDate")}>
            <WheelDatePicker
              value={form.dueDate}
              onValueChange={(next) =>
                update({ dueDate: next ?? "" }, "dueDate")
              }
              locale={pickerLocale}
              size="touch"
              className="w-full"
            />
            {shown("dueDate") && (
              <FieldMessage variant="error">{shown("dueDate")}</FieldMessage>
            )}
          </Field>

          <Field label={t("guaranteesAccount")}>
            <Select
              value={form.moneyAccountId || "__none__"}
              onValueChange={(v) =>
                update({ moneyAccountId: v === "__none__" ? "" : v })
              }
            >
              <SelectTrigger>
                <SelectValue placeholder="—" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="__none__">—</SelectItem>
                {(accounts.data ?? []).map((acc) => (
                  <SelectItem key={acc.id} value={acc.id}>
                    {acc.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </Field>
        </div>

        <Field label={t("guaranteesNote")} htmlFor="guarantee-note">
          <Textarea
            id="guarantee-note"
            rows={2}
            maxLength={2000}
            value={form.note}
            onChange={(e) => update({ note: e.target.value })}
          />
        </Field>
      </div>

      <EntityPickerSheet
        open={partyPickerOpen}
        onClose={() => setPartyPickerOpen(false)}
        title={t("guaranteesParty")}
        searchPlaceholder={t("guaranteesSearchParties")}
        query={partyQuery}
        onQueryChange={setPartyQuery}
        options={parties.parties
          .filter((p) => {
            const q = partyQuery.trim().toLowerCase();
            return !q || p.displayName.toLowerCase().includes(q);
          })
          .map((p) => ({ id: p.id, label: p.displayName }))}
        selectedId={form.partyId || null}
        onSelect={(id) => {
          update({ partyId: id ?? "" }, "partyId");
          setPartyPickerOpen(false);
        }}
        isLoading={parties.isPending}
        isError={parties.isError}
        onRetry={() => void parties.refetch()}
      />
    </ResponsiveSheet>
  );
}
