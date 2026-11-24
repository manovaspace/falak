"use client";

import { Button, Input } from "@manovaspace/ui";
import { type FormEvent, useEffect, useState } from "react";
import type { FinanceAccountInput } from "../../lib/data/finance-accounts";
import type { ProviderInput } from "../../lib/data/providers";
import { useI18n } from "../../lib/i18n";

const INPUT_CLASS =
  "w-full min-h-11 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary transition-all";

function PartyTextField({
  id,
  label,
  value,
  onChange,
  required,
  ltr,
  inputMode,
}: {
  id: string;
  label: string;
  value: string;
  onChange: (value: string) => void;
  required?: boolean;
  ltr?: boolean;
  inputMode?: "text" | "numeric" | "tel";
}) {
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-xs font-semibold text-foreground">
        <span>{label}</span>
        {required && <span className="text-destructive ms-1">*</span>}
      </label>
      <Input
        id={id}
        type="text"
        value={value}
        onChange={(event) => onChange(event.target.value)}
        required={required}
        dir={ltr ? "ltr" : undefined}
        inputMode={inputMode}
        className={INPUT_CLASS}
      />
    </div>
  );
}

/**
 * Footer buttons for a party form: secondary cancel first, primary save last.
 * The save button submits the form by id, so the buttons can sit outside it
 * (in a sheet footer) or below it (in the wizard). The caller decides when
 * save is disabled: not savable (see `onCanSaveChange`) or a save in flight.
 */
export function PartyFormFooter({
  formId,
  submitLabel,
  disabled,
  onCancel,
}: {
  formId: string;
  submitLabel: string;
  disabled: boolean;
  onCancel: () => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <Button
        type="button"
        variant="secondary"
        className="min-h-11 text-xs px-4"
        onClick={onCancel}
      >
        {t("cancel")}
      </Button>
      <Button
        type="submit"
        form={formId}
        className="min-h-11 text-xs px-4"
        disabled={disabled}
      >
        {submitLabel}
      </Button>
    </>
  );
}

export type PartyFormProps<T> = {
  /** Id of the <form>; the footer's save button targets it. */
  formId: string;
  /** Prefix for the field ids, so two forms on one screen do not clash. */
  idPrefix: string;
  /** Starting values; read once when the form mounts. */
  initial?: T;
  /** The save is in flight; the caller owns the mutation. */
  pending: boolean;
  /** Rejecting shows the save-failed message and keeps the typed values. */
  onSubmit: (input: T) => Promise<void>;
  /**
   * Reports whether the required fields are filled after trimming; the
   * caller passes it to PartyFormFooter's `disabled`.
   */
  onCanSaveChange?: (canSave: boolean) => void;
};

/** Finance account fields: holder and bank are required; the number is optional. */
export function FinanceAccountForm({
  formId,
  idPrefix,
  initial,
  pending,
  onSubmit,
  onCanSaveChange,
}: PartyFormProps<FinanceAccountInput>) {
  const { t } = useI18n();
  const [holderName, setHolderName] = useState(initial?.holderName ?? "");
  const [bankName, setBankName] = useState(initial?.bankName ?? "");
  const [accountRef, setAccountRef] = useState(initial?.accountRef ?? "");
  const [failed, setFailed] = useState(false);
  const canSave = Boolean(holderName.trim() && bankName.trim());
  useEffect(() => onCanSaveChange?.(canSave), [canSave, onCanSaveChange]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || pending) return;
    setFailed(false);
    try {
      await onSubmit({ holderName, bankName, accountRef });
    } catch {
      setFailed(true);
    }
  };

  return (
    <form id={formId} onSubmit={submit} className="flex flex-col gap-3">
      <PartyTextField
        id={`${idPrefix}-holder`}
        label={t("holderName")}
        value={holderName}
        onChange={setHolderName}
        required
      />
      <PartyTextField
        id={`${idPrefix}-bank`}
        label={t("bankName")}
        value={bankName}
        onChange={setBankName}
        required
      />
      <PartyTextField
        id={`${idPrefix}-ref`}
        label={t("accountRefOptional")}
        value={accountRef}
        onChange={setAccountRef}
        ltr
        inputMode="numeric"
      />
      {failed && (
        <p role="alert" className="text-xs text-destructive">
          {t("partySaveFailed")}
        </p>
      )}
    </form>
  );
}

/** Provider fields: the name is required; description and phone are optional. */
export function ProviderForm({
  formId,
  idPrefix,
  initial,
  pending,
  onSubmit,
  onCanSaveChange,
}: PartyFormProps<ProviderInput>) {
  const { t } = useI18n();
  const [name, setName] = useState(initial?.name ?? "");
  const [description, setDescription] = useState(initial?.description ?? "");
  const [phone, setPhone] = useState(initial?.phone ?? "");
  const [failed, setFailed] = useState(false);
  const canSave = Boolean(name.trim());
  useEffect(() => onCanSaveChange?.(canSave), [canSave, onCanSaveChange]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSave || pending) return;
    setFailed(false);
    try {
      await onSubmit({ name, description, phone });
    } catch {
      setFailed(true);
    }
  };

  return (
    <form id={formId} onSubmit={submit} className="flex flex-col gap-3">
      <PartyTextField
        id={`${idPrefix}-name`}
        label={t("providerName")}
        value={name}
        onChange={setName}
        required
      />
      <PartyTextField
        id={`${idPrefix}-description`}
        label={t("providerDescription")}
        value={description}
        onChange={setDescription}
      />
      <PartyTextField
        id={`${idPrefix}-phone`}
        label={t("providerPhone")}
        value={phone}
        onChange={setPhone}
        ltr
        inputMode="tel"
      />
      {failed && (
        <p role="alert" className="text-xs text-destructive">
          {t("partySaveFailed")}
        </p>
      )}
    </form>
  );
}
