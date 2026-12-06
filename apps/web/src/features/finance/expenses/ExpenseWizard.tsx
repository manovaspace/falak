"use client";

import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  ProgressiveDialog,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import { useDialog } from "../../../components/Dialog";
import { SuccessContent } from "../../../components/wizards/StepContent";
import { usePermissions } from "../../../lib/auth";
import {
  allowedCreateEntryTypes,
  type CreateEntryKind,
  entryCoreFieldErrors,
  entryFieldVisibility,
  validateTransferInput,
} from "../../../lib/entry-rules";
import { shiftCalendarDay, tehranCalendarDay } from "../../../lib/expense-edit";
import { useI18n } from "../../../lib/i18n";
import type { ExpenseDraft } from "../../../lib/store";
import {
  useEntryAttachmentActions,
  useExpenseDraftActions,
  useLatestExpenseDraft,
} from "../api/attachments";
import { useExpenseCategories } from "../api/categories";
import { useCreateEntry, useCreateTransfer } from "../api/entries";
import { canSubmitExpenseStep, digitsToNumber } from "../model/expense-wizard";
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
  const permissions = usePermissions();
  const allowedEntryTypes = allowedCreateEntryTypes(permissions);
  const defaultEntryType: CreateEntryKind = allowedEntryTypes[0] ?? "out";
  const canWriteDrafts =
    Boolean(orgId) &&
    (permissions.has("finance.entries.write") ||
      permissions.has("finance.entries.write.own"));
  const latestDraftQuery = useLatestExpenseDraft(canWriteDrafts);
  const draftActions = useExpenseDraftActions();
  const createEntry = useCreateEntry();
  const createTransfer = useCreateTransfer();
  const attachmentActions = useEntryAttachmentActions();

  const [entryType, setEntryType] = useState<CreateEntryKind>(defaultEntryType);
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
  const fields = useExpenseWizardFields(categories);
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

  const {
    amount,
    categoryId,
    title,
    purchaseAt,
    accountId,
    toMoneyAccountId,
    providerId,
    personPartyId,
    periodFrom,
    periodTo,
    siteId,
    paidAmount,
    paidAll,
  } = fields;
  const { fileSize, extraAttachments } = receipt;

  // While "paid in full" is checked the paid amount is the total, so it
  // follows every edit to the total. Editing Paid clears the box.
  const parsedAmount = digitsToNumber(amount);
  const paidDigits = paidAll ? amount : paidAmount;
  const parsedPaid = digitsToNumber(paidDigits);
  const paidExceedsTotal = parsedPaid > parsedAmount;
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
  const coreErrors =
    entryType === "transfer"
      ? {}
      : entryCoreFieldErrors(selectedCategory, {
          hasCounterparty: Boolean(providerId),
          hasPerson: Boolean(personPartyId),
          hasSite: Boolean(siteId),
          hasAttachment: hasAnyAttachment,
          periodFrom,
          periodTo,
          multiSite,
        });
  const transferErrors =
    entryType === "transfer"
      ? validateTransferInput({
          fromAccountId: accountId,
          toAccountId: toMoneyAccountId,
          amount: parsedAmount,
          occurredAt: purchaseAt,
        })
      : {};

  const canSubmitStep2 = canSubmitExpenseStep({
    entryType,
    transferErrors,
    coreErrors,
    parsedAmount,
    categoryId,
    paidExceedsTotal,
    parsedPaid,
    accountId,
  });

  const { handleSubmit, submitState, complete } = useExpenseWizardSubmit({
    orgId,
    canWriteDrafts,
    entryType,
    canSubmitStep2,
    parsedAmount,
    parsedPaid,
    vis,
    showDueDate,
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
    if (!hasImage && !amount && !title) {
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
            paidExceedsTotal={paidExceedsTotal}
            showDueDate={showDueDate}
            vis={vis}
            coreErrors={coreErrors}
            transferErrors={transferErrors}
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
