"use client";

import { Alert, AlertDescription, ProgressiveDialog } from "@manovaspace/ui";
import { useCallback, useRef, useState } from "react";
import { useDialog } from "../../../components/Dialog";
import { SuccessContent } from "../../../components/wizards/StepContent";
import { useModules } from "../../../lib/auth";
import {
  allowedCreateEntryTypes,
  type CreateEntryKind,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import type { TransactionDraft } from "../../../lib/store";
import {
  shiftCalendarDay,
  tehranCalendarDay,
} from "../../../lib/transaction-edit";
import { useCan } from "../../../shared/capabilities";
import {
  useLatestTransactionDraft,
  useWizardDraftActions,
} from "../api/attachments";
import { useTransactionCategories } from "../api/categories";
import {
  validateWizardInstallments,
  type WizardInstallmentDraft,
} from "../model/installments";
import {
  validateWizardItemLines,
  type WizardItemLineDraft,
} from "../model/purchase-linking";
import { digitsToNumber } from "../model/transaction-wizard";
import {
  type TransactionWizardValidationContext,
  transactionWizardFieldErrors,
} from "../model/transaction-wizard-form";
import { TransactionWizardFieldsStep } from "./TransactionWizardFieldsStep";
import { TransactionWizardImageStep } from "./TransactionWizardImageStep";
import { TransactionWizardPickersSheets } from "./TransactionWizardPickersSheets";
import { TransactionWizardPreviewDialog } from "./TransactionWizardPreviewDialog";
import { TransactionWizardTypeStep } from "./TransactionWizardTypeStep";
import { useTransactionWizardDraft } from "./use-transaction-wizard-draft";
import { useTransactionWizardFields } from "./use-transaction-wizard-fields";
import { useTransactionWizardPickers } from "./use-transaction-wizard-pickers";
import { useTransactionWizardReceipt } from "./use-transaction-wizard-receipt";
import { useTransactionWizardSubmit } from "./use-transaction-wizard-submit";
import { useWizardActiveSiteDefault } from "./use-wizard-site-default";
export type TransactionWizardProps = {
  onSubmit: (draft: TransactionDraft) => Promise<void>;
  onClose: () => void;
  /** The active organization; server drafts require an active organization. */
  orgId: string | null;
  /** The signed-in account; kept for wizard caller parity. */
  userId: string;
  /** Optional explicit draft UUID (e.g. from an MCP confirmation deep link). */
  draftId?: string | null;
};

export function TransactionWizard({
  onClose,
  orgId,
  draftId,
}: TransactionWizardProps) {
  const { t } = useI18n();
  const dialog = useDialog();
  const can = useCan();
  const modules = useModules();
  const inventoryEnabled = modules.has("inventory");
  const canReadCatalog = can("inventory.catalog.read");
  const allowedEntryTypes = allowedCreateEntryTypes(can);
  const defaultEntryType: CreateEntryKind = allowedEntryTypes[0] ?? "out";
  const canWriteDrafts = Boolean(orgId) && allowedEntryTypes.length > 0;
  const latestDraftQuery = useLatestTransactionDraft(canWriteDrafts, draftId);
  const actions = useWizardDraftActions();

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

  // Step 0: Attachments, Step 1: Transaction type, Step 2: Details
  const [step, setStep] = useState<0 | 1 | 2>(0);
  // Field data
  const categoriesQuery = useTransactionCategories();
  const categories = categoriesQuery.data ?? [];
  const validationCtxRef = useRef<TransactionWizardValidationContext>({
    entryType: defaultEntryType,
    selectedCategory: undefined,
    hasAttachment: false,
    multiSite: false,
  });
  const getValidationContext = useCallback(() => validationCtxRef.current, []);
  const fields = useTransactionWizardFields(categories, getValidationContext);
  const receipt = useTransactionWizardReceipt({ markDirty });
  const draft = useTransactionWizardDraft({
    canWriteDrafts,
    latestDraftQuery,
    categories,
    categoriesPending: categoriesQuery.isPending,
    actions,
    step,
    setStep,
    entryType,
    setEntryType,
    itemLines,
    setItemLines,
    installmentsEnabled,
    setInstallmentsEnabled,
    installments,
    setInstallments,
    dirtyRef,
    fields,
    receipt,
  });

  const { amount, categoryId, purchaseAt, paidAmount, paidAll } = fields.values;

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

  const pickers = useTransactionWizardPickers({
    categories,
    fields,
    entryType,
  });
  const { multiSite } = pickers;

  const vis = entryFieldVisibility(selectedCategory, entryType);
  useWizardActiveSiteDefault({
    siteVisibility: vis.site,
    draftLoading: draft.loading,
    fields,
  });
  const hasAnyAttachment = receipt.attachments.length > 0;
  const validationContext: TransactionWizardValidationContext = {
    entryType,
    selectedCategory,
    hasAttachment: hasAnyAttachment,
    multiSite,
  };
  validationCtxRef.current = validationContext;

  const fieldErrors = transactionWizardFieldErrors(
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
    !installmentValidation.hasErrors &&
    !receipt.hasCaptionErrors;

  const { handleSubmit, submitState, complete } = useTransactionWizardSubmit({
    canSubmitStep2,
    fields,
    receipt,
    draft,
  });
  const locked = submitState.pending || draft.posting;

  const attemptClose = async () => {
    if (locked) return;
    if (!draft.hasInput() && !draft.postingUnresolved) {
      await draft.discardDraft({ force: true });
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
      await draft.discardDraft({ force: true });
      onClose();
    }
  };

  const handleEntryTypeChange = (next: CreateEntryKind) => {
    setEntryType(next);
    fields.form.clearErrors();
  };
  const goToStep = (next: 0 | 1 | 2) => {
    markDirty();
    submitState.reset();
    setStep(next);
  };

  const dialogSteps = [
    { id: "image", label: t("stepReceipt") },
    { id: "type", label: t("stepEntryType") },
    { id: "details", label: t("transactionDetails") },
  ];
  const dialogLabels = {
    close: t("close"),
    back: t("back"),
    steps: t("wizardSteps"),
  };
  const primaryAction =
    step === 0
      ? {
          label: hasAnyAttachment ? t("continue") : t("continueWithoutImage"),
          onClick: () => {
            markDirty();
            setStep(1);
          },
          disabled: receipt.hasCaptionErrors || receipt.processingCount > 0,
        }
      : step === 1
        ? {
            label: t("continue"),
            onClick: () => {
              markDirty();
              setStep(2);
            },
            disabled: allowedEntryTypes.length === 0,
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
        title={t("transactionAction")}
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
        title={t("transactionAction")}
        steps={dialogSteps}
        stepIndex={step}
        progress="segments"
        onBack={step > 0 ? () => goToStep(step === 2 ? 1 : 0) : undefined}
        primaryAction={primaryAction}
        error={submitState.error}
        errorAction={{
          label: t("retry"),
          onClick: () => void handleSubmit(),
          pending: submitState.pending,
        }}
        labels={dialogLabels}
      >
        {draft.hiddenFieldsClearedNotice && (
          <Alert role="status" variant="warning" className="mb-3">
            <AlertDescription>
              {t("wizardDraftHiddenFieldsCleared")}
            </AlertDescription>
          </Alert>
        )}
        {step === 0 && (
          <TransactionWizardImageStep
            draftId={draft.draftId}
            vis={vis}
            receipt={receipt}
            onRetryAttachment={draft.retryAttachment}
            onRetryPreview={(id) => void draft.retryPreview(id)}
          />
        )}
        {step === 1 && (
          <TransactionWizardTypeStep
            entryType={entryType}
            allowedEntryTypes={allowedEntryTypes}
            onSelect={handleEntryTypeChange}
          />
        )}

        {/* PAGE 3: FIELDS. Pickers open as sheets over this form. */}
        {step === 2 && (
          <TransactionWizardFieldsStep
            entryType={entryType}
            attachments={receipt.attachments}
            onPreviewAttachment={receipt.openPreview}
            onBackToAttachments={() => goToStep(0)}
            onBackToType={() => goToStep(1)}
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

      <TransactionWizardPickersSheets
        categoriesQuery={categoriesQuery}
        entryType={entryType}
        parsedPaid={parsedPaid}
        markDirty={markDirty}
        fields={fields}
        pickers={pickers}
      />

      <TransactionWizardPreviewDialog
        open={receipt.showFullPreview}
        onOpenChange={receipt.setShowFullPreview}
        previewUrl={receipt.previewAttachment?.previewUrl ?? ""}
      />
    </>
  );
}

export default TransactionWizard;
