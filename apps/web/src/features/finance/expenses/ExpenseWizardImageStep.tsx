import { Field, Input } from "@manovaspace/ui";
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
import {
  AttachmentKindSheet,
  ExpenseWizardAttachmentCard,
  type UnifiedAttachmentItem,
} from "./ExpenseWizardAttachmentCard";
import type { ExpenseWizardReceipt } from "./use-expense-wizard-receipt";

type KindPickerTarget =
  | { target: "default" }
  | { target: "primary" }
  | { target: "extra"; id: string }
  | null;

/** Step 1 of the wizard: defaults, unified photo-first attachment cards, and mobile-clean upload. */
export function ExpenseWizardImageStep({
  hasImage,
  previewUrl,
  fileSize,
  vis,
  receipt,
}: {
  hasImage: boolean;
  previewUrl: string;
  fileSize: number;
  vis: ReturnType<typeof entryFieldVisibility>;
  receipt: ExpenseWizardReceipt;
}) {
  const { t, localizeDigits } = useI18n();
  const dialog = useDialog();
  const [kindPickerTarget, setKindPickerTarget] =
    useState<KindPickerTarget>(null);

  const {
    _originalFilename,
    errorMessage,
    openPreview,
    handleFileProcess,
    handleFilesProcess,
    isDragging,
    setIsDragging,
    handleDrop,
    removePrimaryOrPromote,
    removeExtraAttachment,
    defaultAttachmentKind,
    updateDefaultAttachmentKind,
    defaultAttachmentCaption,
    updateDefaultAttachmentCaption,
    primaryAttachmentKind,
    setPrimaryAttachmentKind,
    primaryAttachmentCaption,
    setPrimaryAttachmentCaption,
    extraAttachments,
    setExtraAttachments,
  } = receipt;

  const attachments: UnifiedAttachmentItem[] = [];
  if (hasImage) {
    attachments.push({
      key: "primary",
      isPrimary: true,
      name: _originalFilename || t("expenseImage"),
      size: fileSize,
      kind: primaryAttachmentKind,
      caption: primaryAttachmentCaption,
      previewUrl,
    });
  }
  for (const extra of extraAttachments) {
    attachments.push({
      key: extra.id,
      isPrimary: false,
      id: extra.id,
      name: extra.file.name,
      size: extra.file.size,
      kind: extra.kind,
      caption: extra.caption,
      previewUrl: extra.previewUrl ?? "",
    });
  }

  const activeKind: "receipt" | "other" =
    kindPickerTarget?.target === "default"
      ? defaultAttachmentKind
      : kindPickerTarget?.target === "primary"
        ? primaryAttachmentKind
        : kindPickerTarget?.target === "extra"
          ? (extraAttachments.find((it) => it.id === kindPickerTarget.id)
              ?.kind ?? defaultAttachmentKind)
          : defaultAttachmentKind;

  function applyKindSelection(next: "receipt" | "other") {
    if (!kindPickerTarget) return;
    if (kindPickerTarget.target === "default") {
      updateDefaultAttachmentKind(next);
    } else if (kindPickerTarget.target === "primary") {
      setPrimaryAttachmentKind(next);
    } else {
      const targetId = kindPickerTarget.id;
      setExtraAttachments((prev) =>
        prev.map((it) => (it.id === targetId ? { ...it, kind: next } : it)),
      );
    }
    setKindPickerTarget(null);
  }

  async function confirmRemove(item: UnifiedAttachmentItem) {
    const accepted = await dialog.confirm({
      title: t("attachmentDeleteTitle"),
      body: t("attachmentDeleteBody"),
      confirmLabel: t("delete"),
      tone: "danger",
    });
    if (!accepted) return;
    if (item.isPrimary) {
      removePrimaryOrPromote();
    } else if (item.id) {
      removeExtraAttachment(item.id);
    }
  }

  const uploadButtons = (addMore: boolean) => (
    <div className="flex flex-wrap items-center justify-center gap-2.5">
      <FilePickerTrigger
        accept="image/jpeg,image/png"
        capture="environment"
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
    <StepSection
      title={t("attachmentsTitle")}
      subtitle={attachments.length > 0 ? undefined : t("expensePhotoOptional")}
    >
      {errorMessage && (
        <div className="p-3 mb-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-xs font-medium flex items-center gap-2">
          <Icon name="warning" />
          <span>{errorMessage}</span>
        </div>
      )}

      {vis.attachment !== "hidden" && (
        <div className="mb-4 rounded-2xl border border-border bg-muted/20 p-3.5 space-y-3">
          <div className="space-y-0.5">
            <p className="m-0 text-xs font-semibold text-foreground">
              {t("attachmentDefaultsTitle")}
            </p>
            <p className="m-0 text-xs text-muted-foreground">
              {t("attachmentDefaultsHint")}
            </p>
          </div>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <Field
              label={t("attachmentKindLabel")}
              htmlFor="attachment-default-kind"
            >
              <PickerTrigger
                id="attachment-default-kind"
                size="touch"
                label={
                  defaultAttachmentKind === "receipt"
                    ? t("attachmentKindReceipt")
                    : t("attachmentKindOther")
                }
                placeholder={t("attachmentKindLabel")}
                changeLabel={t("change")}
                onClick={() => setKindPickerTarget({ target: "default" })}
              />
            </Field>
            <Field
              label={t("attachmentCaptionLabel")}
              htmlFor="attachment-default-caption"
            >
              <Input
                id="attachment-default-caption"
                size="touch"
                value={defaultAttachmentCaption}
                onChange={(e) => updateDefaultAttachmentCaption(e.target.value)}
                placeholder={t("attachmentCaptionPlaceholder")}
              />
            </Field>
          </div>
        </div>
      )}

      {attachments.length > 0 && (
        <div className="space-y-3 mb-4">
          {attachments.map((item) => (
            <ExpenseWizardAttachmentCard
              key={item.key}
              item={item}
              onPreview={openPreview}
              onOpenKindPicker={() =>
                setKindPickerTarget(
                  item.isPrimary
                    ? { target: "primary" }
                    : { target: "extra", id: item.id ?? "" },
                )
              }
              onChangeCaption={(nextCaption) => {
                if (item.isPrimary) {
                  setPrimaryAttachmentCaption(nextCaption);
                } else if (item.id) {
                  const targetId = item.id;
                  setExtraAttachments((prev) =>
                    prev.map((it) =>
                      it.id === targetId ? { ...it, caption: nextCaption } : it,
                    ),
                  );
                }
              }}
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
            <p className="text-xs text-muted-foreground mt-1 mb-4">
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
              {t("uploadExpenseHint")}
            </h2>
            <p className="text-xs text-muted-foreground mt-1 max-w-sm mb-4">
              {t("uploadFormatHint")}
            </p>
            {uploadButtons(false)}
          </div>
        </>
      ) : attachments.length < MAX_ENTRY_ATTACHMENTS ? (
        <div className="rounded-2xl border border-dashed border-border p-3.5 flex flex-col sm:flex-row items-center justify-between gap-3">
          <span className="text-xs text-muted-foreground tabular-nums">
            {t("attachmentCountBadge").replace(
              "{n}",
              localizeDigits(String(attachments.length)),
            )}
          </span>
          {uploadButtons(true)}
        </div>
      ) : null}

      <AttachmentKindSheet
        open={kindPickerTarget !== null}
        value={activeKind}
        onClose={() => setKindPickerTarget(null)}
        onSelect={applyKindSelection}
      />
    </StepSection>
  );
}
