"use client";

import { apiErrorCode } from "@falak/core";
import { Alert, AlertDescription, Button, Skeleton } from "@manovaspace/ui";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import { useUpdateEntry } from "../../lib/data/expenses";
import { apiErrorMessageKey } from "../../lib/errors";
import {
  type ExpenseEditForm,
  entryEditErrors,
  entryEditFormFrom,
  entryEditHasChanges,
  entryUpdateBody,
} from "../../lib/expense-edit";
import { useI18n } from "../../lib/i18n";
import type { Expense } from "../../lib/store";
import { useLoadingLabel } from "../loading/LoadingSpinner";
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
  const options = useExpenseEditOptions(expense);
  const [form, setForm] = useState<ExpenseEditForm>(() =>
    entryEditFormFrom(expense),
  );
  const [picker, setPicker] = useState<EditPicker | null>(null);
  const [conflict, setConflict] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  // Set by a 409; the next expense from the refetch replaces the form values.
  const reloadOnNextExpense = useRef(false);

  useEffect(() => {
    if (!reloadOnNextExpense.current) return;
    reloadOnNextExpense.current = false;
    setForm(entryEditFormFrom(expense));
  }, [expense]);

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
    setForm((current) => ({ ...current, [key]: value }));
    setFailure(null);
  }

  async function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!changed || hasErrors || update.isPending) return;
    setConflict(false);
    setFailure(null);
    try {
      await update.mutateAsync({
        id: expense.id,
        body: entryUpdateBody(expense, form, options.selectedCategory),
      });
      onSaved(t("expenseSavedNotice"));
    } catch (error) {
      if (apiErrorCode(error) === "expense_version_conflict") {
        reloadOnNextExpense.current = true;
        setConflict(true);
        return;
      }
      setFailure(t(apiErrorMessageKey(error)));
    }
  }

  return (
    <>
      <form
        id="expense-edit-form"
        noValidate
        onSubmit={save}
        className="flex-1 overflow-y-auto overscroll-contain p-4 space-y-4"
      >
        {conflict && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{t("expenseVersionConflict")}</AlertDescription>
          </Alert>
        )}
        {failure && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{failure}</AlertDescription>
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

      <div className="shrink-0 p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] border-t border-border bg-card flex items-center justify-end gap-2">
        <Button
          type="button"
          variant="secondary"
          className="min-h-11 text-xs px-4"
          onClick={onCancel}
        >
          {t("cancel")}
        </Button>
        <Button
          type="submit"
          form="expense-edit-form"
          className="min-h-11 text-xs px-4"
          disabled={!changed || update.isPending}
        >
          {update.isPending ? t("expenseEditSaving") : t("save")}
        </Button>
      </div>
    </>
  );
}

/** One label over one 44 px field, as ExpenseEditFields lays them out. */
function FieldSkeleton({ className = "" }: { className?: string }) {
  return (
    <div className={`space-y-1.5 ${className}`.trim()}>
      <Skeleton className="falak-skeleton h-3.5 w-20 rounded" />
      <Skeleton className="falak-skeleton h-11 w-full rounded-md" />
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
      <div
        className="flex-1 overflow-y-auto overscroll-contain p-4 space-y-4"
        aria-busy="true"
      >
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
        <Skeleton className="falak-skeleton h-11 w-20 rounded-md" />
        <Skeleton className="falak-skeleton h-11 w-24 rounded-md" />
      </div>
    </>
  );
}
