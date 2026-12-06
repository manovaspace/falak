"use client";

import { Field, FieldMessage, Input, Label } from "@manovaspace/ui";
import { FormField, FormItem } from "@manovaspace/ui/experimental";
import {
  type ComponentProps,
  type ReactElement,
  type ReactNode,
  useEffect,
  useRef,
} from "react";
import {
  type Control,
  type ControllerRenderProps,
  type FieldPath,
  type FieldValues,
  useFormState,
} from "react-hook-form";
import { PasswordField } from "../auth/PasswordField";
import { useMessageText } from "./use-message-text";

/** The form-level message (the `root` error), or undefined when there is none. */
export function useFormRootMessage<TValues extends FieldValues>(
  control: Control<TValues>,
): string | undefined {
  const { errors } = useFormState({ control });
  return errors.root?.message;
}

export type FormTextFieldProps<TValues extends FieldValues> = Omit<
  ComponentProps<typeof Input>,
  "id" | "name" | "value" | "defaultValue" | "onChange" | "onBlur"
> & {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  id: string;
  label: string;
  /** Shows the field's own error under the input. Turn it off when the form shows one message. */
  showError?: boolean;
};

/** A labelled text input bound to a react-hook-form field. */
export function FormTextField<TValues extends FieldValues>({
  control,
  name,
  id,
  label,
  showError = true,
  ...inputProps
}: FormTextFieldProps<TValues>) {
  const text = useMessageText();
  const errorId = `${id}-error`;
  return (
    <FormField
      control={control}
      name={name}
      render={({ field, fieldState }) => {
        const error = showError ? fieldState.error : undefined;
        return (
          <FormItem>
            <Label htmlFor={id}>{label}</Label>
            <Input
              {...inputProps}
              id={id}
              ref={field.ref}
              name={field.name}
              value={field.value ?? ""}
              onChange={field.onChange}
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

export type FormPasswordFieldProps<TValues extends FieldValues> = {
  control: Control<TValues>;
  name: FieldPath<TValues>;
  id: string;
  label: string;
  autoComplete: "current-password" | "new-password";
  enterKeyHint?: "go" | "done" | "next";
  /** Set on the input. A field error sets its own id here instead. */
  "aria-describedby"?: string;
  /** Shows the field's own error under the input. Turn it off when the form shows one message. */
  showError?: boolean;
  /** Runs after each change, with the new value. */
  onValueChange?: (value: string) => void;
  /** Content placed under the input, such as help text. */
  children?: ReactNode;
  /** Classes for the field wrapper. */
  className?: string;
};

/**
 * A react-hook-form password field. The input, label and show/hide toggle come
 * from `PasswordField`; this adds the binding and the field's own error.
 */
export function FormPasswordField<TValues extends FieldValues>({
  control,
  name,
  id,
  label,
  autoComplete,
  enterKeyHint,
  "aria-describedby": describedBy,
  showError = true,
  onValueChange,
  children,
  className,
}: FormPasswordFieldProps<TValues>) {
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
            <PasswordField
              id={id}
              label={label}
              inputRef={field.ref}
              value={field.value ?? ""}
              onValueChange={(value) => {
                field.onChange(value);
                onValueChange?.(value);
              }}
              autoComplete={autoComplete}
              enterKeyHint={enterKeyHint}
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? errorId : describedBy}
            />
            {children}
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

export type FormRootErrorProps<TValues extends FieldValues> = Omit<
  ComponentProps<typeof FieldMessage>,
  "children"
> & {
  control: Control<TValues>;
  /** Moves focus to the message when a new message appears. */
  focusOnShow?: boolean;
};

/** The form-level message, from the `root` error. It renders nothing when there is no message. */
export function FormRootError<TValues extends FieldValues>({
  control,
  focusOnShow = false,
  ...props
}: FormRootErrorProps<TValues>) {
  const message = useFormRootMessage(control);
  const text = useMessageText();
  const ref = useRef<HTMLParagraphElement>(null);
  useEffect(() => {
    if (focusOnShow && message) ref.current?.focus();
  }, [focusOnShow, message]);
  if (!message) return null;
  return (
    <FieldMessage
      ref={ref}
      variant="error"
      role="alert"
      tabIndex={focusOnShow ? -1 : undefined}
      {...props}
    >
      {text(message)}
    </FieldMessage>
  );
}

export type FormKitFieldProps<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
> = {
  control: Control<TValues>;
  name: TName;
  label?: ReactNode;
  htmlFor?: string;
  required?: boolean;
  hint?: ReactNode;
  children: (field: ControllerRenderProps<TValues, TName>) => ReactElement;
};

/**
 * A kit `Field` bound to a react-hook-form field that surfaces its localized
 * validation or server error through `Field.error`.
 */
export function FormKitField<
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
}: FormKitFieldProps<TValues, TName>) {
  const text = useMessageText();
  return (
    <FormField
      control={control}
      name={name}
      render={({ field, fieldState }) => (
        <Field
          label={label}
          htmlFor={htmlFor}
          required={required}
          hint={hint}
          error={
            fieldState.error?.message
              ? text(fieldState.error.message)
              : undefined
          }
        >
          {children(field)}
        </Field>
      )}
    />
  );
}

export type FormValidatedFieldProps<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
> = FormKitFieldProps<TValues, TName> & {
  /**
   * Live validation message or `MessageKey` shown before submit; falls back to
   * the field's react-hook-form submit or server error.
   */
  error?: string;
};

/**
 * A kit `Field` bound to a react-hook-form field that surfaces a live
 * validation error when provided, or the field's submit/server error.
 */
export function FormValidatedField<
  TValues extends FieldValues,
  TName extends FieldPath<TValues> = FieldPath<TValues>,
>({
  control,
  name,
  label,
  htmlFor,
  required,
  hint,
  error,
  children,
}: FormValidatedFieldProps<TValues, TName>) {
  const text = useMessageText();
  return (
    <FormField
      control={control}
      name={name}
      render={({ field, fieldState }) => {
        const message = error ?? fieldState.error?.message;
        return (
          <Field
            label={label}
            htmlFor={htmlFor}
            required={required}
            hint={hint}
            error={message ? text(message) : undefined}
          >
            {children(field)}
          </Field>
        );
      }}
    />
  );
}
