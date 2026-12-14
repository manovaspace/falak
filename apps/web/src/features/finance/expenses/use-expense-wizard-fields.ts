import type { MoneyAccountKind } from "@falak/core/api/generated";
import { useCallback, useEffect, useMemo, useRef } from "react";
import { useWatch } from "react-hook-form";
import { useZodForm } from "../../../shared/forms";
import type { ExpenseCategory } from "../model/categories";
import {
  defaultPaymentMethodForAccountKind,
  type ExpenseWizardFormValues,
  type ExpenseWizardValidationContext,
  expenseWizardFormDefaults,
  expenseWizardFormSchema,
  type WizardPaymentMethod,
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
  const paymentMethodManualRef = useRef(false);
  const paidAtManualRef = useRef(false);
  const siteManualRef = useRef(false);

  const selectPaymentMethod = useCallback(
    (method: WizardPaymentMethod) => {
      paymentMethodManualRef.current = true;
      form.setValue("paymentMethod", method);
    },
    [form],
  );

  const selectAccount = useCallback(
    (accountId: string, accountKind?: MoneyAccountKind | string | null) => {
      form.setValue("accountId", accountId);
      if (accountId && !paymentMethodManualRef.current) {
        form.setValue(
          "paymentMethod",
          defaultPaymentMethodForAccountKind(accountKind),
        );
      }
    },
    [form],
  );

  const setPaidAt = useCallback(
    (iso: string) => {
      paidAtManualRef.current = true;
      form.setValue("paidAt", iso);
    },
    [form],
  );

  const setPurchaseAt = useCallback(
    (iso: string) => {
      form.setValue("purchaseAt", iso);
      if (!paidAtManualRef.current) {
        form.setValue("paidAt", iso);
      }
    },
    [form],
  );

  const selectSite = useCallback(
    (siteId: string) => {
      siteManualRef.current = true;
      form.setValue("siteId", siteId);
    },
    [form],
  );

  const markRestored = useCallback(
    (paymentMethodManual: boolean, paidAtManual: boolean) => {
      paymentMethodManualRef.current = paymentMethodManual;
      paidAtManualRef.current = paidAtManual;
      siteManualRef.current = true;
    },
    [],
  );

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
    selectAccount,
    selectPaymentMethod,
    selectSite,
    markRestored,
    setPaidAt,
    setPurchaseAt,
    paymentMethodManualRef,
    paidAtManualRef,
    siteManualRef,
  };
}

export type ExpenseWizardFields = ReturnType<typeof useExpenseWizardFields>;
