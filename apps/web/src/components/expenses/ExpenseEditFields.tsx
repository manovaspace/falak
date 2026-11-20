"use client";

import { Input } from "@manovaspace/ui";
import {
  DatePicker,
  Textarea,
  WheelDatePicker,
} from "@manovaspace/ui/experimental";
import type {
  ExpenseEditErrors,
  ExpenseEditForm,
} from "../../lib/expense-edit";
import { useI18n } from "../../lib/i18n";
import type { Expense } from "../../lib/store";
import { PriceInput } from "../PriceInput";
import {
  EntityPickerSheet,
  EntityPickerTrigger,
} from "../wizards/EntityPicker";
import type { ExpenseEditOptions } from "./use-expense-edit-options";

/** The picker sheet open over the form, if any. */
export type EditPicker = "category" | "payer" | "receiver";

export type ExpenseEditFieldsProps = {
  expense: Expense;
  form: ExpenseEditForm;
  errors: ExpenseEditErrors;
  options: ExpenseEditOptions;
  picker: EditPicker | null;
  onPickerChange: (picker: EditPicker | null) => void;
  onFieldChange: <K extends keyof ExpenseEditForm>(
    key: K,
    value: ExpenseEditForm[K],
  ) => void;
};

const LABEL_CLASS = "text-xs font-semibold text-foreground";
const ERROR_CLASS = "text-xs text-destructive";

/**
 * Editable expense fields. Each picker opens as a bottom sheet over the form
 * and closes on choice or on its close control.
 */
export function ExpenseEditFields({
  expense,
  form,
  errors,
  options,
  picker,
  onPickerChange,
  onFieldChange,
}: ExpenseEditFieldsProps) {
  const { locale, t, localizeDigits } = useI18n();

  return (
    <>
      <div className="space-y-4">
        {/* Title */}
        <div className="space-y-1.5">
          <label htmlFor="expense-edit-title" className={LABEL_CLASS}>
            {t("expenseTitle")}
          </label>
          <Input
            id="expense-edit-title"
            type="text"
            value={form.title}
            onChange={(event) => onFieldChange("title", event.target.value)}
            placeholder={t("titlePlaceholder")}
            aria-invalid={errors.title ? true : undefined}
            aria-describedby={
              errors.title ? "expense-edit-title-error" : undefined
            }
            className="h-11 text-sm"
          />
          {errors.title && (
            <p
              id="expense-edit-title-error"
              role="alert"
              className={ERROR_CLASS}
            >
              {t(errors.title)}
            </p>
          )}
        </div>

        {/* Amount and purchase date */}
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div className="space-y-1.5">
            <label htmlFor="expense-edit-amount" className={LABEL_CLASS}>
              {t("amount")}
            </label>
            <PriceInput
              id="expense-edit-amount"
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
            <span className={LABEL_CLASS}>{t("expenseDate")}</span>
            <WheelDatePicker
              placeholder={t("expenseDate")}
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
            <span className={LABEL_CLASS}>{t("expenseCategory")}</span>
            <EntityPickerTrigger
              id="expense-edit-category"
              icon="receipt"
              label={options.category.labelOf(form.categoryId)}
              placeholder={t("expenseCategory")}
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
              id="expense-edit-payer"
              icon="user"
              label={options.payer.labelOf(form.payerAccountId)}
              placeholder={t("selectPayer")}
              onClick={() => onPickerChange("payer")}
            />
            {expense.paid > 0 && (
              <p className="text-xs text-muted-foreground">
                {t("expenseEditPayerLockedHint")}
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
              id="expense-edit-receiver"
              icon="users"
              label={options.receiver.labelOf(form.receiverId)}
              placeholder={t("selectReceiver")}
              onClick={() => onPickerChange("receiver")}
            />
          </div>
          <div className="space-y-1.5">
            <span className={LABEL_CLASS}>{t("expenseDueDate")}</span>
            <DatePicker
              placeholder={t("expenseDueDate")}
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
          <label htmlFor="expense-edit-notes" className={LABEL_CLASS}>
            {t("expenseNotes")}
          </label>
          <Textarea
            id="expense-edit-notes"
            rows={3}
            value={form.notes}
            onChange={(event) => onFieldChange("notes", event.target.value)}
            placeholder={t("notesPlaceholder")}
            aria-invalid={errors.notes ? true : undefined}
            className="text-sm resize-y"
          />
          {errors.notes && (
            <p role="alert" className={ERROR_CLASS}>
              {t(errors.notes)}
            </p>
          )}
        </div>
      </div>

      <EntityPickerSheet
        open={picker === "category"}
        onClose={() => onPickerChange(null)}
        title={t("expenseCategory")}
        searchPlaceholder={t("searchCategories")}
        query={options.category.query}
        onQueryChange={options.category.setQuery}
        options={options.category.options}
        isLoading={options.category.isLoading}
        isError={options.category.isError}
        onRetry={options.category.retry}
        selectedId={form.categoryId || null}
        onSelect={(id) => {
          if (id) onFieldChange("categoryId", id);
          onPickerChange(null);
        }}
      />
      <EntityPickerSheet
        open={picker === "payer"}
        onClose={() => onPickerChange(null)}
        title={t("payer")}
        searchPlaceholder={t("searchBankAccounts")}
        query={options.payer.query}
        onQueryChange={options.payer.setQuery}
        options={options.payer.options}
        isLoading={options.payer.isLoading}
        isError={options.payer.isError}
        onRetry={options.payer.retry}
        selectedId={form.payerAccountId || null}
        onSelect={(id) => {
          onFieldChange("payerAccountId", id ?? "");
          onPickerChange(null);
        }}
        noneOption={expense.paid > 0 ? undefined : { label: t("noPayer") }}
      />
      <EntityPickerSheet
        open={picker === "receiver"}
        onClose={() => onPickerChange(null)}
        title={t("receiver")}
        searchPlaceholder={t("searchReceivers")}
        query={options.receiver.query}
        onQueryChange={options.receiver.setQuery}
        options={options.receiver.options}
        isLoading={options.receiver.isLoading}
        isError={options.receiver.isError}
        onRetry={options.receiver.retry}
        selectedId={form.receiverId || null}
        onSelect={(id) => {
          onFieldChange("receiverId", id ?? "");
          onPickerChange(null);
        }}
        noneOption={{ label: t("noReceiver") }}
      />
    </>
  );
}
