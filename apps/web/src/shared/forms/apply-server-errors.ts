import { OpsApiError } from "@falak/core";
import type { FieldPath, FieldValues, UseFormReturn } from "react-hook-form";
import type { MessageKey } from "../../lib/i18n";
import { type ErrorCopy, errorCopyKey } from "../errors";

/**
 * A field the API can refuse. The API sends the detail key on
 * `OpsApiError.details`; the value of that key is never shown, only its
 * presence counts. The message is a MessageKey for the field's copy.
 */
export type ServerFieldMap<TValues extends FieldValues> = Readonly<
  Record<string, { name: FieldPath<TValues>; message: MessageKey }>
>;

export type ApplyServerErrorsOptions<TValues extends FieldValues> = Pick<
  ErrorCopy<MessageKey>,
  "codes" | "status" | "fallback"
> & {
  /** Detail keys mapped to form fields. A detail key the map does not name is ignored. */
  fields?: ServerFieldMap<TValues>;
};

/**
 * Puts a failed request on the form. Each mapped detail key present on the
 * error sets that field's error. The form-level message is always set on
 * `root`, from `errorCopyKey`, so the English API text is never shown. Returns
 * the root message key.
 */
export function applyServerErrors<TValues extends FieldValues>(
  form: Pick<UseFormReturn<TValues>, "setError">,
  error: unknown,
  options: ApplyServerErrorsOptions<TValues>,
): MessageKey {
  const details = error instanceof OpsApiError ? error.details : undefined;
  if (details && options.fields) {
    for (const [detailKey, target] of Object.entries(options.fields)) {
      if (!Object.hasOwn(details, detailKey)) continue;
      form.setError(target.name, { type: "server", message: target.message });
    }
  }
  const root = errorCopyKey<MessageKey>(error, {
    codes: options.codes,
    status: options.status,
    fallback: options.fallback,
  });
  form.setError("root", { type: "server", message: root });
  return root;
}
