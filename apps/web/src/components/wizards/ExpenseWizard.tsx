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
  Input,
  ProgressiveDialog,
} from "@manovaspace/ui";
import { Textarea, WheelDatePicker } from "@manovaspace/ui/experimental";
import { type FormEvent, useEffect, useMemo, useRef, useState } from "react";
import {
  type ExpenseCategory,
  useExpenseCategories,
} from "../../lib/data/expense-categories";
import {
  accountRefEnding,
  type FinanceAccount,
  useCreateFinanceAccount,
  useFinanceAccounts,
} from "../../lib/data/finance-accounts";
import {
  type Provider,
  useCreateProvider,
  useProviders,
} from "../../lib/data/providers";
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
import { OptionalWheelDatePicker } from "../OptionalWheelDatePicker";
import { PriceInput } from "../PriceInput";
import {
  type EntityPickerOption,
  EntityPickerSheet,
  EntityPickerTrigger,
} from "./EntityPicker";
import {
  FinanceAccountForm,
  PartyFormFooter,
  ProviderForm,
} from "./ExpensePartyForms";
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
  const categoriesQuery = useExpenseCategories();
  const categories = categoriesQuery.data ?? [];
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
  const [accountId, setAccountId] = useState<string>(
    initialDraft?.accountId ?? "",
  );
  const [providerId, setProviderId] = useState<string>(
    initialDraft?.providerId ?? "",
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
  const [isAccountPageOpen, setIsAccountPageOpen] = useState(false);
  const [accountQuery, setAccountQuery] = useState("");
  const [isAddingAccount, setIsAddingAccount] = useState(false);
  const [accountCanSave, setAccountCanSave] = useState(false);
  const [isProviderPageOpen, setIsProviderPageOpen] = useState(false);
  const [providerQuery, setProviderQuery] = useState("");
  const [isAddingProvider, setIsAddingProvider] = useState(false);
  const [providerCanSave, setProviderCanSave] = useState(false);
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
    accountId,
    providerId,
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
    accountId,
    providerId,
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

  // Account and provider lists: the full list drives the field labels and the
  // unfiltered page; a typed search asks the server for matching rows only.
  const accountAll = useFinanceAccounts();
  const accountSearch = useDebouncedValue(
    accountQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const accountSearched = useFinanceAccounts({
    q: accountSearch,
    enabled: accountSearch !== "",
  });
  const accountList = accountSearch ? accountSearched : accountAll;
  const providerAll = useProviders();
  const providerSearch = useDebouncedValue(
    providerQuery,
    PICKER_SEARCH_DELAY_MS,
  ).trim();
  const providerSearched = useProviders({
    q: providerSearch,
    enabled: providerSearch !== "",
  });
  const providerList = providerSearch ? providerSearched : providerAll;
  const createAccount = useCreateFinanceAccount();
  const createProvider = useCreateProvider();

  const selectedCategory =
    categories.find((cat) => cat.id === categoryId) || categories[0];
  const selectedAccount: FinanceAccount | undefined = accountAll.data?.find(
    (account) => account.id === accountId,
  );
  const selectedProvider: Provider | undefined = providerAll.data?.find(
    (provider) => provider.id === providerId,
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

  const accountOptions: EntityPickerOption[] = (accountList.data ?? []).map(
    (account) => ({
      id: account.id,
      label: account.holderName,
      description: [
        account.bankName,
        account.accountRef
          ? `${t("accountEndingIn")} ${localizeDigits(accountRefEnding(account.accountRef))}`
          : "",
      ]
        .filter(Boolean)
        .join(" · "),
      icon: "user",
    }),
  );
  const providerOptions: EntityPickerOption[] = (providerList.data ?? []).map(
    (provider) => ({
      id: provider.id,
      label: provider.name,
      description: [
        provider.description,
        provider.phone ? localizeDigits(provider.phone) : "",
      ]
        .filter(Boolean)
        .join(" · "),
      icon: "users",
    }),
  );

  // Each picker is a bottom sheet over the form; closing one resets its add form.
  function closePickers() {
    setIsCategoryPageOpen(false);
    setIsAccountPageOpen(false);
    setIsAddingAccount(false);
    setIsProviderPageOpen(false);
    setIsAddingProvider(false);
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
      (parsedPaid === 0 || accountId),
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
        ...(accountId ? { accountId } : {}),
        ...(providerId ? { providerId } : {}),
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
        onBack={step === 1 ? () => setStep(0) : undefined}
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
            subtitle={imageData ? undefined : t("expensePhotoOptional")}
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

        {/* PAGE 2: FIELDS. Pickers open as sheets over this form. */}
        {step === 1 && (
          <StepSection title={t("expenseDetails")}>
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
                <Input
                  id="wizard-expense-title"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  placeholder={t("titlePlaceholder")}
                  className="min-h-11 text-xs sm:text-sm rounded-lg"
                  maxLength={30}
                />
              </div>

              {/* Total and account */}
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
                    className="text-xs sm:text-sm rounded-lg border-border bg-card text-foreground font-semibold"
                  />
                </div>

                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="wizard-expense-account"
                    className="text-xs font-semibold text-foreground"
                  >
                    {t("expenseAccount")}
                  </label>
                  <EntityPickerTrigger
                    id="wizard-expense-account"
                    icon="user"
                    label={selectedAccount?.holderName}
                    placeholder={t("selectAccount")}
                    onClick={() => {
                      setAccountQuery("");
                      setIsAccountPageOpen(true);
                    }}
                  />
                  {parsedPaid > 0 && !accountId && (
                    <p className="text-xs text-destructive">
                      {t("expenseAccountRequired")}
                    </p>
                  )}
                </div>
              </div>

              {/* Provider and paid amount */}
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="wizard-expense-provider"
                    className="text-xs font-semibold text-foreground"
                  >
                    {t("provider")}
                  </label>
                  <EntityPickerTrigger
                    id="wizard-expense-provider"
                    icon="users"
                    label={selectedProvider?.name}
                    placeholder={t("selectProvider")}
                    onClick={() => {
                      setProviderQuery("");
                      setIsProviderPageOpen(true);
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
                    disabled={paidAll}
                    aria-invalid={paidExceedsTotal || undefined}
                    className="text-xs sm:text-sm rounded-lg border-border bg-card text-foreground font-semibold"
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
                  <OptionalWheelDatePicker
                    placeholder={t("expenseDueDate")}
                    value={dueOn}
                    onChange={setDueOn}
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
                <Textarea
                  id="wizard-expense-notes"
                  rows={2}
                  value={notes}
                  onChange={(e) => setNotes(e.target.value)}
                  placeholder={t("notesPlaceholder")}
                  className="text-xs sm:text-sm resize-none"
                />
              </div>
            </form>
          </StepSection>
        )}
      </ProgressiveDialog>

      <EntityPickerSheet
        open={isCategoryPageOpen}
        onClose={closePickers}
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
          closePickers();
        }}
        isLoading={categoriesQuery.isLoading}
        isError={categoriesQuery.isError}
        onRetry={() => void categoriesQuery.refetch()}
      />
      <EntityPickerSheet
        open={isAccountPageOpen}
        onClose={closePickers}
        title={t("expenseAccount")}
        searchPlaceholder={t("searchFinanceAccounts")}
        query={accountQuery}
        onQueryChange={setAccountQuery}
        options={accountOptions}
        isLoading={accountList.isPending}
        isError={accountList.isError}
        onRetry={() => void accountList.refetch()}
        selectedId={accountId || null}
        onSelect={(id) => {
          setAccountId(id ?? "");
          closePickers();
        }}
        noneOption={parsedPaid > 0 ? undefined : { label: t("noAccount") }}
        addLabel={t("addFinanceAccount")}
        onAdd={() => setIsAddingAccount(true)}
        isAdding={isAddingAccount}
        addForm={
          <>
            <FinanceAccountForm
              formId="wizard-account-form"
              idPrefix="wizard-account"
              pending={createAccount.isPending}
              onCanSaveChange={setAccountCanSave}
              onSubmit={async (input) => {
                const created = await createAccount.mutateAsync(input);
                setAccountId(created.id);
                closePickers();
              }}
            />
            <div className="mt-3 flex items-center gap-2 [&>button]:flex-1">
              <PartyFormFooter
                formId="wizard-account-form"
                submitLabel={t("save")}
                disabled={!accountCanSave || createAccount.isPending}
                onCancel={() => setIsAddingAccount(false)}
              />
            </div>
          </>
        }
      />
      <EntityPickerSheet
        open={isProviderPageOpen}
        onClose={closePickers}
        title={t("provider")}
        searchPlaceholder={t("searchProviders")}
        query={providerQuery}
        onQueryChange={setProviderQuery}
        options={providerOptions}
        isLoading={providerList.isPending}
        isError={providerList.isError}
        onRetry={() => void providerList.refetch()}
        selectedId={providerId || null}
        onSelect={(id) => {
          setProviderId(id ?? "");
          closePickers();
        }}
        noneOption={{ label: t("noProvider") }}
        addLabel={t("addProvider")}
        onAdd={() => setIsAddingProvider(true)}
        isAdding={isAddingProvider}
        addForm={
          <>
            <ProviderForm
              formId="wizard-provider-form"
              idPrefix="wizard-provider"
              pending={createProvider.isPending}
              onCanSaveChange={setProviderCanSave}
              onSubmit={async (input) => {
                const created = await createProvider.mutateAsync(input);
                setProviderId(created.id);
                closePickers();
              }}
            />
            <div className="mt-3 flex items-center gap-2 [&>button]:flex-1">
              <PartyFormFooter
                formId="wizard-provider-form"
                submitLabel={t("save")}
                disabled={!providerCanSave || createProvider.isPending}
                onCancel={() => setIsAddingProvider(false)}
              />
            </div>
          </>
        }
      />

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
