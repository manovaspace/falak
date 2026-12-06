import { z } from "zod";
import type { MessageKey } from "../../../lib/i18n";
import type { FinanceAccountInput } from "./finance-accounts";
import type { ProviderInput } from "./providers";

/** Validation schema for the finance account form. Holder and bank names are required. */
export const financeAccountFormSchema = z
  .object({
    holderName: z.string(),
    bankName: z.string(),
    accountRef: z.string(),
  })
  .superRefine((values, ctx) => {
    if (!values.holderName.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["holderName"],
        message: "holderName" satisfies MessageKey,
      });
    }
    if (!values.bankName.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["bankName"],
        message: "bankName" satisfies MessageKey,
      });
    }
  });

export function financeAccountDefaults(
  initial?: FinanceAccountInput,
): FinanceAccountInput {
  return {
    holderName: initial?.holderName ?? "",
    bankName: initial?.bankName ?? "",
    accountRef: initial?.accountRef ?? "",
  };
}

export function toFinanceAccountInput(
  fields: FinanceAccountInput,
): FinanceAccountInput {
  return {
    holderName: fields.holderName,
    bankName: fields.bankName,
    accountRef: fields.accountRef,
  };
}

/** Validation schema for the provider form. Provider name is required. */
export const providerFormSchema = z
  .object({
    name: z.string(),
    description: z.string(),
    phone: z.string(),
  })
  .superRefine((values, ctx) => {
    if (!values.name.trim()) {
      ctx.addIssue({
        code: "custom",
        path: ["name"],
        message: "providerName" satisfies MessageKey,
      });
    }
  });

export function providerFormDefaults(initial?: ProviderInput): ProviderInput {
  return {
    name: initial?.name ?? "",
    description: initial?.description ?? "",
    phone: initial?.phone ?? "",
  };
}

export function toProviderInput(fields: ProviderInput): ProviderInput {
  return {
    name: fields.name,
    description: fields.description,
    phone: fields.phone,
  };
}
