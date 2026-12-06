"use client";

import {
  Checkbox,
  Combobox,
  Field,
  SegmentedControl,
  Select,
} from "@manovaspace/ui";
import { FormField } from "@manovaspace/ui/experimental";
import type { ComponentProps, ReactElement, ReactNode } from "react";
import type {
  Control,
  ControllerRenderProps,
  FieldPath,
  FieldValues,
} from "react-hook-form";

const identity = (value: string) => value;

export type FormControlFieldProps<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
> = {
  control: Control<TValues>;
  name: TName;
  label?: ReactNode;
  /** The id of the control. The kit Field labels it through this value. */
  htmlFor?: string;
  /** Shows the required marker on the label. Set the control's own `required` too, where the control has one. */
  required?: boolean;
  hint?: ReactNode;
  /** Returns the one control the kit Field wraps. Pass the field's props to it. */
  children: (field: ControllerRenderProps<TValues, TName>) => ReactElement;
};

/**
 * A kit `Field` around one control, bound to a react-hook-form field. The
 * control is the Field's direct child, so the Field wires its id, label and
 * hint exactly as it does for a control without a form.
 */
export function FormControlField<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
>({
  control,
  name,
  label,
  htmlFor,
  required,
  hint,
  children,
}: FormControlFieldProps<TValues, TName>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <Field label={label} htmlFor={htmlFor} required={required} hint={hint}>
          {children(field)}
        </Field>
      )}
    />
  );
}

export type FormSelectProps<TValues extends FieldValues> = Omit<
  FormControlFieldProps<TValues>,
  "children"
> &
  Pick<ComponentProps<typeof Select>, "disabled"> & {
    /** Maps the stored value to the value the select shows, for example a sentinel for "none". */
    displayValue?: (value: string) => string;
    /** Maps the picked value back to the stored value. */
    fromDisplay?: (next: string) => string;
    /** Runs after the stored value changes, with the stored value. */
    onValueChange?: (value: string) => void;
    children: ReactNode;
  };

/** A kit `Select` bound to a react-hook-form field. The trigger and items stay with the caller. */
export function FormSelect<TValues extends FieldValues>({
  displayValue = identity,
  fromDisplay = identity,
  onValueChange,
  disabled,
  children,
  ...fieldProps
}: FormSelectProps<TValues>) {
  return (
    <FormControlField {...fieldProps}>
      {(field) => (
        <Select
          value={displayValue((field.value ?? "") as string)}
          disabled={disabled}
          onValueChange={(next) => {
            const value = fromDisplay(next);
            field.onChange(value);
            onValueChange?.(value);
          }}
        >
          {children}
        </Select>
      )}
    </FormControlField>
  );
}

export type FormPickerProps<TValues extends FieldValues> = Omit<
  FormControlFieldProps<TValues>,
  "children"
> &
  Omit<ComponentProps<typeof Combobox>, "value" | "onChange"> & {
    /** Maps the stored value to the value the picker shows, for example a sentinel for "none". */
    displayValue?: (value: string) => string;
    /** Maps the picked value back to the stored value. */
    fromDisplay?: (next: string) => string;
  };

/** A kit `Combobox` bound to a react-hook-form field. The other props go to the Combobox. */
export function FormPicker<TValues extends FieldValues>({
  control,
  name,
  label,
  htmlFor,
  required,
  hint,
  displayValue = identity,
  fromDisplay = identity,
  ...pickerProps
}: FormPickerProps<TValues>) {
  return (
    <FormControlField
      control={control}
      name={name}
      label={label}
      htmlFor={htmlFor}
      required={required}
      hint={hint}
    >
      {(field) => (
        <Combobox
          {...pickerProps}
          value={displayValue((field.value ?? "") as string)}
          onChange={(next) => field.onChange(fromDisplay(next))}
        />
      )}
    </FormControlField>
  );
}

export type FormSegmentedControlProps<TValues extends FieldValues> = Omit<
  ComponentProps<typeof SegmentedControl>,
  "value" | "onChange"
> & {
  control: Control<TValues>;
  name: FieldPath<TValues>;
};

/** A kit `SegmentedControl` bound to a react-hook-form field, without a Field wrapper. */
export function FormSegmentedControl<TValues extends FieldValues>({
  control,
  name,
  ...segmentedProps
}: FormSegmentedControlProps<TValues>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <SegmentedControl
          {...segmentedProps}
          value={field.value}
          onChange={(next) => field.onChange(next)}
        />
      )}
    />
  );
}

export type FormCheckboxProps<TValues extends FieldValues> = Omit<
  ComponentProps<typeof Checkbox>,
  "checked" | "onCheckedChange"
> & {
  control: Control<TValues>;
  name: FieldPath<TValues>;
};

/** A kit `Checkbox` bound to a boolean react-hook-form field. */
export function FormCheckbox<TValues extends FieldValues>({
  control,
  name,
  ...checkboxProps
}: FormCheckboxProps<TValues>) {
  return (
    <FormField
      control={control}
      name={name}
      render={({ field }) => (
        <Checkbox
          {...checkboxProps}
          checked={field.value === true}
          onCheckedChange={(checked) => field.onChange(checked === true)}
        />
      )}
    />
  );
}
