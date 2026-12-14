"use client";

import { AmountInput, Field, Input } from "@manovaspace/ui";
import {
  PickerTrigger,
  Textarea,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { entryFieldVisibility } from "../../../lib/entry-rules";
import type {
  ExpenseEditErrors,
  ExpenseEditForm,
} from "../../../lib/expense-edit";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";
import { EntryEditExtraPickers } from "./EntryEditExtraPickers";
import { ExpenseSiteField } from "./ExpenseSiteField";
import { salesCorrectionHintNode } from "./SalesCorrectionHint";
import type { ExpenseEditOptions } from "./use-expense-edit-options";

/** The picker sheet open over the form, if any. */
export type EditPicker =
  | "category"
  | "account"
  | "toAccount"
  | "provider"
  | "person";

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
  const kitLocale = locale === "fa" ? "fa-IR" : "en-US";
  const isTransfer = expense.type === "transfer";
  const vis = entryFieldVisibility(
    options.selectedCategory,
    expense.type ?? "out",
  );

  return (
    <>
      <div className="space-y-4">
        {/* Title */}
        <Field
          label={t("expenseTitle")}
          htmlFor="expense-edit-title"
          error={errors.title ? t(errors.title) : undefined}
        >
          <Input
            id="expense-edit-title"
            type="text"
            size="touch"
            value={form.title}
            onChange={(event) => onFieldChange("title", event.target.value)}
            placeholder={t("titlePlaceholder")}
          />
        </Field>

        {/* Amount and purchase/occurred date */}
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Field
            label={t("amount")}
            htmlFor="expense-edit-amount"
            required
            error={errors.amount ? t(errors.amount) : undefined}
          >
            <AmountInput
              id="expense-edit-amount"
              mode="digits"
              value={form.amount}
              onValueChange={(digits) => onFieldChange("amount", digits)}
              unit={t("toman")}
              locale={kitLocale}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
              aria-required="true"
            />
          </Field>
          <Field
            label={t("expenseDate")}
            required
            error={errors.purchaseAt ? t(errors.purchaseAt) : undefined}
          >
            <WheelDateTimePicker
              placeholder={t("expenseDate")}
              value={form.purchaseAt}
              onValueChange={(next) => {
                if (next) onFieldChange("purchaseAt", next);
              }}
              locale={locale}
              timeZone="Asia/Tehran"
              size="touch"
              aria-invalid={Boolean(errors.purchaseAt) || undefined}
              className="w-full"
            />
          </Field>
        </div>

        {isTransfer ? (
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field
              label={t("entryFromAccount")}
              htmlFor="expense-edit-account"
              required
              error={errors.accountId ? t(errors.accountId) : undefined}
            >
              <PickerTrigger
                id="expense-edit-account"
                size="touch"
                icon={<Icon name="user" className="size-3" />}
                label={options.account.labelOf(form.accountId)}
                placeholder={t("selectAccount")}
                changeLabel={t("change")}
                onClick={() => onPickerChange("account")}
              />
            </Field>
            <Field
              label={t("entryToAccount")}
              htmlFor="expense-edit-to-account"
              required
              error={
                errors.toMoneyAccountId ? t(errors.toMoneyAccountId) : undefined
              }
            >
              <PickerTrigger
                id="expense-edit-to-account"
                size="touch"
                icon={<Icon name="user" className="size-3" />}
                label={options.toAccount.labelOf(form.toMoneyAccountId ?? "")}
                placeholder={t("selectAccount")}
                changeLabel={t("change")}
                onClick={() => onPickerChange("toAccount")}
              />
            </Field>
          </div>
        ) : (
          <>
            {/* Category and money account */}
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <Field
                label={t("expenseCategory")}
                htmlFor="expense-edit-category"
                required
                hint={salesCorrectionHintNode(
                  options.selectedCategory,
                  expense.type === "in" ? "in" : "out",
                )}
                error={errors.categoryId ? t(errors.categoryId) : undefined}
              >
                <PickerTrigger
                  id="expense-edit-category"
                  size="touch"
                  icon={<Icon name="receipt" className="size-3" />}
                  label={options.category.labelOf(form.categoryId)}
                  placeholder={t("expenseCategory")}
                  changeLabel={t("change")}
                  onClick={() => onPickerChange("category")}
                />
              </Field>
              <Field
                label={t("expenseAccount")}
                htmlFor="expense-edit-account"
                required={expense.paid > 0}
                hint={
                  expense.paid > 0
                    ? t("expenseEditAccountLockedHint")
                    : undefined
                }
                error={errors.accountId ? t(errors.accountId) : undefined}
              >
                <PickerTrigger
                  id="expense-edit-account"
                  size="touch"
                  icon={<Icon name="user" className="size-3" />}
                  label={options.account.labelOf(form.accountId)}
                  placeholder={t("selectAccount")}
                  changeLabel={t("change")}
                  onClick={() => onPickerChange("account")}
                />
              </Field>
            </div>

            {/* Counterparty and due date */}
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              {vis.counterparty !== "hidden" && (
                <Field
                  label={t("provider")}
                  htmlFor="expense-edit-provider"
                  required={vis.counterparty === "required"}
                  error={errors.providerId ? t(errors.providerId) : undefined}
                >
                  <PickerTrigger
                    id="expense-edit-provider"
                    size="touch"
                    icon={<Icon name="users" className="size-3" />}
                    label={options.provider.labelOf(form.providerId)}
                    placeholder={t("selectProvider")}
                    changeLabel={t("change")}
                    onClick={() => onPickerChange("provider")}
                  />
                </Field>
              )}
              <Field label={t("expenseDueDate")}>
                <OptionalWheelDatePicker
                  placeholder={t("expenseDueDate")}
                  value={form.dueOn}
                  onChange={(day) => onFieldChange("dueOn", day)}
                />
              </Field>
            </div>

            {/* Person */}
            {vis.person !== "hidden" && (
              <Field
                label={t("entryPersonLabel")}
                htmlFor="expense-edit-person"
                required={vis.person === "required"}
                error={
                  errors.personPartyId ? t(errors.personPartyId) : undefined
                }
              >
                <PickerTrigger
                  id="expense-edit-person"
                  size="touch"
                  icon={<Icon name="user" className="size-3" />}
                  label={options.person.labelOf(form.personPartyId ?? "")}
                  placeholder={t("selectPerson")}
                  changeLabel={t("change")}
                  onClick={() => onPickerChange("person")}
                />
              </Field>
            )}

            {/* Period */}
            {vis.period !== "hidden" && (
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <Field
                  label={t("entryPeriodFrom")}
                  required={vis.period === "required"}
                  error={errors.periodFrom ? t(errors.periodFrom) : undefined}
                >
                  <OptionalWheelDatePicker
                    placeholder={t("entryPeriodFrom")}
                    value={form.periodFrom ?? ""}
                    onChange={(day) => onFieldChange("periodFrom", day)}
                  />
                </Field>
                <Field label={t("entryPeriodTo")}>
                  <OptionalWheelDatePicker
                    placeholder={t("entryPeriodTo")}
                    value={form.periodTo ?? ""}
                    onChange={(day) => onFieldChange("periodTo", day)}
                  />
                </Field>
              </div>
            )}

            {/* Site (shown only for multi-site organizations) */}
            {vis.site !== "hidden" && (
              <ExpenseSiteField
                id="expense-edit-site"
                value={form.siteId}
                onChange={(next) => onFieldChange("siteId", next)}
              />
            )}
          </>
        )}

        {/* Reference number */}
        {!isTransfer && (
          <Field
            label={t("referenceNo")}
            htmlFor="expense-edit-reference-no"
            error={errors.referenceNo ? t(errors.referenceNo) : undefined}
          >
            <Input
              id="expense-edit-reference-no"
              type="text"
              size="touch"
              value={form.referenceNo ?? ""}
              onChange={(event) =>
                onFieldChange("referenceNo", event.target.value)
              }
              placeholder={t("referenceNoPlaceholder")}
              maxLength={100}
            />
          </Field>
        )}

        {/* Notes */}
        <Field
          label={t("expenseNotes")}
          htmlFor="expense-edit-notes"
          error={errors.notes ? t(errors.notes) : undefined}
        >
          <Textarea
            id="expense-edit-notes"
            rows={3}
            value={form.notes}
            onChange={(event) => onFieldChange("notes", event.target.value)}
            placeholder={t("notesPlaceholder")}
          />
        </Field>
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
        open={picker === "account"}
        onClose={() => onPickerChange(null)}
        title={t("expenseAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={options.account.query}
        onQueryChange={options.account.setQuery}
        options={options.account.options}
        isLoading={options.account.isLoading}
        isError={options.account.isError}
        onRetry={options.account.retry}
        selectedId={form.accountId || null}
        onSelect={(id) => {
          onFieldChange("accountId", id ?? "");
          onPickerChange(null);
        }}
        noneOption={
          isTransfer || expense.paid > 0 ? undefined : { label: t("noAccount") }
        }
      />
      <EntityPickerSheet
        open={picker === "provider"}
        onClose={() => onPickerChange(null)}
        title={t("provider")}
        searchPlaceholder={t("searchProviders")}
        query={options.provider.query}
        onQueryChange={options.provider.setQuery}
        options={options.provider.options}
        isLoading={options.provider.isLoading}
        isError={options.provider.isError}
        onRetry={options.provider.retry}
        selectedId={form.providerId || null}
        onSelect={(id) => {
          onFieldChange("providerId", id ?? "");
          onPickerChange(null);
        }}
        noneOption={{ label: t("noProvider") }}
      />
      <EntryEditExtraPickers
        picker={picker}
        form={form}
        options={options}
        onPickerChange={onPickerChange}
        onFieldChange={onFieldChange}
      />
    </>
  );
}
