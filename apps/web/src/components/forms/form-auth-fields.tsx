"use client";

import {
  Field,
  FieldMessage,
  Label,
  MsisdnInput,
  OtpInput,
} from "@manovaspace/ui";
import { FormField, FormItem } from "@manovaspace/ui/experimental";
import type { ComponentProps, MutableRefObject, ReactNode, Ref } from "react";
import {
  type Control,
  type FieldPath,
  type FieldValues,
  useController,
} from "react-hook-form";
import { useMessageText } from "./use-message-text";

export type FormMsisdnFieldProps<TValues extends FieldValues> = Omit<
  ComponentProps<typeof MsisdnInput>,
  | "id"
  | "name"
  | "value"
  | "defaultValue"
  | "onChange"
  | "onBlur"
  | "onValueChange"
> & {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  id: string;
  label: string;
  /** Shows the field's own error under the input. Turn it off when the form shows one message. */
  showError?: boolean;
  /** Runs after each change, with the new value. */
  onValueChange?: (value: string) => void;
  /** Classes for the field wrapper. */
  className?: string;
};

/** A labelled Iranian mobile input bound to a react-hook-form field. */
export function FormMsisdnField<TValues extends FieldValues>({
  control,
  name,
  id,
  label,
  showError = true,
  onValueChange,
  className,
  ...inputProps
}: FormMsisdnFieldProps<TValues>) {
  const text = useMessageText();
  const errorId = `${id}-error`;
  return (
    <FormField
      control={control}
      name={name}
      render={({ field, fieldState }) => {
        const error = showError ? fieldState.error : undefined;
        return (
          <FormItem className={className}>
            <Label htmlFor={id}>{label}</Label>
            <MsisdnInput
              {...inputProps}
              id={id}
              ref={field.ref}
              name={field.name}
              value={(field.value ?? "") as string}
              onValueChange={(value) => {
                field.onChange(value);
                onValueChange?.(value);
              }}
              onBlur={field.onBlur}
              aria-invalid={error ? true : undefined}
              aria-describedby={
                error ? errorId : inputProps["aria-describedby"]
              }
            />
            {error && (
              <FieldMessage id={errorId} variant="error">
                {text(error.message ?? "")}
              </FieldMessage>
            )}
          </FormItem>
        );
      }}
    />
  );
}

export type FormOtpFieldProps<TValues extends FieldValues> = Omit<
  ComponentProps<typeof OtpInput>,
  | "id"
  | "name"
  | "value"
  | "defaultValue"
  | "onChange"
  | "onBlur"
  | "onValueChange"
> & {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  id: string;
  label: string;
  hint?: ReactNode;
  /** Hides the OTP input while keeping the field registered and its error visible. */
  showInput?: boolean;
  /** Status message shown below the field when `showInput` is true and there is no error. */
  status?: ReactNode;
  /** Ref merged with react-hook-form's field ref for imperative focus. */
  inputRef?: Ref<HTMLInputElement>;
  /** Shows the field's own error under the input. Turn it off when the form shows one message. */
  showError?: boolean;
  /** Runs after each change, with the new value. */
  onValueChange?: (value: string) => void;
};

function mergeInputRefs(
  primary: Ref<HTMLInputElement>,
  secondary?: Ref<HTMLInputElement>,
) {
  return (node: HTMLInputElement | null) => {
    for (const ref of [primary, secondary]) {
      if (!ref) continue;
      if (typeof ref === "function") ref(node);
      else (ref as MutableRefObject<HTMLInputElement | null>).current = node;
    }
  };
}

/**
 * A labelled one-time code input bound to a react-hook-form field. When
 * `showInput` is false, the input stays hidden while any field or server error
 * still renders.
 */
export function FormOtpField<TValues extends FieldValues>({
  control,
  name,
  id,
  label,
  hint,
  showInput = true,
  status,
  inputRef,
  showError = true,
  onValueChange,
  ...inputProps
}: FormOtpFieldProps<TValues>) {
  const text = useMessageText();
  const errorId = `${id}-error`;
  const { field, fieldState } = useController({ control, name });
  const error = showError ? fieldState.error : undefined;
  if (!showInput && !error) return null;
  return (
    <>
      {showInput && (
        <Field label={label} htmlFor={id} hint={hint}>
          <OtpInput
            {...inputProps}
            id={id}
            ref={mergeInputRefs(field.ref, inputRef)}
            name={field.name}
            value={(field.value ?? "") as string}
            onValueChange={(value) => {
              field.onChange(value);
              onValueChange?.(value);
            }}
            onBlur={field.onBlur}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? errorId : inputProps["aria-describedby"]}
          />
        </Field>
      )}
      {showInput && !error && status}
      {error && (
        <FieldMessage id={errorId} variant="error">
          {text(error.message ?? "")}
        </FieldMessage>
      )}
    </>
  );
}
