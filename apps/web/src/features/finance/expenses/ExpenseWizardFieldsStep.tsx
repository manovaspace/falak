import { AmountInput, Button, Field, Input } from "@manovaspace/ui";
import {
  PickerTrigger,
  Textarea,
  WheelDateTimePicker,
} from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { StepSection } from "../../../components/wizards/StepContent";
import type {
  CreateEntryKind,
  entryCoreFieldErrors,
  entryFieldVisibility,
  validateTransferInput,
} from "../../../lib/entry-rules";
import { shiftInstantToTehranDay } from "../../../lib/expense-edit";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import type { ExpenseCategory } from "../model/categories";
import { EntryTypeSelector } from "./EntryWizardSections";
import { ExpenseWizardDetailFields } from "./ExpenseWizardDetailFields";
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
  paidExceedsTotal,
  showDueDate,
  vis,
  coreErrors,
  transferErrors,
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
  paidExceedsTotal: boolean;
  showDueDate: boolean;
  vis: ReturnType<typeof entryFieldVisibility>;
  coreErrors: ReturnType<typeof entryCoreFieldErrors>;
  transferErrors: ReturnType<typeof validateTransferInput>;
  onSubmit: () => void;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const {
    amount,
    setAmount,
    title,
    setTitle,
    purchaseAt,
    setPurchaseAt,
    accountId,
    notes,
    setNotes,
  } = fields;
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
        onSubmit={(e) => {
          e.preventDefault();
          onSubmit();
        }}
        className="space-y-4"
      >
        {/* Date and category */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <div className="flex flex-col gap-1.5">
            <div className="flex items-center justify-between">
              <span className="text-xs font-semibold text-foreground">
                {t("expenseDate")}
              </span>
              <div className="flex items-center gap-1.5 text-xs">
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  onClick={() => {
                    markDirty();
                    setPurchaseAt((current) =>
                      shiftInstantToTehranDay(current, todayTehranDay),
                    );
                  }}
                >
                  <span
                    className={
                      purchaseTehranDay === todayTehranDay
                        ? "font-semibold"
                        : "text-muted-foreground"
                    }
                  >
                    {t("today")}
                  </span>
                </Button>
                <span className="text-muted-foreground/40">•</span>
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  onClick={() => {
                    markDirty();
                    setPurchaseAt((current) =>
                      shiftInstantToTehranDay(current, yesterdayTehranDay),
                    );
                  }}
                >
                  <span
                    className={
                      purchaseTehranDay === yesterdayTehranDay
                        ? "font-semibold"
                        : "text-muted-foreground"
                    }
                  >
                    {t("yesterday")}
                  </span>
                </Button>
              </div>
            </div>
            <WheelDateTimePicker
              placeholder={t("expenseDate")}
              value={purchaseAt}
              onValueChange={(next) => {
                if (next) {
                  markDirty();
                  setPurchaseAt(next);
                }
              }}
              locale={locale}
              timeZone="Asia/Tehran"
              size="touch"
              className="w-full"
            />
          </div>

          {entryType !== "transfer" && (
            <Field
              label={t("expenseCategory")}
              htmlFor="wizard-expense-category"
              required
            >
              <PickerTrigger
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
                aria-required="true"
                onClick={() => {
                  setCategoryQuery("");
                  setIsCategoryPageOpen(true);
                }}
              />
            </Field>
          )}
        </div>

        {/* Title */}
        <Field label={t("expenseTitle")} htmlFor="wizard-expense-title">
          <Input
            id="wizard-expense-title"
            size="touch"
            value={title}
            onChange={(e) => {
              markDirty();
              setTitle(e.target.value);
            }}
            placeholder={t("titlePlaceholder")}
            maxLength={30}
          />
        </Field>

        {/* Total and account (or Transfer from/to accounts) */}
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
          <Field label={t("amount")} htmlFor="wizard-expense-amount" required>
            <AmountInput
              id="wizard-expense-amount"
              mode="digits"
              value={amount}
              onValueChange={(v) => {
                markDirty();
                setAmount(v);
              }}
              unit={t("toman")}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              words={false}
              size="touch"
              placeholder={localizeDigits("0")}
              aria-required="true"
            />
          </Field>

          <Field
            label={
              entryType === "transfer"
                ? t("entryFromAccount")
                : t("expenseAccount")
            }
            htmlFor="wizard-expense-account"
            required={entryType === "transfer" || parsedPaid > 0}
            error={
              entryType === "transfer"
                ? transferErrors.fromAccountId
                  ? t(transferErrors.fromAccountId)
                  : undefined
                : parsedPaid > 0 && !accountId
                  ? t("expenseAccountRequired")
                  : undefined
            }
          >
            <PickerTrigger
              id="wizard-expense-account"
              size="touch"
              icon={<Icon name="user" className="size-3" />}
              label={selectedAccount?.label}
              placeholder={t("selectAccount")}
              changeLabel={t("change")}
              aria-required={
                entryType === "transfer" || parsedPaid > 0 || undefined
              }
              onClick={() => {
                setAccountQuery("");
                setIsAccountPageOpen(true);
              }}
            />
          </Field>
        </div>

        {entryType === "transfer" ? (
          <Field
            label={t("entryToAccount")}
            htmlFor="wizard-entry-to-account"
            required
            error={
              transferErrors.toAccountId
                ? t(transferErrors.toAccountId)
                : undefined
            }
          >
            <PickerTrigger
              id="wizard-entry-to-account"
              size="touch"
              icon={<Icon name="user" className="size-3" />}
              label={selectedToAccount?.label}
              placeholder={t("selectAccount")}
              changeLabel={t("change")}
              aria-required="true"
              onClick={() => {
                setToAccountQuery("");
                setIsToAccountPageOpen(true);
              }}
            />
          </Field>
        ) : (
          <ExpenseWizardDetailFields
            fields={fields}
            pickers={pickers}
            markDirty={markDirty}
            paidDigits={paidDigits}
            paidExceedsTotal={paidExceedsTotal}
            showDueDate={showDueDate}
            vis={vis}
            coreErrors={coreErrors}
            selectedCategory={selectedCategory}
          />
        )}

        {/* Notes */}
        <Field label={t("expenseNotes")} htmlFor="wizard-expense-notes">
          <Textarea
            id="wizard-expense-notes"
            rows={2}
            value={notes}
            onChange={(e) => {
              markDirty();
              setNotes(e.target.value);
            }}
            placeholder={t("notesPlaceholder")}
          />
        </Field>
      </form>
    </StepSection>
  );
}
