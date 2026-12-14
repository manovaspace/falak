"use client";

import { apiErrorCode } from "@falak/core";
import { Alert, AlertDescription, Button, Skeleton } from "@manovaspace/ui";
import { useEffect, useMemo, useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import { useFormRootMessage } from "../../../components/forms";
import { useLoadingLabel } from "../../../components/loading/LoadingSpinner";
import { SheetFooterSlot } from "../../../components/Sheet";
import {
  type ExpenseEditForm,
  entryEditErrors,
  entryEditFormFrom,
  entryEditHasChanges,
  entryUpdateBody,
} from "../../../lib/expense-edit";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useZodForm } from "../../../shared/forms";
import { useUpdateEntry } from "../api/entries";
import { expenseEditFormSchema } from "../model/expense-edit-form";
import { type EditPicker, ExpenseEditFields } from "./ExpenseEditFields";
import { useExpenseEditOptions } from "./use-expense-edit-options";

export type ExpenseEditViewProps = {
  expense: Expense;
  onCancel: () => void;
  /** Called after the save is stored; the message is the inline confirmation. */
  onSaved: (message: string) => void;
};

/**
 * Edit form for the expense's fields. Save sends only the changed fields with
 * the version the form started from. A stale version (409) reloads the form
 * from the expense the refetch returns, and says so.
 */
export function ExpenseEditView({
  expense,
  onCancel,
  onSaved,
}: ExpenseEditViewProps) {
  const { t } = useI18n();
  const update = useUpdateEntry();
  const [selectedCategoryId, setSelectedCategoryId] = useState(
    expense.categoryId,
  );
  const options = useExpenseEditOptions(expense, selectedCategoryId);
  const schema = useMemo(
    () => expenseEditFormSchema(expense, options.selectedCategory),
    [expense, options.selectedCategory],
  );
  const { form: rhf, submit } = useZodForm(schema, {
    defaultValues: entryEditFormFrom(expense),
    reValidateMode: "onSubmit",
  });
  const form = useWatch({ control: rhf.control }) as ExpenseEditForm;
  const [picker, setPicker] = useState<EditPicker | null>(null);
  const [conflict, setConflict] = useState(false);
  const failure = useFormRootMessage(rhf.control);
  // Set by a 409; the next expense from the refetch replaces the form values.
  const reloadOnNextExpense = useRef(false);

  useEffect(() => {
    if (!reloadOnNextExpense.current) return;
    reloadOnNextExpense.current = false;
    setSelectedCategoryId(expense.categoryId);
    rhf.reset(entryEditFormFrom(expense));
  }, [expense, rhf]);

  const errors = useMemo(
    () => entryEditErrors(expense, form, options.selectedCategory),
    [expense, form, options.selectedCategory],
  );
  const hasErrors = Object.keys(errors).length > 0;
  const changed = entryEditHasChanges(expense, form, options.selectedCategory);

  function setField<K extends keyof ExpenseEditForm>(
    key: K,
    value: ExpenseEditForm[K],
  ) {
    rhf.setValue(key, value as never);
    if (key === "categoryId" && typeof value === "string") {
      setSelectedCategoryId(value);
    }
    rhf.clearErrors("root");
  }

  const save = submit(async (fields) => {
    if (!changed || hasErrors || update.isPending) return;
    setConflict(false);
    rhf.clearErrors("root");
    try {
      await update.mutateAsync({
        id: expense.id,
        body: entryUpdateBody(expense, fields, options.selectedCategory),
      });
      onSaved(t("expenseSavedNotice"));
    } catch (error) {
      if (apiErrorCode(error) === "expense_version_conflict") {
        reloadOnNextExpense.current = true;
        setConflict(true);
        return;
      }
      if (apiErrorCode(error) === "duplicate_reference_no") {
        rhf.setError("root", {
          type: "server",
          message: "duplicateReferenceNoError",
        });
        return;
      }
      rhf.setError("root", {
        type: "server",
        message: apiErrorMessageKey(error),
      });
    }
  });

  return (
    <>
      <form
        id="expense-edit-form"
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void save(event);
        }}
        className="space-y-4"
      >
        {conflict && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{t("expenseVersionConflict")}</AlertDescription>
          </Alert>
        )}
        {failure && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{t(failure as MessageKey)}</AlertDescription>
          </Alert>
        )}
        <ExpenseEditFields
          expense={expense}
          form={form}
          errors={errors}
          options={options}
          picker={picker}
          onPickerChange={setPicker}
          onFieldChange={setField}
        />
      </form>

      <SheetFooterSlot>
        <Button
          type="button"
          variant="secondary"
          size="touch"
          onClick={onCancel}
        >
          {t("cancel")}
        </Button>
        <Button
          type="submit"
          form="expense-edit-form"
          size="touch"
          disabled={!changed || update.isPending}
        >
          {update.isPending ? t("expenseEditSaving") : t("save")}
        </Button>
      </SheetFooterSlot>
    </>
  );
}

/** One label over one 44 px field, as ExpenseEditFields lays them out. */
function FieldSkeleton({ className = "" }: { className?: string }) {
  return (
    <div className={`space-y-1.5 ${className}`.trim()}>
      <div className="flex h-3.5 w-20">
        <Skeleton className="w-full" />
      </div>
      <div className="flex h-11 w-full">
        <Skeleton className="w-full" />
      </div>
    </div>
  );
}

/**
 * Placeholder for the edit form while the detail loads. Mirrors the field
 * rows, gaps and footer buttons of ExpenseEditView and ExpenseEditFields.
 */
export function ExpenseEditSkeleton() {
  const label = useLoadingLabel();
  return (
    <>
      <div className="space-y-4" aria-busy="true">
        <span className="sr-only" role="status">
          {label}
        </span>
        <div aria-hidden="true" className="space-y-4">
          <FieldSkeleton />
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <FieldSkeleton />
            <FieldSkeleton />
          </div>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <FieldSkeleton />
            <FieldSkeleton />
          </div>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <FieldSkeleton />
            <FieldSkeleton />
          </div>
          <FieldSkeleton />
        </div>
      </div>

      <div
        aria-hidden="true"
        className="shrink-0 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] border-t border-border bg-card flex items-center justify-end gap-2"
      >
        <div className="flex h-11 w-20">
          <Skeleton className="w-full" />
        </div>
        <div className="flex h-11 w-24">
          <Skeleton className="w-full" />
        </div>
      </div>
    </>
  );
}
