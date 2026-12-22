import { AmountInput, Button, Input } from "@manovaspace/ui";
import { PickerTrigger, Textarea } from "@manovaspace/ui/experimental";
import type { BaseSyntheticEvent } from "react";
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
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import type { TransactionCategory } from "../model/categories";
import {
  type AttachmentFileLoader,
  isPdfAttachment,
  type WizardAttachment,
} from "../model/transaction-attachments";
import type { TransactionWizardFieldErrors } from "../model/transaction-wizard-form";
import { AttachmentDocumentAction } from "./AttachmentDocumentAction";
import { salesCorrectionHintNode } from "./SalesCorrectionHint";
import { TransactionWizardDateField } from "./TransactionWizardDateField";
import {
  TransactionWizardDetailFields,
  type WizardPurchaseLinesConfig,
} from "./TransactionWizardDetailFields";
import type { TransactionWizardInstallmentsProps } from "./TransactionWizardInstallmentsSection";
import { TransactionWizardTypeBanner } from "./TransactionWizardTypeBanner";
import { categoryIcons } from "./transaction-wizard-category-icons";
import type { TransactionWizardFields } from "./use-transaction-wizard-fields";
import type { TransactionWizardPickers } from "./use-transaction-wizard-pickers";

/** Step 3 of the wizard: type summary, attachments, date, category, title, amounts, accounts and notes. */
export function TransactionWizardFieldsStep({
  entryType,
  attachments,
  onPreviewAttachment,
  loadAttachmentFile,
  onBackToAttachments,
  onBackToType,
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
  attachments: readonly WizardAttachment[];
  onPreviewAttachment: (id: string) => void;
  loadAttachmentFile?: AttachmentFileLoader;
  onBackToAttachments?: () => void;
  onBackToType?: () => void;
  markDirty: () => void;
  fields: TransactionWizardFields;
  pickers: TransactionWizardPickers;
  todayTehranDay: string;
  yesterdayTehranDay: string;
  purchaseTehranDay: string;
  selectedCategory: TransactionCategory | undefined;
  parsedPaid: number;
  paidDigits: string;
  showDueDate: boolean;
  vis: ReturnType<typeof entryFieldVisibility>;
  fieldErrors: TransactionWizardFieldErrors;
  purchaseLines?: WizardPurchaseLinesConfig | null;
  installments?: TransactionWizardInstallmentsProps | null;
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
  const firstAttachment = attachments[0];
  const totalAttachmentSize = attachments.reduce(
    (sum, item) => sum + item.size,
    0,
  );
  return (
    <StepSection>
      <TransactionWizardTypeBanner
        entryType={entryType}
        onBackToType={onBackToType}
      />
      {fieldErrors.attachment && entryType !== "transfer" && (
        <div className="p-3 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-medium flex items-center justify-between gap-3 mb-4">
          <div className="flex items-center gap-2 min-w-0">
            <Icon name="warning" className="size-4 shrink-0" />
            <span>{t("attachmentRequiredHint")}</span>
          </div>
          {onBackToAttachments && (
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={onBackToAttachments}
              className="shrink-0"
            >
              {t("attachmentBackToStep")}
            </Button>
          )}
        </div>
      )}
      {firstAttachment && (
        <div className="p-2.5 px-3 rounded-xl border border-border bg-card/80 flex items-center justify-between gap-3 mb-4 shadow-2xs">
          <div className="flex items-center gap-2 min-w-0 overflow-x-auto">
            {attachments.map((att) =>
              isPdfAttachment(att) ? (
                <div key={att.id} className="shrink-0">
                  <AttachmentDocumentAction
                    item={att}
                    loadFile={loadAttachmentFile}
                  />
                </div>
              ) : (
                <Button
                  key={att.id}
                  type="button"
                  variant="ghost"
                  size="icon-touch"
                  onClick={() => onPreviewAttachment(att.id)}
                  className="overflow-hidden shrink-0"
                  aria-label={t("attachmentPreviewNamed").replace(
                    "{name}",
                    att.name,
                  )}
                  title={att.name}
                >
                  {att.previewUrl ? (
                    <img
                      src={att.previewUrl}
                      alt={att.name}
                      className="size-full object-cover"
                    />
                  ) : (
                    <Icon name="receipt" className="size-5" />
                  )}
                </Button>
              ),
            )}
            <div className="flex flex-col min-w-0 text-start ps-1">
              <span className="text-xs font-semibold text-foreground truncate">
                {attachments.length === 1
                  ? firstAttachment.name
                  : t("attachmentCountBadge").replace(
                      "{n}",
                      localizeDigits(String(attachments.length)),
                    )}
              </span>
              <span className="text-xs text-muted-foreground tabular-nums">
                {formatFileSize(totalAttachmentSize, locale, localizeDigits, t)}
              </span>
            </div>
          </div>
          {firstAttachment.previewUrl && (
            <Button
              type="button"
              variant="link"
              size="touch"
              onClick={() => onPreviewAttachment(firstAttachment.id)}
              className="shrink-0 gap-1"
            >
              <Icon name="search" className="size-3.5" />
              <span>{t("viewFullImage")}</span>
            </Button>
          )}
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
          <TransactionWizardDateField
            fields={fields}
            todayTehranDay={todayTehranDay}
            yesterdayTehranDay={yesterdayTehranDay}
            purchaseTehranDay={purchaseTehranDay}
            markDirty={markDirty}
          />

          {entryType !== "transfer" && (
            <FormControlField
              control={form.control}
              name="categoryId"
              label={t("transactionCategory")}
              htmlFor="wizard-transaction-category"
              required
              hint={salesCorrectionHintNode(selectedCategory, entryType)}
            >
              {(field) => (
                <PickerTrigger
                  ref={field.ref}
                  id="wizard-transaction-category"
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
                  placeholder={t("transactionCategory")}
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
          label={t("transactionTitle")}
          htmlFor="wizard-transaction-title"
        >
          {(field) => (
            <Input
              ref={field.ref}
              id="wizard-transaction-title"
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
            htmlFor="wizard-transaction-amount"
            required
          >
            {(field) => (
              <AmountInput
                ref={field.ref}
                id="wizard-transaction-amount"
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
                : t("transactionAccount")
            }
            htmlFor="wizard-transaction-account"
            required={entryType === "transfer" || parsedPaid > 0}
            error={fieldErrors.accountId}
          >
            {(field) => (
              <PickerTrigger
                ref={field.ref}
                id="wizard-transaction-account"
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
          <TransactionWizardDetailFields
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
          label={t("transactionNotes")}
          htmlFor="wizard-transaction-notes"
        >
          {(field) => (
            <Textarea
              id="wizard-transaction-notes"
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
