"use client";

import {
  Badge,
  Button,
  Checkbox,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  ProgressiveDialog,
} from "@manovaspace/ui";
import { DatePicker, WheelDatePicker } from "@manovaspace/ui/experimental";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import {
  type BankAccount,
  useBankAccounts,
} from "../../lib/data/bank-accounts";
import {
  type ExpenseCategory,
  useExpenseCategories,
} from "../../lib/data/expense-categories";
import { type Receiver, useReceivers } from "../../lib/data/receivers";
import {
  clearExpenseDraft,
  type ExpenseWizardDraft,
  isEmptyExpenseDraft,
  readExpenseDraft,
  writeExpenseDraft,
} from "../../lib/expense-draft";
import { formatFileSize } from "../../lib/file-size";
import { useI18n } from "../../lib/i18n";
import type { ExpenseDraft } from "../../lib/store";
import { useDebouncedValue } from "../../lib/use-debounced-value";
import { useDialog } from "../Dialog";
import Icon, { type IconName } from "../Icon";
import { PriceInput } from "../PriceInput";
import {
  type EntityPickerOption,
  EntityPickerPage,
  EntityPickerTrigger,
} from "./EntityPickerPage";
import { BankAccountCreateForm, ReceiverCreateForm } from "./ExpensePartyForms";
import { StepSection, SuccessContent } from "./StepContent";
import { useSubmitState } from "./WizardComponents";

const MAX_FILE_BYTES = 10 * 1024 * 1024; // 10 MiB
// The API accepts JPEG, PNG and PDF only.
const ACCEPTED_TYPES = ["image/jpeg", "image/png", "application/pdf"];

