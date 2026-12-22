import { z } from "zod";
import type { Transaction, TransactionCategory } from "../../../lib/store";
import {
  entryEditErrors,
  type TransactionEditForm,
} from "../../../lib/transaction-edit";

/**
 * Zod schema for `TransactionEditView`, delegating field-level rules to
 * `entryEditErrors` so every validation issue carries its existing `MessageKey`.
 */
export function transactionEditFormSchema(
  transaction: Transaction,
  selectedCategory: TransactionCategory | undefined,
): z.ZodType<TransactionEditForm> {
  return z
    .object({
      title: z.string(),
      amount: z.string(),
      categoryId: z.string(),
      purchaseAt: z.string(),
      dueOn: z.string(),
      accountId: z.string(),
      providerId: z.string(),
      siteId: z.string(),
      notes: z.string(),
      personPartyId: z.string().optional(),
      periodFrom: z.string().optional(),
      periodTo: z.string().optional(),
      toMoneyAccountId: z.string().optional(),
    })
    .superRefine((values, ctx) => {
      const errors = entryEditErrors(transaction, values, selectedCategory);
      for (const [key, message] of Object.entries(errors)) {
        if (!message) continue;
        ctx.addIssue({
          code: "custom",
          path: [key],
          message,
        });
      }
    });
}
