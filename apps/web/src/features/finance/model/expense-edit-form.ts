import { z } from "zod";
import {
  type ExpenseEditForm,
  entryEditErrors,
} from "../../../lib/expense-edit";
import type { Expense, ExpenseCategory } from "../../../lib/store";

/**
 * Zod schema for `ExpenseEditView`, delegating field-level rules to
 * `entryEditErrors` so every validation issue carries its existing `MessageKey`.
 */
export function expenseEditFormSchema(
  expense: Expense,
  selectedCategory: ExpenseCategory | undefined,
): z.ZodType<ExpenseEditForm> {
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
      const errors = entryEditErrors(expense, values, selectedCategory);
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
