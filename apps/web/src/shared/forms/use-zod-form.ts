"use client";

import { type UseAppFormProps, useAppForm } from "@manovaspace/ui";
import type { BaseSyntheticEvent } from "react";
import type {
  FieldErrors,
  FieldPath,
  FieldValues,
  SubmitHandler,
  UseFormReturn,
} from "react-hook-form";
import type { z } from "zod";

export type ZodFormOptions<TValues extends FieldValues> = Omit<
  UseAppFormProps<TValues>,
  "schema" | "resolver" | "shouldFocusError"
>;

export type ZodForm<TValues extends FieldValues> = {
  /** The react-hook-form instance. Pass `form.control` to the field components. */
  form: UseFormReturn<TValues>;
  /**
   * Returns a submit handler. Valid values go to `onValid`. When validation
   * fails, the first invalid field is focused, then `onInvalid` runs, so it
   * can set a form-level message.
   */
  submit: (
    onValid: SubmitHandler<TValues>,
    onInvalid?: (
      errors: FieldErrors<TValues>,
      form: UseFormReturn<TValues>,
    ) => void,
  ) => (event?: BaseSyntheticEvent) => Promise<void>;
};

/**
 * react-hook-form with a zod schema, through the kit's `useAppForm`. The
 * shared defaults: validate on submit, re-validate on change, and focus the
 * first invalid field through `setFocus`, which uses the field's ref, not the
 * DOM name. react-hook-form's own focus is off, so the focus runs once.
 */
export function useZodForm<TValues extends FieldValues>(
  schema: z.ZodType<TValues>,
  options: ZodFormOptions<TValues> = {},
): ZodForm<TValues> {
  const form = useAppForm<TValues>({
    ...options,
    schema,
    shouldFocusError: false,
  });
  const submit: ZodForm<TValues>["submit"] = (onValid, onInvalid) => {
    const handle = form.handleSubmit(onValid, (errors) => {
      const first = Object.keys(errors).find((key) => errors[key]);
      if (first) form.setFocus(first as FieldPath<TValues>);
      onInvalid?.(errors, form);
    });
    return async (event) => {
      await handle(event);
    };
  };
  return { form, submit };
}
