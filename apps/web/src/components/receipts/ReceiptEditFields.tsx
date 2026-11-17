"use client";

import { Button, Input } from "@manovaspace/ui";
import { DatePicker } from "@manovaspace/ui/experimental";
import { useI18n } from "../../lib/i18n";
import type {
  ReceiptEditErrors,
  ReceiptEditForm,
} from "../../lib/receipt-edit";
import type { Receipt } from "../../lib/store";
import Icon from "../Icon";
import { PriceInput } from "../PriceInput";
import {
  EntityPickerPage,
  EntityPickerTrigger,
} from "../wizards/EntityPickerPage";
import type { ReceiptEditOptions } from "./use-receipt-edit-options";

/** The picker page open over the form, if any. */
export type EditPicker = "category" | "payer" | "receiver";

export type ReceiptEditFieldsProps = {
  receipt: Receipt;
  form: ReceiptEditForm;
  errors: ReceiptEditErrors;
  options: ReceiptEditOptions;
  picker: EditPicker | null;
  onPickerChange: (picker: EditPicker | null) => void;
  onFieldChange: <K extends keyof ReceiptEditForm>(
    key: K,
    value: ReceiptEditForm[K],
  ) => void;
};

const LABEL_CLASS = "text-xs font-semibold text-foreground";
const ERROR_CLASS = "text-xs text-destructive";

/**
 * Editable receipt fields. Each picker opens its own page in place of the
 * form, the way the upload wizard does, and closes on choice or back.
 */