function getTodayString(): string {
  const now = new Date();
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  const day = String(now.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

function getYesterdayString(): string {
  const d = new Date(Date.now() - 24 * 60 * 60 * 1000);
  const year = d.getFullYear();
  const month = String(d.getMonth() + 1).padStart(2, "0");
  const day = String(d.getDate()).padStart(2, "0");
  return `${year}-${month}-${day}`;
}

/** Whole Toman from the digits PriceInput keeps; 0 when empty. */
function digitsToNumber(value: string): number {
  return Number.parseInt(value.replace(/\D/g, ""), 10) || 0;
}

const categoryIcons: Record<string, IconName> = {
  ingredients: "box",
  produce: "arrowIn",
  packaging: "box",
  equipment: "settings",
  utilities: "chart",
  other: "more",
};

export type ExpenseWizardProps = {
  onSubmit: (draft: ExpenseDraft) => Promise<void>;
  onClose: () => void;
  /** The active organization; drafts are kept per organization. Null keeps no draft. */
  orgId: string | null;
  /** The signed-in account; drafts are kept per account in localStorage. */
  userId: string;
};

const DRAFT_WRITE_DELAY_MS = 400;
/** Pause before a typed picker search is sent to the server. */
const PICKER_SEARCH_DELAY_MS = 250;

function readInitialDraft(
  orgId: string | null,
  userId: string,
): ExpenseWizardDraft | null {
  if (typeof window === "undefined" || !orgId) return null;
  return readExpenseDraft(window.localStorage, orgId, userId);
}

/** Rebuild the attached file from a stored data URL; null when unreadable. */
function fileFromDraft(draft: ExpenseWizardDraft): File | null {
  if (!draft.imageData) return null;
  try {
    const match = /^data:([^;,]+)?(;base64)?,([\s\S]*)$/.exec(draft.imageData);
    if (!match) return null;
    const [, type = "", base64, payload = ""] = match;
    const bytes = base64
      ? Uint8Array.from(atob(payload), (char) => char.charCodeAt(0))
      : new TextEncoder().encode(decodeURIComponent(payload));
    return new File([bytes], draft.imageName ?? "expense", {
      type: draft.imageType || type,
    });
  } catch {
    return null;
  }
}

export function ExpenseWizard({
  onSubmit,
  onClose,
  orgId,
  userId,
}: ExpenseWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);
  const initialDraft = useMemo(
    () => readInitialDraft(orgId, userId),
    [orgId, userId],
  );

  // Step 0: Expense Image, Step 1: Fields
  const [step, setStep] = useState(initialDraft?.step === 1 ? 1 : 0);
  const [complete, setComplete] = useState(false);

  // Image data
  const [imageData, setImageData] = useState<string>(
    initialDraft?.imageData ?? "",
  );
  const [_originalFilename, setOriginalFilename] = useState<string>(
    initialDraft?.imageName ?? "",
  );
  const [fileSize, setFileSize] = useState<number>(
    initialDraft?.imageSize ?? 0,
  );

  // Field data
  const { data: categories = [] } = useExpenseCategories();
  const [amount, setAmount] = useState<string>(initialDraft?.amount ?? "");
  const [categoryId, setCategoryId] = useState<string>(
    initialDraft?.categoryId || categories[0]?.id || "",
  );

  useEffect(() => {
    const firstCategory = categories[0];
    if (!categoryId && firstCategory) {
      setCategoryId(firstCategory.id);
    }
  }, [categoryId, categories]);
  const [title, setTitle] = useState<string>(initialDraft?.title ?? "");
  const [purchaseDate, setPurchaseDate] = useState<string>(
    initialDraft?.purchaseDate || getTodayString(),
  );
  const [payerAccountId, setPayerAccountId] = useState<string>(
    initialDraft?.payerAccountId ?? "",
  );
  const [receiverId, setReceiverId] = useState<string>(
    initialDraft?.receiverId ?? "",
  );
  const [paidAmount, setPaidAmount] = useState<string>(
    initialDraft?.paidAmount ?? "",
  );
  const [paidAll, setPaidAll] = useState<boolean>(
    initialDraft?.paidAll ?? false,
  );
  const [dueOn, setDueOn] = useState<string>(initialDraft?.dueOn ?? "");
  const [file, setFile] = useState<File | null>(null);
  const submitState = useSubmitState();
  const [notes, setNotes] = useState<string>(initialDraft?.notes ?? "");

  const [isDragging, setIsDragging] = useState(false);
  const [showFullPreview, setShowFullPreview] = useState(false);
  const [isCategoryPageOpen, setIsCategoryPageOpen] = useState(false);
  const [categoryQuery, setCategoryQuery] = useState("");
  const [isPayerPageOpen, setIsPayerPageOpen] = useState(false);
  const [payerQuery, setPayerQuery] = useState("");
  const [isAddingPayer, setIsAddingPayer] = useState(false);
  const [isReceiverPageOpen, setIsReceiverPageOpen] = useState(false);
  const [receiverQuery, setReceiverQuery] = useState("");
  const [isAddingReceiver, setIsAddingReceiver] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  // While "paid in full" is checked the paid amount is the total, so it
  // follows every edit to the total. Editing Paid clears the box.
  const parsedAmount = digitsToNumber(amount);
  const paidDigits = paidAll ? amount : paidAmount;
  const parsedPaid = digitsToNumber(paidDigits);
  const paidExceedsTotal = parsedPaid > parsedAmount;
  const showDueDate = parsedAmount > 0 && parsedPaid < parsedAmount;

  // One snapshot covers every field the operator can lose to an expired
  // session. A ref keeps the unmount flush on the latest values.
  const draftSnapshot: ExpenseWizardDraft = {
    step: step === 1 ? 1 : 0,
    amount,
    categoryId,
    title,
    purchaseDate,
    paidAmount,
    paidAll,
    payerAccountId,
    receiverId,
    dueOn,
    notes,
    ...(imageData
      ? {
          imageData,
          imageName: _originalFilename || undefined,
          imageType: file?.type || undefined,
          imageSize: fileSize || undefined,
        }
      : {}),
  };
  const draftRef = useRef(draftSnapshot);
  draftRef.current = draftSnapshot;
  const finishedRef = useRef(false);

  function finishDraft() {
    finishedRef.current = true;
    if (typeof window !== "undefined" && orgId) {
      clearExpenseDraft(window.localStorage, orgId, userId);
    }
  }

  // A restored photo arrives as a data URL; rebuild the File the submit needs.
  useEffect(() => {
    if (file || !initialDraft?.imageData) return;
    const restored = fileFromDraft(initialDraft);
    if (restored) setFile(restored);
  }, [file, initialDraft]);

  // Save after a pause in typing so a lost connection or session keeps the draft.
  // biome-ignore lint/correctness/useExhaustiveDependencies: every field reschedules the debounced write.
  useEffect(() => {
    if (finishedRef.current || isEmptyExpenseDraft(draftRef.current)) return;
    const timer = setTimeout(() => {
      if (typeof window === "undefined" || !orgId) return;
      writeExpenseDraft(window.localStorage, orgId, userId, draftRef.current);
    }, DRAFT_WRITE_DELAY_MS);
    return () => clearTimeout(timer);
  }, [
    orgId,
    userId,
    step,
    amount,
    categoryId,
    title,
    purchaseDate,
    paidAmount,
    paidAll,
    payerAccountId,
    receiverId,
    dueOn,
    notes,
    imageData,
    fileSize,
  ]);

  // The layout unmounts the wizard when the session expires, before the
  // debounce fires; flush the latest draft on the way out.
  useEffect(() => {
    return () => {
      if (finishedRef.current || isEmptyExpenseDraft(draftRef.current)) return;
      if (typeof window === "undefined" || !orgId) return;
      writeExpenseDraft(window.localStorage, orgId, userId, draftRef.current);
    };
  }, [orgId, userId]);

  // Payer and receiver lists: the full list drives the field labels and the
  // unfiltered page; a typed search asks the server for matching rows only.
  const payerAll = useBankAccounts("");
  const payerSearch = useDebouncedValue(
    payerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const payerSearched = useBankAccounts(payerSearch, payerSearch !== "");
  const payerList = payerSearch ? payerSearched : payerAll;
  const receiverAll = useReceivers("");
  const receiverSearch = useDebouncedValue(
    receiverQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const receiverSearched = useReceivers(receiverSearch, receiverSearch !== "");
  const receiverList = receiverSearch ? receiverSearched : receiverAll;

  const selectedCategory =
    categories.find((cat) => cat.id === categoryId) || categories[0];
  const selectedPayer: BankAccount | undefined = payerAll.data?.find(
    (account) => account.id === payerAccountId,
  );
  const selectedReceiver: Receiver | undefined = receiverAll.data?.find(
    (receiver) => receiver.id === receiverId,
  );

  const normalizedCategoryQuery = categoryQuery.trim().toLowerCase();
  const filteredCategories = categories.filter((cat) => {
    if (!normalizedCategoryQuery) return true;
    const name = locale === "fa" ? cat.name_fa : cat.name_en;
    const otherName = locale === "fa" ? cat.name_en : cat.name_fa;
    return (
      name.toLowerCase().includes(normalizedCategoryQuery) ||
      otherName.toLowerCase().includes(normalizedCategoryQuery)
    );
  });

  const payerOptions: EntityPickerOption[] = (payerList.data ?? []).map(
    (account) => ({
      id: account.id,
      label: account.holderName,
      description: [
        account.bankName,
        account.accountRef
          ? `${t("accountEndingIn")} ${localizeDigits(account.accountRef.slice(-4))}`
          : "",
      ]
        .filter(Boolean)
        .join(" · "),
      icon: "user",
    }),
  );
  const receiverOptions: EntityPickerOption[] = (receiverList.data ?? []).map(
    (receiver) => ({
      id: receiver.id,
      label: receiver.name,
      description: [
        receiver.description,
        receiver.phone ? localizeDigits(receiver.phone) : "",
      ]
        .filter(Boolean)
        .join(" · "),
      icon: "users",
    }),
  );

  // Only one picker page is open at a time; the add forms live inside them.
  const isPageOpen =
    isCategoryPageOpen || isPayerPageOpen || isReceiverPageOpen;
  const pageKey = isCategoryPageOpen
    ? "category"
    : isPayerPageOpen
      ? isAddingPayer
        ? "payer-add"
        : "payer"
      : isReceiverPageOpen
        ? isAddingReceiver
          ? "receiver-add"
          : "receiver"
        : "form";

  function closePages() {
    setIsCategoryPageOpen(false);
    setIsPayerPageOpen(false);
    setIsAddingPayer(false);
    setIsReceiverPageOpen(false);
    setIsAddingReceiver(false);
  }

  // Back inside an add form returns to the list; back on a list closes the page.
  function backFromPage() {
    if (isAddingPayer) setIsAddingPayer(false);
    else if (isAddingReceiver) setIsAddingReceiver(false);
    else closePages();
  }

  const handleFileProcess = (file: File) => {
    setErrorMessage(null);
    if (file.size > MAX_FILE_BYTES) {
      setErrorMessage(t("expenseFileTooLarge"));
      return;
    }

    if (!ACCEPTED_TYPES.includes(file.type)) {
      setErrorMessage(t("expenseFileType"));
      return;
    }

    setFile(file);
    setOriginalFilename(file.name);
    setFileSize(file.size);

    const reader = new FileReader();
    reader.onload = (e) => {
      const result = e.target?.result;
      if (typeof result === "string") {
        setImageData(result);
      }
    };
    reader.readAsDataURL(file);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    if (e.dataTransfer.files?.[0]) {
      handleFileProcess(e.dataTransfer.files[0]);
    }
  };

  const attemptClose = async () => {
    if (!imageData && !amount && !title) {
      finishDraft();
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
      finishDraft();
      onClose();
    }
  };

  const canSubmitStep2 = Boolean(
    parsedAmount > 0 &&
      categoryId &&
      !paidExceedsTotal &&
      (parsedPaid === 0 || payerAccountId),
  );

  const handleSubmit = async (e?: FormEvent) => {
    e?.preventDefault();
    if (!canSubmitStep2) return;

    const purchaseIso = new Date(`${purchaseDate}T12:00:00.000Z`).toISOString();
    const done = await submitState.run(() =>
      onSubmit({
        title: title.trim() || undefined,
        categoryId,
        amount: parsedAmount,
        // Only money actually paid becomes a ledger entry; zero stays unpaid.
        ...(parsedPaid > 0 ? { paidAmount: parsedPaid } : {}),
        ...(payerAccountId ? { payerAccountId } : {}),
        ...(receiverId ? { receiverId } : {}),
        ...(showDueDate && dueOn ? { dueOn } : {}),
        notes: notes.trim() || undefined,
        purchaseAt: purchaseIso,
        file: file ?? undefined,
      }),
    );
    if (done) {
      finishDraft();
      setComplete(true);
    }
  };

  const dialogSteps = [
    { id: "image", label: t("expenseImage") },
    {
      id: "details",
      label: t("expenseDetails"),
      parts: { total: 2, completed: isPageOpen ? 2 : 1 },
    },
  ];
  const dialogLabels = {
    close: t("close"),
    back: t("back"),
    steps: t("wizardSteps"),
  };
  const primaryAction =
    step === 1 && isPageOpen
      ? {
          label: t("back"),
          onClick: backFromPage,
        }
      : step === 0
        ? {
            label: imageData ? t("continue") : t("continueWithoutImage"),
            onClick: () => setStep(1),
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
        stepIndex={1}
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
        focusKey={`${step}-${pageKey}`}
        onBack={
          isPageOpen ? undefined : step === 1 ? () => setStep(0) : undefined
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
          <StepSection
            title={t("expenseImage")}
            subtitle={
              imageData ? t("uploadExpenseHint") : t("expensePhotoOptional")
            }
          >
            {errorMessage && (
              <div className="p-3 mb-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-medium flex items-center gap-2">
                <Icon name="warning" />
                <span>{errorMessage}</span>
              </div>
            )}

            {imageData ? (
              /* Attached image preview card - Minimal modern */
              <div className="space-y-4">
                <div className="p-4 rounded-2xl border border-border bg-card shadow-xs flex flex-col sm:flex-row items-center gap-4">
                  <button
                    type="button"
                    onClick={() => setShowFullPreview(true)}
                    className="relative w-28 sm:w-32 aspect-[3/4] rounded-xl bg-muted/40 border border-border overflow-hidden shrink-0 group shadow-xs cursor-pointer focus-visible:ring-2 focus-visible:ring-ring flex items-center justify-center"
                    title={t("viewFullImage")}
                  >
                    <img
                      src={imageData}
                      alt="Expense preview"
                      className="size-full object-contain p-1 group-hover:scale-105 transition-transform duration-200"
                    />
                    <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 flex items-center justify-center text-white transition-opacity">
                      <Icon name="search" className="size-5" />
                    </div>
                  </button>

                  <div className="flex-1 min-w-0 text-center sm:text-start space-y-2.5">
                    <div className="flex flex-wrap items-center justify-center sm:justify-start gap-2">
                      <Badge
                        variant="secondary"
                        className="text-xs px-2.5 py-0.5 bg-status-success/10 text-success-ink border-status-success/20 shrink-0 gap-1.5"
                      >
                        <span className="size-1.5 rounded-full bg-status-success" />
                        <span>{t("attachedBadge")}</span>
                      </Badge>
                      <span className="text-xs text-muted-foreground tabular-nums">
                        {formatFileSize(fileSize, locale, localizeDigits, t)}
                      </span>
                    </div>

                    <p className="text-xs text-muted-foreground">
                      {t("expenseAttached")}
                    </p>

                    <div className="flex flex-wrap items-center justify-center sm:justify-start gap-2 pt-1 text-xs">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => setShowFullPreview(true)}
                        className="h-8 gap-1.5 text-xs font-medium"
                      >
                        <Icon name="search" className="size-3.5" />
                        <span>{t("viewFullImage")}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        onClick={() => fileInputRef.current?.click()}
                        className="h-8 gap-1.5 text-xs font-medium"
                      >
                        <Icon name="plus" className="size-3.5" />
                        <span>{t("changeImage")}</span>
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => {
                          setImageData("");
                          setOriginalFilename("");
                          setFileSize(0);
                        }}
                        className="h-8 text-destructive hover:bg-destructive/10 text-xs font-medium"
                      >
                        <Icon name="close" className="size-3.5" />
                        <span>{t("removeImage")}</span>
                      </Button>
                    </div>
                  </div>
                </div>

                {/* AI Auto-fill Future Preparation Notice */}
                <div className="p-3.5 rounded-xl border border-border bg-card/60 flex items-center gap-3 text-xs text-muted-foreground">
                  <div className="size-8 rounded-lg bg-primary/10 text-primary flex items-center justify-center shrink-0">
                    <Icon name="info" />
                  </div>
                  <p className="m-0 leading-relaxed">{t("expenseOcrNotice")}</p>
                </div>

                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/png,application/pdf"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
                <input
                  ref={cameraInputRef}
                  type="file"
                  accept="image/jpeg,image/png"
                  capture="environment"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
              </div>
            ) : (
              /* Empty dropzone state */
              <div
                onDragOver={(e) => {
                  e.preventDefault();
                  setIsDragging(true);
                }}
                onDragLeave={() => setIsDragging(false)}
                onDrop={handleDrop}
                aria-label={t("uploadExpenseHint")}
                className={[
                  "w-full border-2 border-dashed rounded-2xl p-6 sm:p-10 text-center transition-all flex flex-col items-center justify-center bg-transparent",
                  isDragging
                    ? "border-primary bg-primary/10 scale-[0.99]"
                    : "border-border hover:border-primary/60 hover:bg-muted/30",
                ].join(" ")}
              >
                <input
                  ref={fileInputRef}
                  type="file"
                  accept="image/jpeg,image/png,application/pdf"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
                <input
                  ref={cameraInputRef}
                  type="file"
                  accept="image/jpeg,image/png"
                  capture="environment"
                  className="hidden"
                  onChange={(e) => {
                    if (e.target.files?.[0]) {
                      handleFileProcess(e.target.files[0]);
                    }
                  }}
                />
                <div className="size-14 rounded-2xl bg-primary/10 text-primary flex items-center justify-center mb-3 shadow-xs">
                  <Icon name="receipt" className="size-7" />
                </div>
                <h2 className="text-base sm:text-lg font-bold text-foreground m-0">
                  {t("uploadExpenseHint")}
                </h2>
                <p className="text-xs text-muted-foreground mt-1 max-w-sm">
                  {t("uploadFormatHint")}
                </p>
                <div className="mt-4 flex flex-wrap items-center justify-center gap-2.5">
                  <button
                    type="button"
                    onClick={() => cameraInputRef.current?.click()}
                    className="inline-flex items-center gap-2 px-4 py-2 bg-primary text-primary-foreground rounded-xl text-xs font-semibold shadow-xs hover:opacity-90 transition-opacity cursor-pointer"
                  >
                    <Icon name="camera" className="size-3.5" />
                    <span>{t("cameraTake")}</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => fileInputRef.current?.click()}
                    className="inline-flex items-center gap-2 px-4 py-2 bg-card border border-border text-foreground rounded-xl text-xs font-semibold shadow-xs hover:border-primary transition-colors cursor-pointer"
                  >
                    <Icon name="plus" className="size-3.5" />
                    <span>{t("uploadFile")}</span>
                  </button>
                </div>
              </div>
            )}
          </StepSection>
        )}

        {/* PAGE 2: FIELDS, OR A PICKER PAGE OPENED FROM ONE OF THEM */}
        {step === 1 &&
          (isCategoryPageOpen ? (
            <EntityPickerPage
              name="expense-category"
              title={t("expenseCategory")}
              searchPlaceholder={t("searchCategories")}
              query={categoryQuery}
              onQueryChange={setCategoryQuery}
              options={filteredCategories.map((cat: ExpenseCategory) => ({
                id: cat.id,
                label: locale === "fa" ? cat.name_fa : cat.name_en,
                description: locale === "fa" ? cat.name_en : cat.name_fa,
                icon: categoryIcons[cat.slug] || "receipt",
              }))}
              selectedId={categoryId}
              onSelect={(id) => {
                if (id) setCategoryId(id);
                closePages();
              }}
            />
          ) : isPayerPageOpen ? (
            <EntityPickerPage
              name="expense-payer"
              title={t("payer")}
              searchPlaceholder={t("searchBankAccounts")}
              query={payerQuery}
              onQueryChange={setPayerQuery}
              options={payerOptions}
              isLoading={payerList.isPending}
              isError={payerList.isError}
              selectedId={payerAccountId || null}
              onSelect={(id) => {
                setPayerAccountId(id ?? "");
                closePages();
              }}
              noneOption={parsedPaid > 0 ? undefined : { label: t("noPayer") }}
              addLabel={t("addBankAccount")}
              onAdd={() => setIsAddingPayer(true)}
              isAdding={isAddingPayer}
              addForm={
                <BankAccountCreateForm
                  onCancel={() => setIsAddingPayer(false)}
                  onCreated={(account) => {
                    setPayerAccountId(account.id);
                    closePages();
                  }}
                />
              }
            />
          ) : isReceiverPageOpen ? (
            <EntityPickerPage
              name="expense-receiver"
              title={t("receiver")}
              searchPlaceholder={t("searchReceivers")}
              query={receiverQuery}
              onQueryChange={setReceiverQuery}
              options={receiverOptions}
              isLoading={receiverList.isPending}
              isError={receiverList.isError}
              selectedId={receiverId || null}
              onSelect={(id) => {
                setReceiverId(id ?? "");
                closePages();
              }}
              noneOption={{ label: t("noReceiver") }}
              addLabel={t("addReceiver")}
              onAdd={() => setIsAddingReceiver(true)}
              isAdding={isAddingReceiver}
              addForm={
                <ReceiverCreateForm
                  onCancel={() => setIsAddingReceiver(false)}
                  onCreated={(receiver) => {
                    setReceiverId(receiver.id);
                    closePages();
                  }}
                />
              }
            />
          ) : (
            <StepSection
              title={t("expenseDetails")}
              subtitle={t("expensesSubtitle")}
            >
              {/* Top attached expense mini banner - Minimal modern */}
              {imageData && (
                <div className="p-2.5 px-3 rounded-xl border border-border bg-card/80 flex items-center justify-between gap-3 mb-4 shadow-2xs">
                  <div className="flex items-center gap-2.5 min-w-0">
                    <button
                      type="button"
                      onClick={() => setShowFullPreview(true)}
                      className="size-9 rounded-lg bg-muted border border-border overflow-hidden shrink-0 cursor-pointer hover:opacity-85 transition-opacity"
                      title={t("viewFullImage")}
                    >
                      <img
                        src={imageData}
                        alt="Thumbnail"
                        className="size-full object-cover"
                      />
                    </button>
                    <div className="flex flex-col min-w-0 text-start">
                      <span className="text-xs font-semibold text-foreground">
                        {t("expenseImage")}
                      </span>
                      <span className="text-[11px] text-muted-foreground tabular-nums">
                        {formatFileSize(fileSize, locale, localizeDigits, t)}
                      </span>
                    </div>
                  </div>
                  <button
                    type="button"
                    onClick={() => setShowFullPreview(true)}
                    className="text-xs text-primary hover:underline font-medium shrink-0 flex items-center gap-1 cursor-pointer"
                  >
                    <Icon name="search" className="size-3.5" />
                    <span>{t("viewFullImage")}</span>
                  </button>
                </div>
              )}

              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  handleSubmit();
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
                      <div className="flex items-center gap-1.5 text-[11px]">
                        <button
                          type="button"
                          onClick={() => setPurchaseDate(getTodayString())}
                          className={[
                            "min-h-11 px-1 hover:underline cursor-pointer",
                            purchaseDate === getTodayString()
                              ? "text-primary font-semibold"
                              : "text-muted-foreground",
                          ].join(" ")}
                        >
                          {t("today")}
                        </button>
                        <span className="text-muted-foreground/40">•</span>
                        <button
                          type="button"
                          onClick={() => setPurchaseDate(getYesterdayString())}
                          className={[
                            "min-h-11 px-1 hover:underline cursor-pointer",
                            purchaseDate === getYesterdayString()
                              ? "text-primary font-semibold"
                              : "text-muted-foreground",
                          ].join(" ")}
                        >
                          {t("yesterday")}
                        </button>
                      </div>
                    </div>
                    <WheelDatePicker
                      placeholder={t("expenseDate")}
                      value={purchaseDate}
                      onValueChange={setPurchaseDate}
                      className="w-full"
                    />
                  </div>

                  <div className="flex flex-col gap-1.5">
                    <label
                      htmlFor="wizard-expense-category"
                      className="text-xs font-semibold text-foreground"
                    >
                      <span>{t("expenseCategory")}</span>
                      <span className="text-destructive ms-1">*</span>
                    </label>
                    <EntityPickerTrigger
                      id="wizard-expense-category"
                      icon={
                        categoryIcons[selectedCategory?.slug || ""] || "receipt"
                      }
                      label={
                        selectedCategory
                          ? locale === "fa"
                            ? selectedCategory.name_fa
                            : selectedCategory.name_en
                          : undefined
                      }
                      placeholder={t("expenseCategory")}
                      ariaRequired
                      onClick={() => {
                        setCategoryQuery("");
                        setIsCategoryPageOpen(true);
                      }}
                    />
                  </div>
                </div>

                {/* Title */}
                <div className="space-y-1.5">
                  <label
                    htmlFor="wizard-expense-title"
                    className="text-xs font-semibold text-foreground"
                  >
                    {t("expenseTitle")}
                  </label>
                  <input
                    id="wizard-expense-title"
                    type="text"
                    value={title}
                    onChange={(e) => setTitle(e.target.value)}
                    placeholder={t("titlePlaceholder")}
                    className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary transition-all"
                    maxLength={30}
                  />
                </div>

                {/* Total and payer */}
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                  <div className="flex flex-col gap-1.5">
                    <label
                      htmlFor="wizard-expense-amount"
                      className="text-xs font-semibold text-foreground"
                    >
                      <span>{t("amount")}</span>
                      <span className="text-destructive ms-1">*</span>
                    </label>
                    <PriceInput
                      id="wizard-expense-amount"
                      value={amount}
                      onValueChange={setAmount}
                      unitLabel={t("toman")}
                      locale={locale}
                      placeholder={localizeDigits("0")}
                      aria-required="true"
                      className="h-10 text-xs sm:text-sm rounded-lg border-border bg-card text-foreground font-semibold"
                    />
                  </div>

                  <div className="flex flex-col gap-1.5">
                    <label
                      htmlFor="wizard-expense-payer"
                      className="text-xs font-semibold text-foreground"
                    >
                      {t("payer")}
                    </label>
                    <EntityPickerTrigger
                      id="wizard-expense-payer"
                      icon="user"
                      label={selectedPayer?.holderName}
                      placeholder={t("selectPayer")}
                      onClick={() => {
                        setPayerQuery("");
                        setIsPayerPageOpen(true);
                      }}
                    />
                    {parsedPaid > 0 && !payerAccountId && (
                      <p className="text-xs text-destructive">
                        {t("expensePayerRequired")}
                      </p>
                    )}
                  </div>
                </div>

                {/* Receiver and paid amount */}
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                  <div className="flex flex-col gap-1.5">
                    <label
                      htmlFor="wizard-expense-receiver"
                      className="text-xs font-semibold text-foreground"
                    >
                      {t("receiver")}
                    </label>
                    <EntityPickerTrigger
                      id="wizard-expense-receiver"
                      icon="users"
                      label={selectedReceiver?.name}
                      placeholder={t("selectReceiver")}
                      onClick={() => {
                        setReceiverQuery("");
                        setIsReceiverPageOpen(true);
                      }}
                    />
                  </div>

                  <div className="flex flex-col gap-1.5">
                    <label
                      htmlFor="wizard-expense-paid"
                      className="text-xs font-semibold text-foreground"
                    >
                      {t("expensePaid")}
                    </label>
                    <PriceInput
                      id="wizard-expense-paid"
                      value={paidDigits}
                      onValueChange={(digits) => {
                        setPaidAll(false);
                        setPaidAmount(digits);
                      }}
                      unitLabel={t("toman")}
                      locale={locale}
                      placeholder={localizeDigits("0")}
                      aria-invalid={paidExceedsTotal || undefined}
                      className="h-10 text-xs sm:text-sm rounded-lg border-border bg-card text-foreground font-semibold"
                    />
                    {paidExceedsTotal && (
                      <p role="alert" className="text-xs text-destructive">
                        {t("expensePaidExceedsTotal")}
                      </p>
                    )}
                    <div className="flex min-h-11 items-center gap-2">
                      <Checkbox
                        id="wizard-expense-paid-all"
                        checked={paidAll}
                        onCheckedChange={(checked) => {
                          const next = checked === true;
                          // Unchecking keeps the figure on screen as the typed value.
                          setPaidAmount(next ? amount : paidDigits);
                          setPaidAll(next);
                        }}
                      />
                      <label
                        htmlFor="wizard-expense-paid-all"
                        className="text-xs font-medium text-foreground cursor-pointer"
                      >
                        {t("paidInFull")}
                      </label>
                    </div>
                  </div>
                </div>

                {/* Due date only while money is still owed */}
                {showDueDate && (
                  <div className="flex flex-col gap-1.5">
                    <span className="text-xs font-semibold text-foreground">
                      {t("expenseDueDate")}
                    </span>
                    <DatePicker
                      placeholder={t("expenseDueDate")}
                      value={dueOn}
                      onValueChange={setDueOn}
                      clearable
                      onClear={() => setDueOn("")}
                      className="w-full"
                    />
                  </div>
                )}

                {/* Notes */}
                <div className="space-y-1.5">
                  <label
                    htmlFor="wizard-expense-notes"
                    className="text-xs font-semibold text-foreground"
                  >
                    {t("expenseNotes")}
                  </label>
                  <textarea
                    id="wizard-expense-notes"
                    rows={2}
                    value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder={t("notesPlaceholder")}
                    className="w-full p-2.5 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary resize-none"
                  />
                </div>
              </form>
            </StepSection>
          ))}
      </ProgressiveDialog>

      {/* Full Image Preview Modal Lightbox */}
      <Dialog open={showFullPreview} onOpenChange={setShowFullPreview}>
        <DialogContent className="max-w-3xl w-full p-4 rounded-2xl bg-card border border-border">
          <DialogHeader className="pb-2 border-b border-border text-start">
            <DialogTitle className="text-base font-semibold text-foreground">
              {t("expenseImage")}
            </DialogTitle>
            <DialogDescription className="sr-only">
              {t("expenseImage")}
            </DialogDescription>
          </DialogHeader>
          {imageData && (
            <div className="overflow-auto p-2 flex items-center justify-center max-h-[75vh]">
              <img
                src={imageData}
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
