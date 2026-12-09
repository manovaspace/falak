"use client";

import { Field, Input } from "@manovaspace/ui";
import type { ReactElement, ReactNode } from "react";
import type {
  Control,
  ControllerRenderProps,
  FieldPath,
  FieldValues,
} from "react-hook-form";
import type { FieldMode } from "../../lib/capabilities";
import { useI18n } from "../../lib/i18n";
import { FormControlField } from "./form-controls";

export type CapabilityFormFieldProps<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
> = {
  mode: FieldMode;
  control: Control<TValues>;
  name: TName;
  label?: ReactNode;
  htmlFor?: string;
  required?: boolean;
  hint?: ReactNode;
  dir?: "ltr" | "rtl";
  /** Display value shown when `mode === "masked"` (typically last-4 masked). */
  maskedValue?: string;
  /** Display value shown when `mode === "readonly"`. */
  readonlyValue?: string;
  /** Hint shown below the field when `mode === "masked"`. */
  maskedHint?: ReactNode;
  /** Hint shown below the field when `mode === "readonly"`. */
  readonlyHint?: ReactNode;
  children: (field: ControllerRenderProps<TValues, TName>) => ReactElement;
};

/**
 * Capability-aware form field wrapper. Renders nothing when `absent`, a
 * non-editable masked input when `masked`, a read-only input when `readonly`,
 * and the normal controlled input when `editable`.
 */
export function CapabilityFormField<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
>({
  mode,
  control,
  name,
  label,
  htmlFor,
  required,
  hint,
  dir,
  maskedValue,
  readonlyValue,
  maskedHint,
  readonlyHint,
  children,
}: CapabilityFormFieldProps<TValues, TName>) {
  const { t } = useI18n();

  if (mode === "absent") {
    return null;
  }

  if (mode === "masked") {
    return (
      <Field
        label={label}
        htmlFor={htmlFor}
        hint={maskedHint ?? t("partySensitiveMaskedHint")}
      >
        <Input
          id={htmlFor}
          type="text"
          size="touch"
          dir="ltr"
          readOnly
          aria-readonly="true"
          value={maskedValue || "—"}
        />
      </Field>
    );
  }

  if (mode === "readonly") {
    return (
      <Field
        label={label}
        htmlFor={htmlFor}
        hint={readonlyHint ?? t("fieldReadOnlyHint")}
      >
        <Input
          id={htmlFor}
          type="text"
          size="touch"
          dir={dir}
          readOnly
          aria-readonly="true"
          value={readonlyValue || "—"}
        />
      </Field>
    );
  }

  return (
    <FormControlField
      control={control}
      name={name}
      label={label}
      htmlFor={htmlFor}
      required={required}
      hint={hint}
    >
      {children}
    </FormControlField>
  );
}
