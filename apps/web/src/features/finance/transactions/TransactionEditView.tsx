"use client";

import { apiErrorCode } from "@falak/core";
import { Alert, AlertDescription, Button, Skeleton } from "@manovaspace/ui";
import { useEffect, useMemo, useRef, useState } from "react";
import { useWatch } from "react-hook-form";
import { useFormRootMessage } from "../../../components/forms";
import { useLoadingLabel } from "../../../components/loading/LoadingSpinner";
import { SheetFooterSlot } from "../../../components/Sheet";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import {
  entryEditErrors,
  entryEditFormFrom,
  entryEditHasChanges,
  entryUpdateBody,
  type TransactionEditForm,
} from "../../../lib/transaction-edit";
import { apiErrorMessageKey } from "../../../shared/errors";
import { useZodForm } from "../../../shared/forms";
import { useUpdateEntry } from "../api/entries";
import { transactionEditFormSchema } from "../model/transaction-edit-form";
import {
  type EditPicker,
  TransactionEditFields,
} from "./TransactionEditFields";
import { useTransactionEditOptions } from "./use-transaction-edit-options";

export type TransactionEditViewProps = {
  transaction: Transaction;
  onCancel: () => void;
  /** Called after the save is stored; the message is the inline confirmation. */
  onSaved: (message: string) => void;
};

/**
 * Edit form for the transaction's fields. Save sends only the changed fields with
 * the version the form started from. A stale version (409) reloads the form
 * from the transaction the refetch returns, and says so.
 */
export function TransactionEditView({
  transaction,
  onCancel,
  onSaved,
}: TransactionEditViewProps) {
  const { t } = useI18n();
  const update = useUpdateEntry();
  const [selectedCategoryId, setSelectedCategoryId] = useState(
    transaction.categoryId,
  );
  const options = useTransactionEditOptions(transaction, selectedCategoryId);
  const schema = useMemo(
    () => transactionEditFormSchema(transaction, options.selectedCategory),
    [transaction, options.selectedCategory],
  );
  const { form: rhf, submit } = useZodForm(schema, {
    defaultValues: entryEditFormFrom(transaction),
    reValidateMode: "onSubmit",
  });
  const form = useWatch({ control: rhf.control }) as TransactionEditForm;
  const [picker, setPicker] = useState<EditPicker | null>(null);
  const [conflict, setConflict] = useState(false);
  const failure = useFormRootMessage(rhf.control);
  // Set by a 409; the next transaction from the refetch replaces the form values.
  const reloadOnNextTransaction = useRef(false);

  useEffect(() => {
    if (!reloadOnNextTransaction.current) return;
    reloadOnNextTransaction.current = false;
    setSelectedCategoryId(transaction.categoryId);
    rhf.reset(entryEditFormFrom(transaction));
  }, [transaction, rhf]);

  const errors = useMemo(
    () => entryEditErrors(transaction, form, options.selectedCategory),
    [transaction, form, options.selectedCategory],
  );
  const hasErrors = Object.keys(errors).length > 0;
  const changed = entryEditHasChanges(
    transaction,
    form,
    options.selectedCategory,
  );

  function setField<K extends keyof TransactionEditForm>(
    key: K,
    value: TransactionEditForm[K],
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
        id: transaction.id,
        body: entryUpdateBody(transaction, fields, options.selectedCategory),
      });
      onSaved(t("transactionSavedNotice"));
    } catch (error) {
      if (apiErrorCode(error) === "expense_version_conflict") {
        reloadOnNextTransaction.current = true;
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
        id="transaction-edit-form"
        noValidate
        onSubmit={(event) => {
          event.preventDefault();
          void save(event);
        }}
        className="space-y-4"
      >
        {conflict && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>
              {t("transactionVersionConflict")}
            </AlertDescription>
          </Alert>
        )}
        {failure && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{t(failure as MessageKey)}</AlertDescription>
          </Alert>
        )}
        <TransactionEditFields
          transaction={transaction}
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
          form="transaction-edit-form"
          size="touch"
          disabled={!changed || update.isPending}
        >
          {update.isPending ? t("transactionEditSaving") : t("save")}
        </Button>
      </SheetFooterSlot>
    </>
  );
}

/** One label over one 44 px field, as TransactionEditFields lays them out. */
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
 * rows, gaps and footer buttons of TransactionEditView and TransactionEditFields.
 */
export function TransactionEditSkeleton() {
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
