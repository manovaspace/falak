"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  ProgressiveDialog,
} from "@manovaspace/ui";
import { useCallback, useRef, useState } from "react";
import { useDialog } from "../../../components/Dialog";
import { SuccessContent } from "../../../components/wizards/StepContent";
import { useModules } from "../../../lib/auth";
import {
  allowedCreateEntryTypes,
  type CreateEntryKind,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import { shiftCalendarDay, tehranCalendarDay } from "../../../lib/expense-edit";
import { useI18n } from "../../../lib/i18n";
import type { ExpenseDraft } from "../../../lib/store";
import { useCan } from "../../../shared/capabilities";
import {
  useEntryAttachmentActions,
  useExpenseDraftActions,
  useLatestExpenseDraft,
} from "../api/attachments";
import { useExpenseCategories } from "../api/categories";
import { useCreateEntry, useCreateTransfer } from "../api/entries";
import { digitsToNumber } from "../model/expense-wizard";
import {
  type ExpenseWizardValidationContext,
  expenseWizardFieldErrors,
} from "../model/expense-wizard-form";
import {
  validateWizardInstallments,
  type WizardInstallmentDraft,
  wizardInstallmentsToInput,
} from "../model/installments";
import {
  validateWizardItemLines,
  type WizardItemLineDraft,
} from "../model/purchase-linking";
import { ExpenseWizardFieldsStep } from "./ExpenseWizardFieldsStep";
import { ExpenseWizardImageStep } from "./ExpenseWizardImageStep";
import { ExpenseWizardPickersSheets } from "./ExpenseWizardPickersSheets";
import { useExpenseWizardDraft } from "./use-expense-wizard-draft";
import { useExpenseWizardFields } from "./use-expense-wizard-fields";
import { useExpenseWizardPickers } from "./use-expense-wizard-pickers";
import { useExpenseWizardReceipt } from "./use-expense-wizard-receipt";
import { useExpenseWizardSubmit } from "./use-expense-wizard-submit";

export type ExpenseWizardProps = {
  onSubmit: (draft: ExpenseDraft) => Promise<void>;
  onClose: () => void;
  /** The active organization; server drafts require an active organization. */
  orgId: string | null;
  /** The signed-in account; kept for wizard caller parity. */
  userId: string;
};

export function ExpenseWizard({
  onSubmit,
  onClose,
  orgId,
}: ExpenseWizardProps) {
  const { t } = useI18n();
  const dialog = useDialog();
  const can = useCan();
  const modules = useModules();
  const inventoryEnabled = modules.has("inventory");
  const canReadCatalog = can("inventory.catalog.read");
  const allowedEntryTypes = allowedCreateEntryTypes(can);
  const defaultEntryType: CreateEntryKind = allowedEntryTypes[0] ?? "out";
  const canWriteDrafts =
    Boolean(orgId) &&
    (can("finance.entries.write") || can("finance.entries.write.own"));
  const latestDraftQuery = useLatestExpenseDraft(canWriteDrafts);
  const draftActions = useExpenseDraftActions();
  const createEntry = useCreateEntry();
  const createTransfer = useCreateTransfer();
  const attachmentActions = useEntryAttachmentActions();

  const [entryType, setEntryType] = useState<CreateEntryKind>(defaultEntryType);
  const [itemLines, setItemLines] = useState<WizardItemLineDraft[]>([]);
  const [installmentsEnabled, setInstallmentsEnabled] = useState(false);
  const [installments, setInstallments] = useState<WizardInstallmentDraft[]>(
    [],
  );
  const dirtyRef = useRef(false);
  function markDirty() {
    dirtyRef.current = true;
  }

  // Step 0: Expense Image, Step 1: Fields (transfers start directly at Step 1)
  const [step, setStep] = useState<0 | 1>(
    defaultEntryType === "transfer" ? 1 : 0,
  );
  // Field data
  const categoriesQuery = useExpenseCategories();
  const categories = categoriesQuery.data ?? [];
  const validationCtxRef = useRef<ExpenseWizardValidationContext>({
    entryType: defaultEntryType,
    selectedCategory: undefined,
    hasAttachment: false,
    multiSite: false,
  });
  const getValidationContext = useCallback(() => validationCtxRef.current, []);
  const fields = useExpenseWizardFields(categories, getValidationContext);
  const receipt = useExpenseWizardReceipt({ markDirty });
  const draft = useExpenseWizardDraft({
    canWriteDrafts,
    latestDraftQuery,
    draftActions,
    step,
    setStep,
    dirtyRef,
    fields,
    receipt,
  });
  const { hasImage, previewUrl } = draft;

  const { amount, categoryId, title, purchaseAt, paidAmount, paidAll } =
    fields.values;
  const { fileSize, extraAttachments } = receipt;

  // While "paid in full" is checked the paid amount is the total, so it
  // follows every edit to the total. Editing Paid clears the box.
  const parsedAmount = digitsToNumber(amount);
  const paidDigits = paidAll ? amount : paidAmount;
  const parsedPaid = digitsToNumber(paidDigits);
  const showDueDate = parsedAmount > 0 && parsedPaid < parsedAmount;
  const todayTehranDay = tehranCalendarDay();
  const yesterdayTehranDay = shiftCalendarDay(todayTehranDay, -1);
  const purchaseTehranDay = tehranCalendarDay(purchaseAt);
  const selectedCategory =
    categories.find((cat) => cat.id === categoryId) || categories[0];

  const pickers = useExpenseWizardPickers({ categories, fields });
  const { multiSite } = pickers;

  const vis = entryFieldVisibility(selectedCategory, entryType);
  const hasAnyAttachment = hasImage || extraAttachments.length > 0;
  const validationContext: ExpenseWizardValidationContext = {
    entryType,
    selectedCategory,
    hasAttachment: hasAnyAttachment,
    multiSite,
  };
  validationCtxRef.current = validationContext;

  const fieldErrors = expenseWizardFieldErrors(
    fields.values,
    validationContext,
  );
  const lineValidation = validateWizardItemLines(itemLines, {
    entryType,
    inventoryEnabled,
    itemLinesMode: selectedCategory?.field_toggles?.item_lines ?? "optional",
    enforceRequired: Boolean(orgId),
  });
  const showInstallments =
    entryType !== "transfer" && parsedAmount > 0 && parsedPaid < parsedAmount;
  const installmentValidation = validateWizardInstallments(installments, {
    enabled: installmentsEnabled,
    showInstallments,
    parsedAmount,
  });
  const canSubmitStep2 =
    Object.keys(fieldErrors).length === 0 &&
    !lineValidation.hasErrors &&
    !installmentValidation.hasErrors;

  const { handleSubmit, submitState, complete } = useExpenseWizardSubmit({
    orgId,
    canWriteDrafts,
    entryType,
    canSubmitStep2,
    vis,
    showDueDate,
    itemLines,
    installments:
      showInstallments &&
      installmentsEnabled &&
      !installmentValidation.hasErrors
        ? wizardInstallmentsToInput(installments)
        : undefined,
    inventoryEnabled,
    onSubmit,
    fields,
    receipt,
    draft,
    createEntry,
    createTransfer,
    draftActions,
    attachmentActions,
  });

  const attemptClose = async () => {
    if (!hasImage && !amount && !title && itemLines.length === 0) {
      await draft.discardDraft();
      onClose();
      return;
    }
    const accepted = await dialog.confirm({
      title: t("exitTitle"),
      body: t("exitBody"),
      confirmLabel: t("exit"),
      tone: "danger",
    });
    if (accepted) {
      await draft.discardDraft();
      onClose();
    }
  };

  const handleEntryTypeChange = (next: CreateEntryKind) => {
    setEntryType(next);
    fields.form.clearErrors();
    if (next === "transfer") setStep(1);
  };

  const dialogSteps = [
    { id: "image", label: t("stepReceipt") },
    { id: "details", label: t("expenseDetails") },
  ];
  const dialogLabels = {
    close: t("close"),
    back: t("back"),
    steps: t("wizardSteps"),
  };
  const primaryAction =
    step === 0
      ? {
          label: hasImage ? t("continue") : t("continueWithoutImage"),
          onClick: () => {
            markDirty();
            setStep(1);
          },
        }
      : {
          label: t("submit"),
          onClick: () => void handleSubmit(),
          disabled: !canSubmitStep2 || submitState.pending,
          pending: submitState.pending,
        };

  if (complete) {
    return (
      <ProgressiveDialog
        open
        onClose={onClose}
        title={t("expenseAction")}
        steps={dialogSteps}
        // Past the last step: every step renders as done, none as current.
        stepIndex={dialogSteps.length}
        progress="segments"
        primaryAction={{ label: t("returnHome"), onClick: onClose }}
        labels={dialogLabels}
      >
        <SuccessContent
          icon="receipt"
          title={t("saveSuccess")}
          message={t("done")}
        />
      </ProgressiveDialog>
    );
  }

  return (
    <>
      <ProgressiveDialog
        open
        onClose={attemptClose}
        title={t("expenseAction")}
        steps={dialogSteps}
        stepIndex={step}
        progress="segments"
        onBack={
          step === 1 && entryType !== "transfer"
            ? () => {
                markDirty();
                setStep(0);
              }
            : undefined
        }
        primaryAction={primaryAction}
        error={submitState.error}
        errorAction={{
          label: t("retry"),
          onClick: () => void handleSubmit(),
          pending: submitState.pending,
        }}
        labels={dialogLabels}
      >
        {/* PAGE 1: EXPENSE IMAGE */}
        {step === 0 && (
          <ExpenseWizardImageStep
            entryType={entryType}
            allowedEntryTypes={allowedEntryTypes}
            onEntryTypeChange={handleEntryTypeChange}
            hasImage={hasImage}
            previewUrl={previewUrl}
            fileSize={fileSize}
            vis={vis}
            receipt={receipt}
          />
        )}

        {/* PAGE 2: FIELDS. Pickers open as sheets over this form. */}
        {step === 1 && (
          <ExpenseWizardFieldsStep
            entryType={entryType}
            allowedEntryTypes={allowedEntryTypes}
            onEntryTypeChange={handleEntryTypeChange}
            hasImage={hasImage}
            previewUrl={previewUrl}
            fileSize={fileSize}
            setShowFullPreview={receipt.setShowFullPreview}
            markDirty={markDirty}
            fields={fields}
            pickers={pickers}
            todayTehranDay={todayTehranDay}
            yesterdayTehranDay={yesterdayTehranDay}
            purchaseTehranDay={purchaseTehranDay}
            selectedCategory={selectedCategory}
            parsedPaid={parsedPaid}
            paidDigits={paidDigits}
            showDueDate={showDueDate}
            vis={vis}
            fieldErrors={fieldErrors}
            purchaseLines={
              entryType === "out" &&
              orgId &&
              selectedCategory?.field_toggles?.item_lines !== "hidden"
                ? {
                    lines: itemLines,
                    onChange: (next) => {
                      markDirty();
                      setItemLines(next);
                    },
                    validation: lineValidation,
                    inventoryEnabled,
                    canReadCatalog,
                    itemLinesRequired:
                      selectedCategory?.field_toggles?.item_lines ===
                      "required",
                  }
                : null
            }
            installments={
              showInstallments && orgId
                ? {
                    enabled: installmentsEnabled,
                    onToggle: (next) => {
                      markDirty();
                      setInstallmentsEnabled(next);
                    },
                    rows: installments,
                    onChange: (next) => {
                      markDirty();
                      setInstallments(next);
                    },
                    validation: installmentValidation,
                    defaultDueOn: fields.values.dueOn,
                  }
                : null
            }
            onSubmit={handleSubmit}
          />
        )}
      </ProgressiveDialog>

      <ExpenseWizardPickersSheets
        categoriesQuery={categoriesQuery}
        entryType={entryType}
        parsedPaid={parsedPaid}
        markDirty={markDirty}
        fields={fields}
        pickers={pickers}
      />

      {/* Full Image Preview Modal Lightbox */}
      <Dialog
        open={receipt.showFullPreview}
        onOpenChange={receipt.setShowFullPreview}
      >
        <DialogContent className="max-w-3xl w-full">
          <DialogHeader>
            <DialogTitle>{t("expenseImage")}</DialogTitle>
            <DialogDescription className="sr-only">
              {t("expenseImage")}
            </DialogDescription>
          </DialogHeader>
          {previewUrl && (
            <div className="overflow-auto p-2 flex items-center justify-center max-h-[75vh]">
              <img
                src={previewUrl}
                alt="Full expense"
                className="max-h-[70vh] w-auto object-contain rounded-lg"
              />
            </div>
          )}
        </DialogContent>
      </Dialog>
    </>
  );
}

export default ExpenseWizard;
