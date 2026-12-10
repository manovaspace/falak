import { AmountInput, Button, Input } from "@manovaspace/ui";
import {
  FormField,
  PickerTrigger,
  Textarea,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import { type BaseSyntheticEvent, Fragment } from "react";
import {
  FormControlField,
  FormValidatedField,
} from "../../../components/forms";
import Icon from "../../../components/Icon";
import { StepSection } from "../../../components/wizards/StepContent";
import type {
  CreateEntryKind,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import { shiftInstantToTehranDay } from "../../../lib/expense-edit";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import type { ExpenseCategory } from "../model/categories";
import type { ExpenseWizardFieldErrors } from "../model/expense-wizard-form";
import { EntryTypeSelector } from "./EntryWizardSections";
import {
  ExpenseWizardDetailFields,
  type WizardPurchaseLinesConfig,
} from "./ExpenseWizardDetailFields";
import type { ExpenseWizardInstallmentsProps } from "./ExpenseWizardInstallmentsSection";
import { categoryIcons } from "./expense-wizard-category-icons";
import type { ExpenseWizardFields } from "./use-expense-wizard-fields";
import type { ExpenseWizardPickers } from "./use-expense-wizard-pickers";

/** Step 2 of the wizard: the banner, the date, category, title, amounts, accounts and notes. */
export function ExpenseWizardFieldsStep({
  entryType,
  allowedEntryTypes,
  onEntryTypeChange,
  hasImage,
  previewUrl,
  fileSize,
  setShowFullPreview,
  markDirty,
  fields,
  pickers,
  todayTehranDay,
  yesterdayTehranDay,
  purchaseTehranDay,
  selectedCategory,
  parsedPaid,
  paidDigits,
  showDueDate,
  vis,
  fieldErrors,
  purchaseLines,
  installments,
  onSubmit,
}: {
  entryType: CreateEntryKind;
  allowedEntryTypes: CreateEntryKind[];
  onEntryTypeChange: (next: CreateEntryKind) => void;
  hasImage: boolean;
  previewUrl: string;
  fileSize: number;
  setShowFullPreview: (open: boolean) => void;
  markDirty: () => void;
  fields: ExpenseWizardFields;
  pickers: ExpenseWizardPickers;
  todayTehranDay: string;
  yesterdayTehranDay: string;
  purchaseTehranDay: string;
  selectedCategory: ExpenseCategory | undefined;
  parsedPaid: number;
  paidDigits: string;
  showDueDate: boolean;
  vis: ReturnType<typeof entryFieldVisibility>;
  fieldErrors: ExpenseWizardFieldErrors;
  purchaseLines?: WizardPurchaseLinesConfig | null;
  installments?: ExpenseWizardInstallmentsProps | null;
  onSubmit: (event?: BaseSyntheticEvent) => Promise<void>;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const { form } = fields;
  const {
    setIsCategoryPageOpen,
    setCategoryQuery,
    setIsAccountPageOpen,
    setAccountQuery,
    setIsToAccountPageOpen,
    setToAccountQuery,
    selectedAccount,
    selectedToAccount,
  } = pickers;
  return (
    <StepSection>
      <EntryTypeSelector
        value={entryType}
        allowedTypes={allowedEntryTypes}
        onChange={onEntryTypeChange}
      />
      {/* Top attached expense mini banner - Minimal modern */}
      {hasImage && (
        <div className="p-2.5 px-3 rounded-xl border border-border bg-card/80 flex items-center justify-between gap-3 mb-4 shadow-2xs">
          <div className="flex items-center gap-2.5 min-w-0">
            <button
              type="button"
              onClick={() => setShowFullPreview(true)}
              className="size-9 rounded-lg bg-muted border border-border overflow-hidden shrink-0 cursor-pointer hover:opacity-85 transition-opacity flex items-center justify-center"
              title={t("viewFullImage")}
            >
              {previewUrl ? (
                <img
                  src={previewUrl}
                  alt="Thumbnail"
                  className="size-full object-cover"
                />
              ) : (
                <Icon name="receipt" className="size-4 text-muted-foreground" />
              )}
            </button>
            <div className="flex flex-col min-w-0 text-start">
              <span className="text-xs font-semibold text-foreground">
                {t("expenseImage")}
              </span>
              <span className="text-xs text-muted-foreground tabular-nums">
                {formatFileSize(fileSize, locale, localizeDigits, t)}
              </span>
            </div>
          </div>
          <Button
            type="button"
            variant="link"
            size="sm"
            onClick={() => setShowFullPreview(true)}
            className="shrink-0 gap-1"
          >
            <Icon name="search" className="size-3.5" />
            <span>{t("viewFullImage")}</span>
          </Button>
        </div>
      )}

      <form
        noValidate
        onSubmit={(e) => {
          e.preventDefault();
          void onSubmit(e);
        }}
        className="space-y-4"
      >
        {/* Date and category */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <FormField
            control={form.control}
            name="purchaseAt"
            render={({ field }) => (
              <div className="flex flex-col gap-1.5">
                <div className="flex items-center justify-between">
                  <span className="text-xs font-semibold text-foreground">
                    {t("expenseDate")}
                  </span>
                  <div className="flex items-center gap-1.5 text-xs">
                    {(
                      [
                        { day: todayTehranDay, label: t("today") },
                        { day: yesterdayTehranDay, label: t("yesterday") },
                      ] as const
                    ).map((item, idx) => (
                      <Fragment key={item.day}>
                        {idx > 0 && (
                          <span className="text-muted-foreground/40">•</span>
                        )}
                        <Button
                          type="button"
                          variant="link"
                          size="sm"
                          onClick={() => {
                            markDirty();
                            fields.setPurchaseAt(
                              shiftInstantToTehranDay(field.value, item.day),
                            );
                          }}
                        >
                          <span
                            className={
                              purchaseTehranDay === item.day
                                ? "font-semibold"
                                : "text-muted-foreground"
                            }
                          >
                            {item.label}
                          </span>
                        </Button>
                      </Fragment>
                    ))}
                  </div>
                </div>
                <WheelDateTimePicker
                  placeholder={t("expenseDate")}
                  value={field.value}
                  onValueChange={(next) => {
                    if (next) {
                      markDirty();
                      fields.setPurchaseAt(next);
                    }
                  }}
                  locale={locale}
                  timeZone="Asia/Tehran"
                  size="touch"
                  className="w-full"
                />
              </div>
            )}
          />

          {entryType !== "transfer" && (
            <FormControlField
              control={form.control}
              name="categoryId"
              label={t("expenseCategory")}
              htmlFor="wizard-expense-category"
              required
            >
              {(field) => (
                <PickerTrigger
                  ref={field.ref}
                  id="wizard-expense-category"
                  size="touch"
                  icon={
                    <Icon
                      name={
                        categoryIcons[selectedCategory?.slug || ""] || "receipt"
                      }
                      className="size-3"
                    />
                  }
                  label={
                    selectedCategory
                      ? locale === "fa"
                        ? selectedCategory.name_fa
                        : selectedCategory.name_en
                      : undefined
                  }
                  placeholder={t("expenseCategory")}
                  changeLabel={t("change")}
                  onClick={() => {
                    setCategoryQuery("");
                    setIsCategoryPageOpen(true);
                  }}
                />
              )}
            </FormControlField>
          )}
        </div>

        {/* Title */}
        <FormControlField
          control={form.control}
          name="title"
          label={t("expenseTitle")}
          htmlFor="wizard-expense-title"
        >
          {(field) => (
            <Input
              ref={field.ref}
              id="wizard-expense-title"
              size="touch"
              value={field.value}
              onChange={(e) => {
                markDirty();
                field.onChange(e);
              }}
              onBlur={field.onBlur}
              placeholder={t("titlePlaceholder")}
              maxLength={30}
            />
          )}
        </FormControlField>

        {/* Total and account (or Transfer from/to accounts) */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <FormControlField
            control={form.control}
            name="amount"
            label={t("amount")}
            htmlFor="wizard-expense-amount"
            required
          >
            {(field) => (
              <AmountInput
                ref={field.ref}
                id="wizard-expense-amount"
                mode="digits"
                value={field.value}
                onValueChange={(v) => {
                  markDirty();
                  field.onChange(v);
                }}
                onBlur={field.onBlur}
                unit={t("toman")}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
                words={false}
                size="touch"
                placeholder={localizeDigits("0")}
                aria-required="true"
              />
            )}
          </FormControlField>

          <FormValidatedField
            control={form.control}
            name="accountId"
            label={
              entryType === "transfer"
                ? t("entryFromAccount")
                : t("expenseAccount")
            }
            htmlFor="wizard-expense-account"
            required={entryType === "transfer" || parsedPaid > 0}
            error={fieldErrors.accountId}
          >
            {(field) => (
              <PickerTrigger
                ref={field.ref}
                id="wizard-expense-account"
                size="touch"
                icon={<Icon name="user" className="size-3" />}
                label={selectedAccount?.label}
                placeholder={t("selectAccount")}
                changeLabel={t("change")}
                onClick={() => {
                  setAccountQuery("");
                  setIsAccountPageOpen(true);
                }}
              />
            )}
          </FormValidatedField>
        </div>

        {entryType === "transfer" ? (
          <FormValidatedField
            control={form.control}
            name="toMoneyAccountId"
            label={t("entryToAccount")}
            htmlFor="wizard-entry-to-account"
            required
            error={fieldErrors.toMoneyAccountId}
          >
            {(field) => (
              <PickerTrigger
                ref={field.ref}
                id="wizard-entry-to-account"
                size="touch"
                icon={<Icon name="user" className="size-3" />}
                label={selectedToAccount?.label}
                placeholder={t("selectAccount")}
                changeLabel={t("change")}
                onClick={() => {
                  setToAccountQuery("");
                  setIsToAccountPageOpen(true);
                }}
              />
            )}
          </FormValidatedField>
        ) : (
          <ExpenseWizardDetailFields
            fields={fields}
            pickers={pickers}
            markDirty={markDirty}
            parsedPaid={parsedPaid}
            paidDigits={paidDigits}
            showDueDate={showDueDate}
            vis={vis}
            fieldErrors={fieldErrors}
            selectedCategory={selectedCategory}
            purchaseLines={purchaseLines}
            installments={installments}
          />
        )}

        {/* Notes */}
        <FormControlField
          control={form.control}
          name="notes"
          label={t("expenseNotes")}
          htmlFor="wizard-expense-notes"
        >
          {(field) => (
            <Textarea
              id="wizard-expense-notes"
              rows={2}
              value={field.value}
              onChange={(e) => {
                markDirty();
                field.onChange(e);
              }}
              onBlur={field.onBlur}
              placeholder={t("notesPlaceholder")}
            />
          )}
        </FormControlField>
      </form>
    </StepSection>
  );
}
