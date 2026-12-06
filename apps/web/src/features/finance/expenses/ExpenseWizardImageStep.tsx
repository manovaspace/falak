import { Button } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { StepSection } from "../../../components/wizards/StepContent";
import type {
  CreateEntryKind,
  entryFieldVisibility,
} from "../../../lib/entry-rules";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import {
  EntryExtraAttachmentsPanel,
  EntryTypeSelector,
} from "./EntryWizardSections";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

/** Step 1 of the wizard: the receipt image, its extra attachments and the entry type. */
export function ExpenseWizardImageStep({
  entryType,
  allowedEntryTypes,
  onEntryTypeChange,
  hasImage,
  previewUrl,
  fileSize,
  vis,
  receipt,
}: {
  entryType: CreateEntryKind;
  allowedEntryTypes: CreateEntryKind[];
  onEntryTypeChange: (next: CreateEntryKind) => void;
  hasImage: boolean;
  previewUrl: string;
  fileSize: number;
  vis: ReturnType<typeof entryFieldVisibility>;
  receipt: ExpenseWizardReceipt;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const {
    fileInputRef,
    cameraInputRef,
    errorMessage,
    setShowFullPreview,
    handleFileProcess,
    isDragging,
    setIsDragging,
    handleDrop,
    removeImage,
    primaryAttachmentKind,
    setPrimaryAttachmentKind,
    primaryAttachmentCaption,
    setPrimaryAttachmentCaption,
    extraAttachments,
    setExtraAttachments,
  } = receipt;

  return (
    <StepSection
      title={t("expenseImage")}
      subtitle={hasImage ? undefined : t("expensePhotoOptional")}
    >
      <EntryTypeSelector
        value={entryType}
        allowedTypes={allowedEntryTypes}
        onChange={onEntryTypeChange}
      />
      {errorMessage && (
        <div className="p-3 mb-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-medium flex items-center gap-2">
          <Icon name="warning" />
          <span>{errorMessage}</span>
        </div>
      )}

      {hasImage ? (
        /* Attached image preview card - Minimal modern */
        <div className="space-y-4">
          <div className="p-4 rounded-2xl border border-border bg-card shadow-xs flex flex-col sm:flex-row items-center gap-4">
            <button
              type="button"
              onClick={() => setShowFullPreview(true)}
              className="relative w-28 sm:w-32 aspect-3/4 rounded-xl bg-muted/40 border border-border overflow-hidden shrink-0 group shadow-xs cursor-pointer focus-visible:ring-2 focus-visible:ring-ring flex items-center justify-center"
              title={t("viewFullImage")}
            >
              {previewUrl ? (
                <img
                  src={previewUrl}
                  alt="Expense preview"
                  className="size-full object-contain p-1 group-hover:scale-105 transition-transform duration-200"
                />
              ) : (
                <Icon name="receipt" className="size-8 text-muted-foreground" />
              )}
              <div className="absolute inset-0 bg-black/40 opacity-0 group-hover:opacity-100 flex items-center justify-center text-white transition-opacity">
                <Icon name="search" className="size-5" />
              </div>
            </button>

            <div className="flex-1 min-w-0 text-center sm:text-start space-y-2.5">
              <div className="flex flex-wrap items-center justify-center sm:justify-start gap-2">
                <span className="inline-flex items-center rounded-full border border-status-success/20 bg-status-success/10 px-2.5 py-0.5 text-xs font-medium text-success-ink shrink-0 gap-1.5">
                  <span className="size-1.5 rounded-full bg-status-success" />
                  <span>{t("attachedBadge")}</span>
                </span>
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
                >
                  <Icon name="search" className="size-3.5" />
                  <span>{t("viewFullImage")}</span>
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  onClick={() => fileInputRef.current?.click()}
                >
                  <Icon name="plus" className="size-3.5" />
                  <span>{t("changeImage")}</span>
                </Button>
                <Button
                  type="button"
                  variant="destructive"
                  size="sm"
                  onClick={removeImage}
                >
                  <Icon name="close" className="size-3.5" />
                  <span>{t("removeImage")}</span>
                </Button>
              </div>
            </div>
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
              ? "border-primary bg-primary/10 scale-99"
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
            <Button
              type="button"
              onClick={() => cameraInputRef.current?.click()}
              className="gap-2"
            >
              <Icon name="camera" className="size-3.5" />
              <span>{t("cameraTake")}</span>
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => fileInputRef.current?.click()}
              className="gap-2"
            >
              <Icon name="plus" className="size-3.5" />
              <span>{t("uploadFile")}</span>
            </Button>
          </div>
        </div>
      )}
      {vis.attachment === "hidden" ? (
        <p className="mt-3 text-xs text-muted-foreground">
          {t("attachmentsHiddenHint")}
        </p>
      ) : (
        <EntryExtraAttachmentsPanel
          primaryAttachedCount={hasImage ? 1 : 0}
          primaryKind={primaryAttachmentKind}
          primaryCaption={primaryAttachmentCaption}
          onPrimaryKindChange={setPrimaryAttachmentKind}
          onPrimaryCaptionChange={setPrimaryAttachmentCaption}
          items={extraAttachments}
          onAdd={(item) => setExtraAttachments((prev) => [...prev, item])}
          onUpdate={(id, patch) =>
            setExtraAttachments((prev) =>
              prev.map((it) => (it.id === id ? { ...it, ...patch } : it)),
            )
          }
          onRemove={(id) =>
            setExtraAttachments((prev) => prev.filter((it) => it.id !== id))
          }
          requiredHint={
            vis.attachment === "required"
              ? t("attachmentRequiredHint")
              : undefined
          }
        />
      )}
    </StepSection>
  );
}
