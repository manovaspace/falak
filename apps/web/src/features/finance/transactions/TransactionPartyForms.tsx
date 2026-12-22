"use client";

import { Button, Input } from "@manovaspace/ui";
import { useEffect } from "react";
import type { Control, FieldPath, FieldValues } from "react-hook-form";
import { useWatch } from "react-hook-form";
import { FormControlField, FormRootError } from "../../../components/forms";
import { useI18n } from "../../../lib/i18n";
import { useZodForm } from "../../../shared/forms";
import type { FinanceAccountInput } from "../model/finance-accounts";
import type { ProviderInput } from "../model/providers";
import {
  financeAccountDefaults,
  financeAccountFormSchema,
  providerFormDefaults,
  providerFormSchema,
  toFinanceAccountInput,
  toProviderInput,
} from "../model/transaction-party-forms";

function PartyTextField<TValues extends FieldValues>({
  control,
  name,
  id,
  label,
  required,
  ltr,
  inputMode,
}: {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  id: string;
  label: string;
  required?: boolean;
  ltr?: boolean;
  inputMode?: "text" | "numeric" | "tel";
}) {
  return (
    <FormControlField
      control={control}
      name={name}
      label={label}
      htmlFor={id}
      required={required}
    >
      {(field) => (
        <Input
          id={id}
          type="text"
          size="touch"
          ref={field.ref}
          value={field.value ?? ""}
          onChange={field.onChange}
          onBlur={field.onBlur}
          required={required}
          dir={ltr ? "ltr" : undefined}
          inputMode={inputMode}
        />
      )}
    </FormControlField>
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
  buttonClassName,
}: {
  formId: string;
  submitLabel: string;
  disabled: boolean;
  onCancel: () => void;
  buttonClassName?: string;
}) {
  const { t } = useI18n();
  return (
    <>
      <Button
        type="button"
        variant="secondary"
        size="touch"
        className={buttonClassName}
        onClick={onCancel}
      >
        {t("cancel")}
      </Button>
      <Button
        type="submit"
        form={formId}
        size="touch"
        className={buttonClassName}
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
  const { form, submit } = useZodForm(financeAccountFormSchema, {
    defaultValues: financeAccountDefaults(initial),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as FinanceAccountInput;
  const canSave = financeAccountFormSchema.safeParse(values).success;
  useEffect(() => onCanSaveChange?.(canSave), [canSave, onCanSaveChange]);

  const save = submit(async (fields) => {
    form.clearErrors("root");
    try {
      await onSubmit(toFinanceAccountInput(fields));
    } catch {
      form.setError("root", { type: "server", message: "partySaveFailed" });
    }
  });

  return (
    <form
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        if (!canSave || pending) return;
        void save(event);
      }}
      noValidate
      className="flex flex-col gap-3"
    >
      <PartyTextField
        control={form.control}
        name="holderName"
        id={`${idPrefix}-holder`}
        label={t("holderName")}
        required
      />
      <PartyTextField
        control={form.control}
        name="bankName"
        id={`${idPrefix}-bank`}
        label={t("bankName")}
        required
      />
      <PartyTextField
        control={form.control}
        name="accountRef"
        id={`${idPrefix}-ref`}
        label={t("accountRefOptional")}
        ltr
        inputMode="numeric"
      />
      <FormRootError
        control={form.control}
        className="text-xs text-destructive"
      />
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
  const { form, submit } = useZodForm(providerFormSchema, {
    defaultValues: providerFormDefaults(initial),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as ProviderInput;
  const canSave = providerFormSchema.safeParse(values).success;
  useEffect(() => onCanSaveChange?.(canSave), [canSave, onCanSaveChange]);

  const save = submit(async (fields) => {
    form.clearErrors("root");
    try {
      await onSubmit(toProviderInput(fields));
    } catch {
      form.setError("root", { type: "server", message: "partySaveFailed" });
    }
  });

  return (
    <form
      id={formId}
      onSubmit={(event) => {
        event.preventDefault();
        if (!canSave || pending) return;
        void save(event);
      }}
      noValidate
      className="flex flex-col gap-3"
    >
      <PartyTextField
        control={form.control}
        name="name"
        id={`${idPrefix}-name`}
        label={t("providerName")}
        required
      />
      <PartyTextField
        control={form.control}
        name="description"
        id={`${idPrefix}-description`}
        label={t("providerDescription")}
      />
      <PartyTextField
        control={form.control}
        name="phone"
        id={`${idPrefix}-phone`}
        label={t("providerPhone")}
        ltr
        inputMode="tel"
      />
      <FormRootError
        control={form.control}
        className="text-xs text-destructive"
      />
    </form>
  );
}
