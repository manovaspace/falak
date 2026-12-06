import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import { checkNewPassword } from "../../../lib/invite-acceptance";

/** Field names of the password sheet. The current field exists only when the account has a password. */
export const PASSWORD_FORM_FIELDS = {
  current: "currentPassword",
  next: "newPassword",
} as const;

const REQUIRED: MessageKey = "invitePasswordRequired";
const TOO_SHORT: MessageKey = "invitePasswordShort";

/**
 * Rules of the password sheet. The current password is checked first, and only
 * when the account already has one. The new password follows the invite rules:
 * blank is "required", fewer than the minimum characters is "too short". Each
 * issue carries a MessageKey, never display text.
 */
export function passwordFormSchema(hasPassword: boolean) {
  return z
    .object({
      [PASSWORD_FORM_FIELDS.current]: z.string(),
      [PASSWORD_FORM_FIELDS.next]: z.string(),
    })
    .superRefine((values, ctx) => {
      if (hasPassword && values[PASSWORD_FORM_FIELDS.current].length === 0) {
        ctx.addIssue({
          code: "custom",
          path: [PASSWORD_FORM_FIELDS.current],
          message: REQUIRED,
        });
        return;
      }
      const problem = checkNewPassword(values[PASSWORD_FORM_FIELDS.next]);
      if (problem === null) return;
      ctx.addIssue({
        code: "custom",
        path: [PASSWORD_FORM_FIELDS.next],
        message: problem === "required" ? REQUIRED : TOO_SHORT,
      });
    });
}
