import {
  Badge,
  Button,
  Field,
  Input,
  SelectableOptionCard,
} from "@manovaspace/ui";
import { PickerTrigger, ResponsiveSheet } from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { formatFileSize } from "../../../lib/file-size";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import {
  ATTACHMENT_KIND_REGISTRY,
  type AttachmentFileLoader,
  type AttachmentKind,
  attachmentKindLabelKey,
  hasAttachmentOverrides,
  isPdfAttachment,
  type WizardAttachment,
} from "../model/transaction-attachments";

import { AttachmentDocumentAction } from "./AttachmentDocumentAction";

/** Shows the attachment, editable metadata, and independent retry actions. */
export function TransactionWizardAttachmentCard({
  item,
  index,
  resolvedKind,
  resolvedCaption,
  captionError,
  onPreview,
  onOpenKindPicker,
  onChangeCaption,
  onResetDefaults,
  onRequestRemove,
  loadFile,
  onRetryUpload,
  onRetryPreview,
}: {
  item: WizardAttachment;
  index: number;
  resolvedKind: AttachmentKind;
  resolvedCaption: string;
  captionError?: MessageKey;
  onPreview: (id: string) => void;
  onOpenDocument?: (item: WizardAttachment) => void;
  onOpenKindPicker: () => void;
  onChangeCaption: (caption: string) => void;
  onResetDefaults: () => void;
  onRequestRemove: () => void;
  loadFile?: AttachmentFileLoader;
  onRetryUpload?: () => void;
  onRetryPreview?: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const isPdf = isPdfAttachment(item);
  const isCustom = hasAttachmentOverrides(item);
  const isPermanentError =
    item.status === "error" && item.errorRetryable === false;
  const domKey = index === 0 ? "primary" : item.id;

  return (
    <div
      className={`rounded-2xl border overflow-hidden shadow-xs ${
        item.status === "error"
          ? "border-destructive/40 bg-destructive/5"
          : "border-border bg-card"
      }`}
    >
      {item.previewUrl ? (
        <div className="group relative w-full bg-muted/30 overflow-hidden">
          <Button
            type="button"
            variant="ghost"
            onClick={() => onPreview(item.id)}
            aria-label={t("viewFullImage")}
            className="block w-full overflow-hidden"
          >
            <img
              src={item.previewUrl}
              alt={item.name}
              loading="lazy"
              className="w-full h-44 object-contain transition-opacity duration-150 group-hover:opacity-95"
            />
          </Button>
          <span
            aria-hidden="true"
            className="pointer-events-none absolute inset-0 flex items-center justify-center"
          >
            <span className="inline-flex size-10 items-center justify-center rounded-full bg-background/80 backdrop-blur-sm border border-border/60 text-foreground shadow-sm transition-transform duration-150 group-hover:scale-105 group-hover:bg-background/90">
              <Icon name="search" className="size-4" />
            </span>
          </span>
        </div>
      ) : (
        <div className="w-full py-4 px-4 bg-muted/30 flex items-center justify-between gap-3">
          <div className="flex items-center gap-3 min-w-0">
            <div className="size-11 rounded-xl bg-primary/10 text-primary flex items-center justify-center shrink-0">
              <Icon name="receipt" className="size-5" />
            </div>
            <div className="min-w-0 text-start">
              <div className="flex items-center gap-1.5">
                {isPdf && (
                  <Badge variant="secondary">{t("attachmentPdfBadge")}</Badge>
                )}
                <span className="text-xs font-medium text-foreground truncate">
                  {item.name}
                </span>
              </div>
              <span className="text-xs text-muted-foreground tabular-nums">
                {formatFileSize(item.size, locale, localizeDigits, t)}
              </span>
            </div>
          </div>
          {isPdf ? (
            <AttachmentDocumentAction item={item} loadFile={loadFile} />
          ) : item.previewStatus === "loading" ? (
            <span role="status" className="text-xs text-muted-foreground">
              {t("attachmentPreviewLoading")}
            </span>
          ) : onRetryPreview ? (
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={onRetryPreview}
            >
              {t(
                item.previewStatus === "error"
                  ? "attachmentRetryPreview"
                  : "viewFullImage",
              )}
            </Button>
          ) : null}
        </div>
      )}

      <div className="p-3.5 space-y-3 border-t border-border">
        <div className="flex items-center justify-between gap-2">
          <div className="min-w-0 flex items-center gap-2 flex-wrap">
            <span className="text-xs font-medium text-foreground truncate">
              {item.name}
            </span>
            <span className="text-xs text-muted-foreground tabular-nums shrink-0">
              {formatFileSize(item.size, locale, localizeDigits, t)}
            </span>
            <Badge variant="outline">
              {t(
                isCustom
                  ? "attachmentOverrideBadge"
                  : "attachmentInheritedBadge",
              )}
            </Badge>
            {item.status === "saved" && (
              <span className="text-xs text-muted-foreground">
                {t("attachmentSavedBadge")}
              </span>
            )}
            {item.status === "uploading" && (
              <span className="text-xs text-muted-foreground">
                {t("attachmentUploading")}
              </span>
            )}
          </div>
          <div className="flex items-center gap-1 shrink-0 flex-wrap">
            {isCustom && (
              <Button
                type="button"
                variant="ghost"
                size="touch"
                onClick={onResetDefaults}
              >
                {t("attachmentResetDefault")}
              </Button>
            )}
            <Button
              type="button"
              variant="ghost"
              size="icon-touch"
              aria-label={t("removeImage")}
              onClick={onRequestRemove}
            >
              <Icon name="waste" className="size-4 text-destructive" />
            </Button>
          </div>
        </div>

        {item.status === "error" && (
          <div
            role="alert"
            className="flex flex-wrap items-center justify-between gap-2 rounded-xl bg-destructive/10 px-3 py-2 text-xs text-destructive"
          >
            <div className="flex items-center gap-2 min-w-0">
              <Icon name="warning" className="size-4 shrink-0" />
              <span className="font-medium">
                {t(item.error ?? "attachmentUploadFailed")}
              </span>
            </div>
            {item.errorRetryable !== false && onRetryUpload && (
              <Button
                type="button"
                variant="link"
                size="touch"
                onClick={onRetryUpload}
                aria-label={t("attachmentRetryUpload")}
                className="shrink-0"
              >
                <Icon name="undo" className="size-3.5 shrink-0" />
                <span className="underline underline-offset-4">
                  {t("attachmentRetryShort")}
                </span>
              </Button>
            )}
          </div>
        )}

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <Field
            label={t("attachmentKindLabel")}
            htmlFor={`att-kind-${domKey}`}
          >
            <PickerTrigger
              id={`att-kind-${domKey}`}
              size="touch"
              label={t(attachmentKindLabelKey(resolvedKind))}
              placeholder={t("attachmentKindLabel")}
              changeLabel={t("change")}
              disabled={isPermanentError}
              onClick={onOpenKindPicker}
            />
          </Field>
          <Field
            label={t("attachmentCaptionLabel")}
            htmlFor={`att-caption-${domKey}`}
            error={captionError ? t(captionError) : undefined}
          >
            <Input
              id={`att-caption-${domKey}`}
              size="touch"
              disabled={isPermanentError}
              value={resolvedCaption}
              onChange={(e) => onChangeCaption(e.target.value)}
              placeholder={t("attachmentCaptionPlaceholder")}
            />
          </Field>
        </div>
      </div>
    </div>
  );
}

/** Bottom sheet for picking an attachment type from the shared registry. */
export function AttachmentKindSheet({
  open,
  value,
  onClose,
  onSelect,
}: {
  open: boolean;
  value: AttachmentKind;
  onClose: () => void;
  onSelect: (next: AttachmentKind) => void;
}) {
  const { t } = useI18n();
  return (
    <ResponsiveSheet
      open={open}
      onOpenChange={(isOpen) => {
        if (!isOpen) onClose();
      }}
      title={t("attachmentKindSheetTitle")}
      closeLabel={t("close")}
    >
      <div className="space-y-2.5">
        {ATTACHMENT_KIND_REGISTRY.map((entry) => (
          <SelectableOptionCard
            key={entry.kind}
            name="attachment-kind-sheet"
            value={entry.kind}
            selected={value === entry.kind}
            onSelect={() => onSelect(entry.kind)}
            label={t(entry.labelKey)}
            description={t(entry.descriptionKey)}
          />
        ))}
      </div>
    </ResponsiveSheet>
  );
}
