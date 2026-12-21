"use client";

import type { PaymentAttachment } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  ConfirmDialog,
  Field,
  Input,
  SegmentedControl,
} from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../../components/Icon";
import ResponsiveSheet from "../../../components/Sheet";
import { validateAttachmentCaption } from "../../../lib/entry-rules";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import { usePaymentAttachmentFile } from "../api/payment-attachments";

export function PaymentAttachmentItemRow({
  paymentId,
  attachment,
  canEdit,
  onSaveCaption,
  onDelete,
  busy,
}: {
  paymentId: string;
  attachment: PaymentAttachment;
  canEdit: boolean;
  onSaveCaption: (
    attachmentId: string,
    caption: string | null,
    kind: "receipt" | "other",
  ) => Promise<void>;
  onDelete: (attachmentId: string) => Promise<void>;
  busy: boolean;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const isImage = attachment.media_type.startsWith("image/");
  const file = usePaymentAttachmentFile(paymentId, attachment.id, isImage);
  const [previewOpen, setPreviewOpen] = useState(false);
  const [confirmDeleteOpen, setConfirmDeleteOpen] = useState(false);
  const [editing, setEditing] = useState(false);
  const [caption, setCaption] = useState(attachment.caption ?? "");
  const [kind, setKind] = useState<"receipt" | "other">(attachment.kind);
  const [captionError, setCaptionError] = useState<string | null>(null);

  async function downloadFile() {
    const blob = await opsApi.downloadPaymentAttachmentFile(
      paymentId,
      attachment.id,
    );
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = attachment.original_filename || "payment-attachment";
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  }

  async function saveEdit() {
    const err = validateAttachmentCaption(caption);
    if (err) {
      setCaptionError(t(err));
      return;
    }
    setCaptionError(null);
    await onSaveCaption(attachment.id, caption.trim() || null, kind);
    setEditing(false);
  }

  return (
    <div className="space-y-2 rounded-xl border border-border bg-muted/30 p-3">
      <div className="flex items-start gap-3">
        <div className="flex size-14 shrink-0 items-center justify-center overflow-hidden rounded-lg border border-border bg-muted">
          {isImage && file.url ? (
            <img
              src={file.url}
              alt={attachment.caption || attachment.original_filename}
              decoding="async"
              className="size-full object-cover"
            />
          ) : (
            <Icon name="receipt" className="size-5 text-muted-foreground" />
          )}
        </div>
        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <p className="m-0 truncate text-xs font-semibold text-foreground">
              {attachment.original_filename}
            </p>
            <Badge variant="secondary">
              {attachment.kind === "receipt"
                ? t("attachmentKindReceipt")
                : t("attachmentKindOther")}
            </Badge>
          </div>
          {attachment.caption && !editing && (
            <p className="m-0 break-words text-xs text-muted-foreground">
              {attachment.caption}
            </p>
          )}
          <p className="m-0 text-xs text-muted-foreground tabular-nums">
            {formatFileSize(attachment.size_bytes, locale, localizeDigits, t)}
          </p>
        </div>
      </div>

      {editing ? (
        <div className="space-y-2 pt-1">
          <SegmentedControl
            size="md"
            aria-label={t("paymentAttachmentsTitle")}
            value={kind}
            onChange={(next) => setKind(next === "other" ? "other" : "receipt")}
            options={[
              { value: "receipt", label: t("attachmentKindReceipt") },
              { value: "other", label: t("attachmentKindOther") },
            ]}
          />
          <Field label={t("attachmentCaptionLabel")} error={captionError}>
            <Input
              value={caption}
              onChange={(e) => setCaption(e.target.value)}
              placeholder={t("attachmentCaptionPlaceholder")}
            />
          </Field>
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              onClick={() => {
                setEditing(false);
                setCaption(attachment.caption ?? "");
                setKind(attachment.kind);
                setCaptionError(null);
              }}
            >
              {t("cancel")}
            </Button>
            <Button
              type="button"
              size="touch"
              disabled={busy}
              onClick={() => void saveEdit()}
            >
              {t("save")}
            </Button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap items-center gap-1.5">
          {isImage ? (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => setPreviewOpen(true)}
            >
              <Icon name="search" className="size-4" />
              <span>{t("viewFullImage")}</span>
            </Button>
          ) : (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => void downloadFile()}
            >
              <Icon name="arrowIn" className="size-4" />
              <span>{t("downloadImage")}</span>
            </Button>
          )}
          {canEdit && (
            <>
              <Button
                type="button"
                variant="ghost"
                size="touch"
                disabled={busy}
                onClick={() => {
                  setCaption(attachment.caption ?? "");
                  setKind(attachment.kind);
                  setCaptionError(null);
                  setEditing(true);
                }}
              >
                <Icon name="edit" className="size-4" />
                <span>{t("edit")}</span>
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="touch"
                disabled={busy}
                onClick={() => setConfirmDeleteOpen(true)}
              >
                <Icon name="close" className="size-4 text-destructive" />
                <span className="text-destructive">
                  {t("removeAttachment")}
                </span>
              </Button>
            </>
          )}
        </div>
      )}

      {isImage && previewOpen && (
        <ResponsiveSheet
          variant="full"
          title={attachment.caption || attachment.original_filename}
          open={previewOpen}
          onClose={() => setPreviewOpen(false)}
          footer={
            <Button
              type="button"
              variant="secondary"
              onClick={() => setPreviewOpen(false)}
            >
              {t("close")}
            </Button>
          }
        >
          <div className="flex min-h-48 items-center justify-center rounded-xl bg-muted/40 p-2">
            {file.url ? (
              <img
                src={file.url}
                alt={attachment.caption || attachment.original_filename}
                className="max-h-[70vh] w-auto rounded-lg object-contain"
              />
            ) : (
              <p className="m-0 text-xs text-muted-foreground">
                {file.failed ? t("paymentsLoadFailed") : t("commonLoading")}
              </p>
            )}
          </div>
        </ResponsiveSheet>
      )}

      <ConfirmDialog
        open={confirmDeleteOpen}
        onOpenChange={setConfirmDeleteOpen}
        title={t("attachmentDeleteTitle")}
        description={
          attachment.original_filename
            ? t("attachmentDeleteNamedBody").replace(
                "{name}",
                attachment.original_filename,
              )
            : t("attachmentDeleteBody")
        }
        confirmLabel={t("delete")}
        cancelLabel={t("cancel")}
        variant="destructive"
        onConfirm={() => {
          setConfirmDeleteOpen(false);
          void onDelete(attachment.id);
        }}
      />
    </div>
  );
}
