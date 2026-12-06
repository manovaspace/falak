import type { InvitePreview } from "@falak/core/api/generated";
import type { MessageKey } from "./i18n";
import type { PhoneCodeFailure, PreviewFailure } from "./invite-acceptance";

/** The DOM id of the one error message the invitation page shows. */
export const ERROR_ID = "invite-error";

export type InviteState =
  | { kind: "idle" }
  | { kind: "loading"; token: string }
  | { kind: "failed"; token: string; reason: PreviewFailure }
  | {
      kind: "ready";
      token: string;
      preview: InvitePreview;
      /** Set when the page is on another organization's tenant host. */
      otherHost: string | null;
    };

export type FieldName = "identifier" | "password" | "name" | "code" | "form";
export type FieldError = { field: FieldName; key: MessageKey };

/** Seconds a person waits before a new phone code may be requested. */
export const PHONE_CODE_RESEND_SECONDS = 60;
/** Digits in a phone invitation's one-time code. */
export const PHONE_CODE_LENGTH = 6;

export function previewFailureKey(reason: PreviewFailure): MessageKey {
  if (reason === "rate-limited") return "inviteRateLimited";
  if (reason === "invalid") return "inviteInvalid";
  return "inviteUnavailable";
}

export function phoneCodeFailureKey(reason: PhoneCodeFailure): MessageKey {
  if (reason === "rate-limited") return "inviteCodeRateLimited";
  if (reason === "invalid") return "inviteInvalid";
  return "inviteCodeUnavailable";
}

/** The error id to reference from a field, or undefined when the error is elsewhere. */
export function fieldErrorId(
  fieldError: FieldError | null,
  field: FieldName,
): string | undefined {
  return fieldError?.field === field ? ERROR_ID : undefined;
}
