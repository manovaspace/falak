import { useEffect, useMemo } from "react";
import { useWatch } from "react-hook-form";
import { useZodForm } from "../../../shared/forms";
import type { ExpenseCategory } from "../model/categories";
import {
  type ExpenseWizardFormValues,
  type ExpenseWizardValidationContext,
  expenseWizardFormDefaults,
  expenseWizardFormSchema,
} from "../model/expense-wizard-form";

/** The typed fields of the expense form, backed by react-hook-form and zod. */
export function useExpenseWizardFields(
  categories: ExpenseCategory[],
  getValidationContext: () => ExpenseWizardValidationContext,
) {
  const schema = useMemo(
    () => expenseWizardFormSchema(getValidationContext),
    [getValidationContext],
  );
  const { form, submit } = useZodForm(schema, {
    defaultValues: expenseWizardFormDefaults(categories),
    reValidateMode: "onSubmit",
  });
  const values = useWatch({ control: form.control }) as ExpenseWizardFormValues;

  useEffect(() => {
    const firstCategory = categories[0];
    if (!form.getValues("categoryId") && firstCategory) {
      form.setValue("categoryId", firstCategory.id);
    }
  }, [categories, form]);

  return {
    form,
    submit,
    values,
  };
}

export type ExpenseWizardFields = ReturnType<typeof useExpenseWizardFields>;
