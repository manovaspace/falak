import { Button, Field, Input } from "@manovaspace/ui";
import { FilePickerTrigger, PickerTrigger } from "@manovaspace/ui/experimental";
import { useState } from "react";
import { useDialog } from "../../../components/Dialog";
import Icon from "../../../components/Icon";
import { StepSection } from "../../../components/wizards/StepContent";
import {
  type entryFieldVisibility,
  MAX_ENTRY_ATTACHMENTS,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  type AttachmentFileLoader,
  type AttachmentKind,
  attachmentKindLabelKey,
  type WizardAttachment,
} from "../model/transaction-attachments";
import {
  AttachmentKindSheet,
  TransactionWizardAttachmentCard,
} from "./TransactionWizardAttachmentCard";
import type { TransactionWizardReceipt } from "./use-transaction-wizard-receipt";

type KindPickerTarget =
  | { target: "default" }
  | { target: "item"; id: string }
  | null;

/** Step 1 of the wizard: defaults, unified photo-first/PDF attachment cards, and mobile-clean upload. */
export function TransactionWizardImageStep({
  draftId,
  vis,
  receipt,
  loadAttachmentFile,
  onRetryAttachment,
  onRetryPreview,
}: {
  draftId: string | null;
  vis: ReturnType<typeof entryFieldVisibility>;
  receipt: TransactionWizardReceipt;
  loadAttachmentFile?: AttachmentFileLoader;
  onRetryAttachment?: (id: string) => void;
  onRetryPreview?: (id: string) => void;
}) {
  const { t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const [kindPickerTarget, setKindPickerTarget] =
    useState<KindPickerTarget>(null);
  const [defaultsOpen, setDefaultsOpen] = useState(true);

  const {
    attachments,
    defaults,
    updateDefaultKind,
    updateDefaultCaption,
    setAttachmentKindOverride,
    setAttachmentCaptionOverride,
    resetAttachmentOverrides,
    processingCount,
    errorMessage,
    defaultCaptionError,
    itemCaptionErrors,
    openPreview,
    handleFileProcess,
    handleFilesProcess,
    isDragging,
    setIsDragging,
    handleDrop,
    removeAttachment,
    resolveKind,
    resolveCaption,
  } = receipt;

  const activeKind: AttachmentKind =
    kindPickerTarget?.target === "default"
      ? defaults.kind
      : kindPickerTarget?.target === "item"
        ? (() => {
            const target = attachments.find(
              (item) => item.id === kindPickerTarget.id,
            );
            return target ? resolveKind(target) : defaults.kind;
          })()
        : defaults.kind;

  function applyKindSelection(next: AttachmentKind) {
    if (!kindPickerTarget) return;
    if (kindPickerTarget.target === "default") {
      updateDefaultKind(next);
    } else {
      setAttachmentKindOverride(kindPickerTarget.id, next);
    }
    setKindPickerTarget(null);
  }

  async function confirmRemove(item: WizardAttachment) {
    const accepted = await dialog.confirm({
      title: t("attachmentDeleteTitle"),
      body: item.name
        ? t("attachmentDeleteNamedBody").replace("{name}", item.name)
        : t("attachmentDeleteBody"),
      confirmLabel: t("delete"),
      tone: "danger",
    });
    if (!accepted) return;
    removeAttachment(item.id);
  }

  const loadFile: AttachmentFileLoader =
    loadAttachmentFile ??
    (async (item) => {
      if (item.file) return item.file;
      if (!draftId || !item.serverId)
        throw new Error("attachment file unavailable");
      return item.serverId === "__legacy__"
        ? opsApi.downloadTransactionDraftFile(draftId)
        : opsApi.downloadTransactionDraftAttachmentFile(draftId, item.serverId);
    });

  const isRequired = vis.attachment === "required";
  const subtitle =
    attachments.length > 0
      ? undefined
      : isRequired
        ? t("attachmentRequiredHint")
        : t("transactionPhotoOptional");

  const capacityText = t("attachmentCapacityBadge")
    .replace("{n}", localizeDigits(String(attachments.length)))
    .replace("{max}", localizeDigits(String(MAX_ENTRY_ATTACHMENTS)));

  const uploadButtons = (addMore: boolean) => (
    <div className="flex flex-wrap items-center justify-center gap-2.5">
      <FilePickerTrigger
        accept="image/jpeg,image/png"
        capture="environment"
        aria-describedby={
          !addMore ? "attachment-upload-format-hint" : undefined
        }
        icon={<Icon name="camera" className="size-3.5" />}
        label={t("cameraTake")}
        onFilesChange={(files) => {
          if (files?.[0]) {
            handleFileProcess(files[0]);
          }
        }}
      />
      <FilePickerTrigger
        accept="image/jpeg,image/png,application/pdf"
        multiple
        aria-describedby={
          !addMore ? "attachment-upload-format-hint" : undefined
        }
        icon={<Icon name="plus" className="size-3.5" />}
        label={addMore ? t("addAttachment") : t("uploadFile")}
        onFilesChange={(files) => {
          if (files?.length) {
            void handleFilesProcess(files);
          }
        }}
      />
    </div>
  );

  return (
    <StepSection title={t("attachmentsTitle")} subtitle={subtitle}>
      {errorMessage && (
        <div className="p-3 mb-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-medium flex items-center gap-2">
          <Icon name="warning" />
          <span>{errorMessage}</span>
        </div>
      )}

      {processingCount > 0 && (
        <div className="p-3 mb-4 rounded-xl bg-muted border border-border text-xs text-muted-foreground flex items-center gap-2">
          <Icon name="history" className="size-3.5 animate-spin" />
          <span>{t("attachmentProcessing")}</span>
        </div>
      )}

      {vis.attachment !== "hidden" && (
        <div className="mb-4 rounded-2xl border border-border bg-muted/20 p-3.5 space-y-3">
          <div className="flex items-start justify-between gap-2">
            <div className="space-y-0.5 min-w-0">
              <p className="m-0 text-xs font-semibold text-foreground">
                {t("attachmentDefaultsTitle")}
              </p>
              <p className="m-0 text-xs text-muted-foreground">
                {defaultsOpen
                  ? t("attachmentDefaultsHint")
                  : `${t(attachmentKindLabelKey(defaults.kind))}${defaults.caption.trim() ? ` · ${defaults.caption.trim()}` : ""}`}
              </p>
            </div>
            <Button
              type="button"
              variant="ghost"
              size="icon-touch"
              onClick={() => setDefaultsOpen((prev) => !prev)}
              aria-label={t("attachmentDefaultsToggle")}
              aria-expanded={defaultsOpen}
              aria-controls="attachment-defaults-fields"
              className="shrink-0"
            >
              <Icon
                name="chevron"
                className={
                  defaultsOpen
                    ? "size-3.5 -rotate-90 transition-transform"
                    : "size-3.5 rotate-90 transition-transform"
                }
              />
            </Button>
          </div>

          {defaultsOpen && (
            <div
              id="attachment-defaults-fields"
              className="grid grid-cols-1 gap-3 sm:grid-cols-2"
            >
              <Field
                label={t("attachmentKindLabel")}
                htmlFor="attachment-default-kind"
              >
                <PickerTrigger
                  id="attachment-default-kind"
                  size="touch"
                  label={t(attachmentKindLabelKey(defaults.kind))}
                  placeholder={t("attachmentKindLabel")}
                  changeLabel={t("change")}
                  onClick={() => setKindPickerTarget({ target: "default" })}
                />
              </Field>
              <Field
                label={t("attachmentCaptionLabel")}
                htmlFor="attachment-default-caption"
                error={defaultCaptionError ? t(defaultCaptionError) : undefined}
              >
                <Input
                  id="attachment-default-caption"
                  size="touch"
                  value={defaults.caption}
                  onChange={(e) => updateDefaultCaption(e.target.value)}
                  placeholder={t("attachmentCaptionPlaceholder")}
                />
              </Field>
            </div>
          )}
        </div>
      )}

      {attachments.length > 0 && (
        <div className="space-y-3 mb-4">
          {attachments.map((item, idx) => (
            <TransactionWizardAttachmentCard
              key={item.id}
              item={item}
              index={idx}
              resolvedKind={resolveKind(item)}
              resolvedCaption={resolveCaption(item)}
              captionError={itemCaptionErrors.get(item.id)}
              onPreview={openPreview}
              loadFile={loadFile}
              onRetryUpload={
                onRetryAttachment ? () => onRetryAttachment(item.id) : undefined
              }
              onRetryPreview={
                onRetryPreview ? () => onRetryPreview(item.id) : undefined
              }
              onOpenKindPicker={() =>
                setKindPickerTarget({ target: "item", id: item.id })
              }
              onChangeCaption={(nextCaption) =>
                setAttachmentCaptionOverride(item.id, nextCaption)
              }
              onResetDefaults={() => resetAttachmentOverrides(item.id)}
              onRequestRemove={() => void confirmRemove(item)}
            />
          ))}
        </div>
      )}

      {vis.attachment === "hidden" ? (
        <p className="mt-3 text-xs text-muted-foreground">
          {t("attachmentsHiddenHint")}
        </p>
      ) : attachments.length === 0 ? (
        <>
          <div className="flex md:hidden flex-col items-center justify-center rounded-2xl border border-border bg-card p-5 text-center">
            <div className="size-12 rounded-2xl bg-primary/10 text-primary flex items-center justify-center mb-3 shadow-xs">
              <Icon name="receipt" className="size-6" />
            </div>
            <p className="m-0 text-sm font-semibold text-foreground">
              {t("uploadMobileHint")}
            </p>
            <p
              id="attachment-upload-format-hint"
              className="text-xs text-muted-foreground mt-1 mb-4"
            >
              {t("uploadFormatHint")}
            </p>
            {uploadButtons(false)}
          </div>

          <div
            onDragOver={(e) => {
              e.preventDefault();
              setIsDragging(true);
            }}
            onDragLeave={() => setIsDragging(false)}
            onDrop={handleDrop}
            className={[
              "hidden md:flex border-2 border-dashed rounded-2xl p-6 text-center transition-all flex-col items-center justify-center min-h-56",
              isDragging
                ? "border-primary bg-primary/10 scale-99"
                : "border-border hover:border-primary/60 hover:bg-muted/30",
            ].join(" ")}
          >
            <div className="size-14 rounded-2xl bg-primary/10 text-primary flex items-center justify-center mb-3 shadow-xs">
              <Icon name="receipt" className="size-7" />
            </div>
            <h2 className="text-base sm:text-lg font-bold text-foreground m-0">
              {t("uploadTransactionHint")}
            </h2>
            <p className="text-xs text-muted-foreground mt-1 max-w-sm mb-4">
              {t("uploadFormatHint")}
            </p>
            {uploadButtons(false)}
          </div>
        </>
      ) : (
        <div className="rounded-2xl border border-dashed border-border p-3.5 flex flex-col sm:flex-row items-center justify-between gap-3">
          <span className="text-xs text-muted-foreground tabular-nums">
            {capacityText}
          </span>
          {attachments.length < MAX_ENTRY_ATTACHMENTS && uploadButtons(true)}
        </div>
      )}

      <AttachmentKindSheet
        open={kindPickerTarget !== null}
        value={activeKind}
        onClose={() => setKindPickerTarget(null)}
        onSelect={applyKindSelection}
      />
    </StepSection>
  );
}
