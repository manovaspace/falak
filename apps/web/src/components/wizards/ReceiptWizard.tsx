"use client";

import {
  Badge,
  Button,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  ProgressiveDialog,
  SelectableOptionCard,
} from "@manovaspace/ui";
import { type FormEvent, useRef, useState } from "react";
import { type Locale, useI18n } from "../../lib/i18n";
import {
  RECEIPT_CATEGORIES,
  type ReceiptCategory,
  type ReceiptDraft,
} from "../../lib/store";
import { useDialog } from "../Dialog";
import Icon, { type IconName } from "../Icon";
import { PriceInput } from "../PriceInput";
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

const quickTitleSuggestions: Record<Locale, string[]> = {
  fa: [
    "سینه مرغ تازه",
    "روغن سرخ‌کردنی",
    "جعبه و پاکت بیرون‌بر",
    "سیب‌زمینی منجمد",
    "سبزیجات و صیفی‌جات",
  ],
  en: [
    "Fresh chicken",
    "Frying oil",
    "Takeaway packaging",
    "Frozen fries",
    "Fresh produce",
  ],
};

const quickAmountIncrements = [100000, 500000, 1000000, 5000000];

const categoryIcons: Record<string, IconName> = {
  ingredients: "box",
  produce: "arrowIn",
  packaging: "box",
  equipment: "settings",
  utilities: "chart",
  other: "more",
};

function formatFileSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

export type ReceiptWizardProps = {
  onSubmit: (draft: ReceiptDraft) => Promise<void>;
  onClose: () => void;
};

