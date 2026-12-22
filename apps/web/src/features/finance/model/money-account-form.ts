import { z } from "zod";
import type { FormField } from "../../../lib/form-fields";
import {
  MONEY_ACCOUNT_KINDS,
  type MoneyAccountInput,
  moneyAccountProblem,
} from "./money-accounts";

/** Capability-governed fields on the money account form. */
export const MONEY_ACCOUNT_CAPABILITY_FIELDS = [
  { key: "accountNumber", capability: "parties.card_number" },
  { key: "cardNumber", capability: "parties.card_number" },
  { key: "iban", capability: "parties.iban" },
] as const satisfies readonly FormField[];

/**
 * The money account form rules. A label is required. A site is required for a
 * POS terminal and for a tip box. A holder is required for petty cash and for
 * a personal account. Each issue carries a MessageKey.
 */
export const moneyAccountFormSchema = z
  .object({
    kind: z.enum(MONEY_ACCOUNT_KINDS),
    label: z.string(),
    notes: z.string(),
    /** `""` when there is no site. */
    siteId: z.string(),
    /** `""` when there is no holder. */
    holderPartyId: z.string(),
    bankName: z.string(),
    bankCode: z.string(),
    accountNumber: z.string(),
    cardNumber: z.string(),
    iban: z.string(),
    isTipBox: z.boolean(),
    isPettyCash: z.boolean(),
  })
  .superRefine((values, ctx) => {
    const problem = moneyAccountProblem(values);
    if (problem) {
      ctx.addIssue({
        code: "custom",
        path: [problem.field],
        message: problem.message,
      });
    }
  });

export type MoneyAccountFields = z.infer<typeof moneyAccountFormSchema>;

/**
 * Starting values. Sensitive numbers start empty when the caller cannot read
 * them, so a masked value is never written back.
 */
export function moneyAccountFormDefaults(
  initial: Partial<MoneyAccountInput> | undefined,
  canReadSensitive: boolean,
): MoneyAccountFields {
  return {
    kind: initial?.kind ?? "bank_account",
    label: initial?.label ?? "",
    notes: initial?.notes ?? "",
    siteId: initial?.siteId ?? "",
    holderPartyId: initial?.holderPartyId ?? "",
    isTipBox: Boolean(initial?.isTipBox),
    isPettyCash:
      Boolean(initial?.isPettyCash) || initial?.kind === "petty_cash",
    bankName: initial?.bankName ?? "",
    bankCode: initial?.bankCode ?? "",
    accountNumber: canReadSensitive ? (initial?.accountNumber ?? "") : "",
    cardNumber: canReadSensitive ? (initial?.cardNumber ?? "") : "",
    iban: canReadSensitive ? (initial?.iban ?? "") : "",
  };
}

/** The request values for an account form. The tip box flag is only set for a cash box. */
export function toMoneyAccountInput(
  fields: MoneyAccountFields,
): MoneyAccountInput {
  return {
    kind: fields.kind,
    label: fields.label,
    notes: fields.notes,
    siteId: fields.siteId,
    holderPartyId: fields.holderPartyId,
    bankName: fields.bankName,
    bankCode: fields.bankCode,
    accountNumber: fields.accountNumber,
    cardNumber: fields.cardNumber,
    iban: fields.iban,
    isTipBox: fields.kind === "cash_box" ? fields.isTipBox : false,
    isPettyCash:
      fields.kind === "petty_cash"
        ? true
        : fields.kind === "bank_account" || fields.kind === "cash_box"
          ? fields.isPettyCash
          : false,
  };
}