export function ReceiptEditFields({
  receipt,
  form,
  errors,
  options,
  picker,
  onPickerChange,
  onFieldChange,
}: ReceiptEditFieldsProps) {
  const { locale, t, localizeDigits } = useI18n();

  if (picker) {
    return (
      <div className="space-y-3">
        <Button
          type="button"
          variant="ghost"
          size="sm"
          className="min-h-11 gap-1.5 text-xs"
          onClick={() => onPickerChange(null)}
        >
          <Icon name="back" className="size-4 rtl:-scale-x-100" />
          <span>{t("back")}</span>
        </Button>
        {picker === "category" && (
          <EntityPickerPage
            name="receipt-edit-category"
            title={t("receiptCategory")}
            searchPlaceholder={t("searchCategories")}
            query={options.category.query}
            onQueryChange={options.category.setQuery}
            options={options.category.options}
            isLoading={options.category.isLoading}
            isError={options.category.isError}
            selectedId={form.categoryId || null}
            onSelect={(id) => {
              if (id) onFieldChange("categoryId", id);
              onPickerChange(null);
            }}
          />
        )}
        {picker === "payer" && (
          <EntityPickerPage
            name="receipt-edit-payer"
            title={t("payer")}
            searchPlaceholder={t("searchBankAccounts")}
            query={options.payer.query}
            onQueryChange={options.payer.setQuery}
            options={options.payer.options}
            isLoading={options.payer.isLoading}
            isError={options.payer.isError}
            selectedId={form.payerAccountId || null}
            onSelect={(id) => {
              onFieldChange("payerAccountId", id ?? "");
              onPickerChange(null);
            }}
            noneOption={receipt.paid > 0 ? undefined : { label: t("noPayer") }}
          />
        )}
        {picker === "receiver" && (
          <EntityPickerPage
            name="receipt-edit-receiver"
            title={t("receiver")}
            searchPlaceholder={t("searchReceivers")}
            query={options.receiver.query}
            onQueryChange={options.receiver.setQuery}
            options={options.receiver.options}
            isLoading={options.receiver.isLoading}
            isError={options.receiver.isError}
            selectedId={form.receiverId || null}
            onSelect={(id) => {
              onFieldChange("receiverId", id ?? "");
              onPickerChange(null);
            }}
            noneOption={{ label: t("noReceiver") }}
          />
        )}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Title */}
      <div className="space-y-1.5">
        <label htmlFor="receipt-edit-title" className={LABEL_CLASS}>
          {t("receiptTitle")}
        </label>
        <Input
          id="receipt-edit-title"
          type="text"
          value={form.title}
          onChange={(event) => onFieldChange("title", event.target.value)}
          placeholder={t("titlePlaceholder")}
          aria-invalid={errors.title ? true : undefined}
          aria-describedby={
            errors.title ? "receipt-edit-title-error" : undefined
          }
          className="h-11 text-sm"
        />
        {errors.title && (
          <p id="receipt-edit-title-error" role="alert" className={ERROR_CLASS}>
            {t(errors.title)}
          </p>
        )}
      </div>

      {/* Amount and purchase date */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div className="space-y-1.5">
          <label htmlFor="receipt-edit-amount" className={LABEL_CLASS}>
            {t("amount")}
          </label>
          <PriceInput
            id="receipt-edit-amount"
            value={form.amount}
            onValueChange={(digits) => onFieldChange("amount", digits)}
            unitLabel={t("toman")}
            locale={locale}
            placeholder={localizeDigits("0")}
            aria-invalid={errors.amount ? true : undefined}
            className="h-11 text-sm font-semibold"
          />
          {errors.amount && (
            <p role="alert" className={ERROR_CLASS}>
              {t(errors.amount)}
            </p>
          )}
        </div>
        <div className="space-y-1.5">
          <span className={LABEL_CLASS}>{t("receiptDate")}</span>
          <DatePicker
            placeholder={t("receiptDate")}
            value={form.purchaseDate}
            onValueChange={(day) => onFieldChange("purchaseDate", day)}
            className="w-full"
          />
          {errors.purchaseDate && (
            <p role="alert" className={ERROR_CLASS}>
              {t(errors.purchaseDate)}
            </p>
          )}
        </div>
      </div>

      {/* Category and payer */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <span className={LABEL_CLASS}>{t("receiptCategory")}</span>
          <EntityPickerTrigger
            id="receipt-edit-category"
            icon="receipt"
            label={options.category.labelOf(form.categoryId)}
            placeholder={t("receiptCategory")}
            ariaRequired
            onClick={() => onPickerChange("category")}
          />
          {errors.categoryId && (
            <p role="alert" className={ERROR_CLASS}>
              {t(errors.categoryId)}
            </p>
          )}
        </div>
        <div className="flex flex-col gap-1.5">
          <span className={LABEL_CLASS}>{t("payer")}</span>
          <EntityPickerTrigger
            id="receipt-edit-payer"
            icon="user"
            label={options.payer.labelOf(form.payerAccountId)}
            placeholder={t("selectPayer")}
            onClick={() => onPickerChange("payer")}
          />
          {receipt.paid > 0 && (
            <p className="text-xs text-muted-foreground">
              {t("receiptEditPayerLockedHint")}
            </p>
          )}
          {errors.payerAccountId && (
            <p role="alert" className={ERROR_CLASS}>
              {t(errors.payerAccountId)}
            </p>
          )}
        </div>
      </div>

      {/* Receiver and due date */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <div className="flex flex-col gap-1.5">
          <span className={LABEL_CLASS}>{t("receiver")}</span>
          <EntityPickerTrigger
            id="receipt-edit-receiver"
            icon="users"
            label={options.receiver.labelOf(form.receiverId)}
            placeholder={t("selectReceiver")}
            onClick={() => onPickerChange("receiver")}
          />
        </div>
        <div className="space-y-1.5">
          <span className={LABEL_CLASS}>{t("receiptDueDate")}</span>
          <DatePicker
            placeholder={t("receiptDueDate")}
            value={form.dueOn}
            onValueChange={(day) => onFieldChange("dueOn", day)}
            clearable
            onClear={() => onFieldChange("dueOn", "")}
            className="w-full"
          />
        </div>
      </div>

      {/* Notes */}
      <div className="space-y-1.5">
        <label htmlFor="receipt-edit-notes" className={LABEL_CLASS}>
          {t("receiptNotes")}
        </label>
        <textarea
          id="receipt-edit-notes"
          rows={3}
          value={form.notes}
          onChange={(event) => onFieldChange("notes", event.target.value)}
          placeholder={t("notesPlaceholder")}
          aria-invalid={errors.notes ? true : undefined}
          className="w-full p-2.5 text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary resize-y"
        />
        {errors.notes && (
          <p role="alert" className={ERROR_CLASS}>
            {t(errors.notes)}
          </p>
        )}
      </div>
    </div>
  );
}
