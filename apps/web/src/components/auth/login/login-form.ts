import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import type { Failure } from "../../../lib/login-failure";
import {
  type LoginMethod,
  normalizeAccountIdentifier,
} from "../../../lib/login-method";
import { toE164IranMobile } from "../../../lib/phone";

/** Field names of the sign-in form. */
export const LOGIN_FORM_FIELDS = {
  identifier: "identifier",
  password: "password",
} as const;

export type LoginFormValues = {
  identifier: string;
  password: string;
};

export const LOGIN_FORM_DEFAULTS: LoginFormValues = {
  identifier: "",
  password: "",
};

const FAILURE_MESSAGE_KEYS: Record<Failure, MessageKey> = {
  "invalid-phone": "invalidPhone",
  "invalid-identifier": "invalidIdentifier",
  "no-org": "loginNoOrganization",
  unavailable: "loginUnavailable",
  invalid: "invalidLogin",
};

/** Maps a sign-in failure code to its localized copy key. */
export function failureMessageKey(failure: Failure): MessageKey {
  return FAILURE_MESSAGE_KEYS[failure];
}

/**
 * Rules of the sign-in form for the selected method. The identifier is checked
 * first (Iranian mobile in `mobile` mode; username, email or mobile in
 * `account` mode), then a non-empty password. Issues carry MessageKeys only.
 */
export function loginFormSchema(method: LoginMethod) {
  return z
    .object({
      [LOGIN_FORM_FIELDS.identifier]: z.string(),
      [LOGIN_FORM_FIELDS.password]: z.string(),
    })
    .superRefine((values, ctx) => {
      const normalized =
        method === "mobile"
          ? toE164IranMobile(values[LOGIN_FORM_FIELDS.identifier])
          : normalizeAccountIdentifier(values[LOGIN_FORM_FIELDS.identifier]);
      if (!normalized) {
        ctx.addIssue({
          code: "custom",
          path: [LOGIN_FORM_FIELDS.identifier],
          message: (method === "mobile"
            ? "invalidPhone"
            : "invalidIdentifier") satisfies MessageKey,
        });
        return;
      }
      if (values[LOGIN_FORM_FIELDS.password].length === 0) {
        ctx.addIssue({
          code: "custom",
          path: [LOGIN_FORM_FIELDS.password],
          message: "invitePasswordRequired" satisfies MessageKey,
        });
      }
    });
}
