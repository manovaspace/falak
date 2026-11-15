"use client";

import { apiErrorCode } from "@falak/core";
import { Alert, AlertDescription, Button } from "@manovaspace/ui";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import { useUpdateReceipt } from "../../lib/data/receipts";
import { apiErrorMessageKey } from "../../lib/errors";
import { useI18n } from "../../lib/i18n";
import {
  type ReceiptEditForm,
  receiptEditBody,
  receiptEditErrors,
  receiptEditFormFrom,
  receiptEditHasChanges,
} from "../../lib/receipt-edit";
import type { Receipt } from "../../lib/store";
import { type EditPicker, ReceiptEditFields } from "./ReceiptEditFields";
import { useReceiptEditOptions } from "./use-receipt-edit-options";

export type ReceiptEditViewProps = {
  receipt: Receipt;
  onCancel: () => void;
  /** Called after the save is stored; the message is the inline confirmation. */
  onSaved: (message: string) => void;
};

/**
 * Edit form for the receipt's fields. Save sends only the changed fields with
 * the version the form started from. A stale version (409) reloads the form
 * from the receipt the refetch returns, and says so.
 */
export function ReceiptEditView({
  receipt,
  onCancel,
  onSaved,
}: ReceiptEditViewProps) {
  const { t } = useI18n();
  const update = useUpdateReceipt();
  const options = useReceiptEditOptions(receipt);
  const [form, setForm] = useState<ReceiptEditForm>(() =>
    receiptEditFormFrom(receipt),
  );
  const [picker, setPicker] = useState<EditPicker | null>(null);
  const [conflict, setConflict] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  // Set by a 409; the next receipt from the refetch replaces the form values.
  const reloadOnNextReceipt = useRef(false);

  useEffect(() => {
    if (!reloadOnNextReceipt.current) return;
    reloadOnNextReceipt.current = false;
    setForm(receiptEditFormFrom(receipt));
  }, [receipt]);

  const errors = useMemo(
    () => receiptEditErrors(receipt, form),
    [receipt, form],
  );
  const hasErrors = Object.keys(errors).length > 0;
  const changed = receiptEditHasChanges(receipt, form);

  function setField<K extends keyof ReceiptEditForm>(
    key: K,
    value: ReceiptEditForm[K],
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
        id: receipt.id,
        body: receiptEditBody(receipt, form),
      });
      onSaved(t("receiptSavedNotice"));
    } catch (error) {
      if (apiErrorCode(error) === "receipt_version_conflict") {
        reloadOnNextReceipt.current = true;
        setConflict(true);
        return;
      }
      setFailure(t(apiErrorMessageKey(error)));
    }
  }

  return (
    <>
      <form
        id="receipt-edit-form"
        noValidate
        onSubmit={save}
        className="flex-1 overflow-y-auto overscroll-contain p-4 space-y-4"
      >
        {conflict && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{t("receiptVersionConflict")}</AlertDescription>
          </Alert>
        )}
        {failure && (
          <Alert variant="destructive" role="alert">
            <AlertDescription>{failure}</AlertDescription>
          </Alert>
        )}
        <ReceiptEditFields
          receipt={receipt}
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
          variant="outline"
          className="min-h-11 text-xs px-4"
          onClick={onCancel}
        >
          {t("cancel")}
        </Button>
        <Button
          type="submit"
          form="receipt-edit-form"
          className="min-h-11 text-xs px-4"
          disabled={!changed || update.isPending}
        >
          {update.isPending ? t("receiptEditSaving") : t("save")}
        </Button>
      </div>
    </>
  );
}