export function ReceiptWizard({ onSubmit, onClose }: ReceiptWizardProps) {
  const { locale, t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const cameraInputRef = useRef<HTMLInputElement>(null);

  // Step 0: Receipt Image, Step 1: Fields
  const [step, setStep] = useState(0);
  const [complete, setComplete] = useState(false);

  // Image data
  const [imageData, setImageData] = useState<string>("");
  const [_originalFilename, setOriginalFilename] = useState<string>("");
  const [fileSize, setFileSize] = useState<number>(0);

  // Field data
  const [amount, setAmount] = useState<string>("");
  const [categoryId, setCategoryId] = useState<string>(
    RECEIPT_CATEGORIES[0]?.id || "",
  );
  const [title, setTitle] = useState<string>("");
  const [purchaseDate, setPurchaseDate] = useState<string>(getTodayString());
  const [paymentChoice, setPaymentChoice] = useState<"paid" | "later">("paid");
  const [dueOn, setDueOn] = useState<string>("");
  const [file, setFile] = useState<File | null>(null);
  const submitState = useSubmitState();
  const [notes, setNotes] = useState<string>("");

  const [isDragging, setIsDragging] = useState(false);
  const [showFullPreview, setShowFullPreview] = useState(false);
  const [isCategoryModalOpen, setIsCategoryModalOpen] = useState(false);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);

  const selectedCategory =
    RECEIPT_CATEGORIES.find((cat) => cat.id === categoryId) ||
    RECEIPT_CATEGORIES[0];

  const handleFileProcess = (file: File) => {
    setErrorMessage(null);
    if (file.size > MAX_FILE_BYTES) {
      setErrorMessage(t("receiptFileTooLarge"));
      return;
    }

    if (!ACCEPTED_TYPES.includes(file.type)) {
      setErrorMessage(t("receiptFileType"));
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

  const handleAmountIncrement = (delta: number) => {
    const currentNum = Number.parseInt(amount.replace(/\D/g, ""), 10) || 0;
    setAmount(String(currentNum + delta));
  };

  const attemptClose = async () => {
    if (!imageData && !amount && !title) {
      onClose();
      return;
    }
    const accepted = await dialog.confirm({
      title: t("exitTitle"),
      body: t("exitBody"),
      confirmLabel: t("exit"),
      tone: "danger",
    });
    if (accepted) onClose();
  };

  const parsedAmount = Number.parseInt(amount.replace(/\D/g, ""), 10);
  const canSubmitStep2 = Boolean(
    parsedAmount && parsedAmount > 0 && categoryId,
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
        // "Paid now" records the whole amount as the first ledger entry.
        ...(paymentChoice === "paid" ? { paidAmount: parsedAmount } : {}),
        ...(paymentChoice === "later" && dueOn ? { dueOn } : {}),
        notes: notes.trim() || undefined,
        purchaseAt: purchaseIso,
        file: file ?? undefined,
      }),
    );
    if (done) setComplete(true);
  };

  const dialogSteps = [
    { id: "image", label: t("receiptImage") },
    { id: "details", label: t("receiptDetails") },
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
        title={t("receiptAction")}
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
        title={t("receiptAction")}
        steps={dialogSteps}
        stepIndex={step}
        progress="segments"
        onBack={() => setStep(0)}
        primaryAction={primaryAction}
        error={submitState.error || null}
        labels={dialogLabels}
      >
        {/* PAGE 1: RECEIPT IMAGE */}
        {step === 0 && (
          <StepSection
            title={t("receiptImage")}
            subtitle={
              imageData ? t("uploadReceiptHint") : t("receiptPhotoOptional")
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
                      alt="Receipt preview"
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
                        className="text-xs px-2.5 py-0.5 bg-status-success/10 text-status-success border-status-success/20 shrink-0 gap-1.5"
                      >
                        <span className="size-1.5 rounded-full bg-status-success" />
                        <span>{t("attachedBadge")}</span>
                      </Badge>
                      <span className="text-xs text-muted-foreground font-mono">
                        {formatFileSize(fileSize)}
                      </span>
                    </div>

                    <p className="text-xs text-muted-foreground">
                      {t("receiptAttached")}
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
                  <p className="m-0 leading-relaxed">{t("receiptOcrNotice")}</p>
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
                aria-label={t("uploadReceiptHint")}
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
                  {t("uploadReceiptHint")}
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

        {/* PAGE 2: FIELDS */}
        {step === 1 && (
          <StepSection
            title={t("receiptDetails")}
            subtitle={t("receiptsSubtitle")}
          >
            {/* Top attached receipt mini banner - Minimal modern */}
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
                      {t("receiptImage")}
                    </span>
                    <span className="text-[11px] text-muted-foreground font-mono">
                      {formatFileSize(fileSize)}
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
              {/* Category and Amount Grid */}
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="wizard-receipt-category"
                    className="text-xs font-semibold text-foreground"
                  >
                    <span>{t("receiptCategory")}</span>
                    <span className="text-destructive ms-1">*</span>
                  </label>

                  {/* Category Trigger Button (opens modal sheet) */}
                  <button
                    id="wizard-receipt-category"
                    type="button"
                    onClick={() => setIsCategoryModalOpen(true)}
                    className="h-10 px-3 flex items-center justify-between rounded-lg border border-border bg-card text-foreground hover:border-primary/50 text-xs sm:text-sm font-medium transition-colors cursor-pointer text-start focus-visible:ring-2 focus-visible:ring-ring"
                  >
                    <div className="flex items-center gap-2 min-w-0">
                      <div className="size-5 rounded bg-primary/10 text-primary flex items-center justify-center shrink-0">
                        <Icon
                          name={
                            categoryIcons[selectedCategory?.slug || ""] ||
                            "receipt"
                          }
                          className="size-3"
                        />
                      </div>
                      <span className="truncate">
                        {selectedCategory?.name[locale]}
                      </span>
                    </div>
                    <div className="flex items-center gap-1 text-muted-foreground shrink-0">
                      <span className="text-[11px] text-muted-foreground hidden sm:inline">
                        {t("change")}
                      </span>
                      <Icon name="chevron" className="size-4" />
                    </div>
                  </button>

                  {/* 1-Tap Quick Category Pills */}
                  <div className="flex flex-wrap items-center gap-1 pt-0.5">
                    {RECEIPT_CATEGORIES.map((cat: ReceiptCategory) => {
                      const isSelected = categoryId === cat.id;
                      return (
                        <button
                          key={cat.id}
                          type="button"
                          onClick={() => setCategoryId(cat.id)}
                          className={`px-2 py-0.5 rounded-md text-[11px] font-medium transition-all cursor-pointer ${
                            isSelected
                              ? "bg-primary text-primary-foreground font-semibold shadow-xs"
                              : "bg-muted/70 hover:bg-muted text-muted-foreground hover:text-foreground"
                          }`}
                        >
                          {cat.name[locale]}
                        </button>
                      );
                    })}
                  </div>
                </div>

                <div className="flex flex-col gap-1.5">
                  <label
                    htmlFor="wizard-receipt-amount"
                    className="text-xs font-semibold text-foreground"
                  >
                    <span>{t("amount")}</span>
                    <span className="text-destructive ms-1">*</span>
                  </label>
                  <PriceInput
                    id="wizard-receipt-amount"
                    value={amount}
                    onValueChange={setAmount}
                    unitLabel={t("toman")}
                    locale={locale}
                    placeholder={localizeDigits("0")}
                    className="h-10 text-xs sm:text-sm rounded-lg border-border bg-card text-foreground font-semibold"
                  />
                </div>
              </div>

              {/* Quick Amount Addition Chips */}
              <div className="flex flex-wrap items-center gap-1.5 pt-0.5">
                <span className="text-[11px] text-muted-foreground">
                  {t("quickAdd")}
                </span>
                {quickAmountIncrements.map((increment) => {
                  const label = `+${localizeDigits(String(increment / 1000))}${t("thousandUnit")}`;
                  return (
                    <button
                      key={increment}
                      type="button"
                      onClick={() => handleAmountIncrement(increment)}
                      className="px-2 py-0.5 rounded-md bg-muted hover:bg-primary/10 text-foreground hover:text-primary text-[11px] font-medium transition-colors cursor-pointer"
                    >
                      {label}
                    </button>
                  );
                })}
              </div>

              {/* Payment choice: settled now, or later with an optional due date */}
              <div className="space-y-1.5">
                <span className="text-xs font-semibold text-foreground">
                  {t("paymentStatus")}
                </span>
                <div className="flex flex-wrap items-center gap-1">
                  {(
                    [
                      { value: "paid", label: t("receiptPaidNow") },
                      { value: "later", label: t("receiptPayLater") },
                    ] as const
                  ).map((choice) => {
                    const isSelected = paymentChoice === choice.value;
                    return (
                      <button
                        key={choice.value}
                        type="button"
                        aria-pressed={isSelected}
                        onClick={() => {
                          setPaymentChoice(choice.value);
                          if (choice.value === "paid") setDueOn("");
                        }}
                        className={`px-2 py-0.5 rounded-md text-[11px] font-medium transition-all cursor-pointer ${
                          isSelected
                            ? "bg-primary text-primary-foreground font-semibold shadow-xs"
                            : "bg-muted/70 hover:bg-muted text-muted-foreground hover:text-foreground"
                        }`}
                      >
                        {choice.label}
                      </button>
                    );
                  })}
                </div>
                {paymentChoice === "later" && (
                  <div className="flex flex-col gap-1.5 pt-1">
                    <label
                      htmlFor="wizard-receipt-due-date"
                      className="text-xs font-semibold text-foreground"
                    >
                      {t("receiptDueDate")}
                    </label>
                    <input
                      id="wizard-receipt-due-date"
                      type="date"
                      value={dueOn}
                      onChange={(e) => setDueOn(e.target.value)}
                      className="h-10 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground focus:outline-none focus:border-primary"
                    />
                  </div>
                )}
              </div>

              {/* Title with Quick Suggestions */}
              <div className="space-y-1.5">
                <label
                  htmlFor="wizard-receipt-title"
                  className="text-xs font-semibold text-foreground"
                >
                  {t("receiptTitle")}
                </label>
                <input
                  id="wizard-receipt-title"
                  type="text"
                  value={title}
                  onChange={(e) => setTitle(e.target.value)}
                  placeholder={t("titlePlaceholder")}
                  className="w-full h-10 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary transition-all"
                />
                <div className="flex flex-wrap gap-1.5 pt-1">
                  {quickTitleSuggestions[locale].map((sugg) => (
                    <button
                      key={sugg}
                      type="button"
                      onClick={() => setTitle(sugg)}
                      className="px-2 py-0.5 rounded-md bg-muted hover:bg-primary/10 text-muted-foreground hover:text-foreground text-[11px] transition-colors cursor-pointer"
                    >
                      {sugg}
                    </button>
                  ))}
                </div>
              </div>

              {/* Purchase date */}
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
                <div className="flex flex-col gap-1.5">
                  <div className="flex items-center justify-between">
                    <label
                      htmlFor="wizard-receipt-date"
                      className="text-xs font-semibold text-foreground"
                    >
                      {t("receiptDate")}
                    </label>
                    <div className="flex items-center gap-1.5 text-[11px]">
                      <button
                        type="button"
                        onClick={() => setPurchaseDate(getTodayString())}
                        className={[
                          "hover:underline cursor-pointer",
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
                          "hover:underline cursor-pointer",
                          purchaseDate === getYesterdayString()
                            ? "text-primary font-semibold"
                            : "text-muted-foreground",
                        ].join(" ")}
                      >
                        {t("yesterday")}
                      </button>
                    </div>
                  </div>
                  <input
                    id="wizard-receipt-date"
                    type="date"
                    value={purchaseDate}
                    onChange={(e) => setPurchaseDate(e.target.value)}
                    className="h-10 px-3 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground focus:outline-none focus:border-primary"
                  />
                </div>
              </div>

              {/* Notes */}
              <div className="space-y-1.5">
                <label
                  htmlFor="wizard-receipt-notes"
                  className="text-xs font-semibold text-foreground"
                >
                  {t("receiptNotes")}
                </label>
                <textarea
                  id="wizard-receipt-notes"
                  rows={2}
                  value={notes}
                  onChange={(e) => setNotes(e.target.value)}
                  placeholder={t("notesPlaceholder")}
                  className="w-full p-2.5 text-xs sm:text-sm rounded-lg border border-border bg-card text-foreground placeholder:text-muted-foreground focus:outline-none focus:border-primary resize-none"
                />
              </div>
            </form>
          </StepSection>
        )}
      </ProgressiveDialog>

      {/* Full Image Preview Modal Lightbox */}
      <Dialog open={showFullPreview} onOpenChange={setShowFullPreview}>
        <DialogContent className="max-w-3xl w-full p-4 rounded-2xl bg-card border border-border">
          <DialogHeader className="pb-2 border-b border-border text-start">
            <DialogTitle className="text-base font-semibold text-foreground">
              {t("receiptImage")}
            </DialogTitle>
            <DialogDescription className="sr-only">
              {t("receiptImage")}
            </DialogDescription>
          </DialogHeader>
          {imageData && (
            <div className="overflow-auto p-2 flex items-center justify-center max-h-[75vh]">
              <img
                src={imageData}
                alt="Full receipt"
                className="max-h-[70vh] w-auto object-contain rounded-lg"
              />
            </div>
          )}
        </DialogContent>
      </Dialog>

      {/* Category Selection Modal Sheet */}
      <Dialog open={isCategoryModalOpen} onOpenChange={setIsCategoryModalOpen}>
        <DialogContent className="max-w-md w-full p-4 sm:p-6 rounded-2xl bg-card border border-border">
          <DialogHeader className="pb-3 border-b border-border text-start">
            <DialogTitle className="text-base font-bold text-foreground">
              {t("receiptCategory")}
            </DialogTitle>
            <DialogDescription className="text-xs text-muted-foreground">
              {t("receiptCategoryHint")}
            </DialogDescription>
          </DialogHeader>

          <div className="space-y-2 py-3 max-h-[60vh] overflow-y-auto">
            {RECEIPT_CATEGORIES.map((cat: ReceiptCategory) => {
              const isSelected = categoryId === cat.id;
              const iconName = categoryIcons[cat.slug] || "receipt";
              return (
                <SelectableOptionCard
                  key={cat.id}
                  name="receipt-category"
                  value={cat.id}
                  selected={isSelected}
                  onSelect={() => {
                    setCategoryId(cat.id);
                    setIsCategoryModalOpen(false);
                  }}
                  label={cat.name[locale]}
                  description={locale === "fa" ? cat.name.en : cat.name.fa}
                  icon={
                    <div className="size-8 rounded-lg bg-primary/10 text-primary flex items-center justify-center shrink-0">
                      <Icon name={iconName} className="size-4" />
                    </div>
                  }
                />
              );
            })}
          </div>
        </DialogContent>
      </Dialog>
    </>
  );
}

export default ReceiptWizard;
