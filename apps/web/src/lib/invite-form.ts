import { z } from "zod";
import type { MessageKey } from "./i18n";
import { checkDisplayName, checkNewPassword } from "./invite-acceptance";
import { PHONE_CODE_LENGTH } from "./invite-page";
import { normalizeAccountIdentifier } from "./login-method";
import { toE164IranMobile } from "./phone";

export type InviteSignInChannel = "phone" | "email";

export type InviteSignInFields = {
  identifier: string;
  password: string;
};

export function inviteSignInDefaults(): InviteSignInFields {
  return {
    identifier: "",
    password: "",
  };
}

/**
 * Normalizes the invite sign-in identifier for the invitation's channel, or
 * returns null when it is blank or invalid.
 */
export function toInviteSignInIdentifier(
  raw: string,
  channel: InviteSignInChannel,
): string | null {
  return channel === "phone"
    ? toE164IranMobile(raw)
    : normalizeAccountIdentifier(raw);
}

/**
 * Validation rules for accepting an invitation with an existing account.
 * Checks the channel-appropriate identifier first, then the password, and
 * reports one MessageKey at a time so focus lands on the first invalid field.
 */
export function inviteSignInSchema(channel: InviteSignInChannel) {
  return z
    .object({
      identifier: z.string(),
      password: z.string(),
    })
    .superRefine((values, ctx) => {
      if (!toInviteSignInIdentifier(values.identifier, channel)) {
        ctx.addIssue({
          code: "custom",
          path: ["identifier"],
          message: (channel === "phone"
            ? "invalidPhone"
            : "invalidIdentifier") satisfies MessageKey,
        });
        return;
      }
      if (values.password.length === 0) {
        ctx.addIssue({
          code: "custom",
          path: ["password"],
          message: "invitePasswordRequired" satisfies MessageKey,
        });
      }
    });
}

export type InviteCreateFields = {
  name: string;
  password: string;
  phoneCode: string;
};

export function inviteCreateDefaults(): InviteCreateFields {
  return {
    name: "",
    password: "",
    phoneCode: "",
  };
}

/**
 * Validation rules for creating an account to accept an invitation. For phone
 * invitations (`isPhone = true`), the 6-digit verification code is checked
 * first, then display name, then new password. Each issue carries a MessageKey.
 */
export function inviteCreateSchema(isPhone: boolean) {
  return z
    .object({
      name: z.string(),
      password: z.string(),
      phoneCode: z.string(),
    })
    .superRefine((values, ctx) => {
      if (isPhone && values.phoneCode.length !== PHONE_CODE_LENGTH) {
        ctx.addIssue({
          code: "custom",
          path: ["phoneCode"],
          message: "inviteCodeRequired" satisfies MessageKey,
        });
        return;
      }
      const nameProblem = checkDisplayName(values.name);
      if (nameProblem) {
        ctx.addIssue({
          code: "custom",
          path: ["name"],
          message: (nameProblem === "required"
            ? "inviteNameRequired"
            : "inviteNameTooLong") satisfies MessageKey,
        });
        return;
      }
      const passwordProblem = checkNewPassword(values.password);
      if (passwordProblem) {
        ctx.addIssue({
          code: "custom",
          path: ["password"],
          message: (passwordProblem === "required"
            ? "invitePasswordRequired"
            : "invitePasswordShort") satisfies MessageKey,
        });
      }
    });
}

export const inviteEmailCreateSchema = inviteCreateSchema(false);
export const invitePhoneAcceptSchema = inviteCreateSchema(true);

export const inviteAcceptSchema = z.object({});
export type InviteAcceptFields = z.infer<typeof inviteAcceptSchema>;
