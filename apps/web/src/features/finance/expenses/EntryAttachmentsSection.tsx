"use client";

import type { Attachment } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  Field,
  Input,
  SegmentedControl,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import Icon from "../../../components/Icon";
import {
  useEntryAttachmentActions,
  useEntryAttachmentFile,
} from "../../../lib/data/expenses";
import {
  MAX_ENTRY_ATTACHMENTS,
  remainingAttachmentSlots,
  validateAttachmentCaption,
} from "../../../lib/entry-rules";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import { apiErrorMessageKey } from "../../../shared/errors";

const MAX_FILE_BYTES = 10 * 1024 * 1024;
const ACCEPTED_TYPES = ["image/jpeg", "image/png", "application/pdf"];

function AttachmentItemRow({
  entryId,
  attachment,
  canEdit,
  onSaveCaption,
  onDelete,
  busy,
}: {
  entryId: string;
  attachment: Attachment;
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
  const file = useEntryAttachmentFile(entryId, attachment.id, isImage);
  const [previewOpen, setPreviewOpen] = useState(false);
  const [editing, setEditing] = useState(false);
  const [caption, setCaption] = useState(attachment.caption ?? "");
  const [kind, setKind] = useState<"receipt" | "other">(attachment.kind);
  const [captionError, setCaptionError] = useState<string | null>(null);

  async function downloadFile() {
    const blob = await opsApi.downloadEntryAttachmentFile(
      entryId,
      attachment.id,
    );
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = attachment.original_filename || "attachment";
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
    <div className="rounded-xl border border-border bg-muted/30 p-3 space-y-2">
      <div className="flex items-start gap-3">
        <div className="size-14 rounded-lg overflow-hidden bg-muted border border-border shrink-0 flex items-center justify-center">
          {isImage && file.url ? (
            <img
              src={file.url}
              alt={attachment.caption || attachment.original_filename}
              className="size-full object-cover"
            />
          ) : (
            <Icon name="receipt" className="size-5 text-muted-foreground" />
          )}
        </div>
        <div className="min-w-0 flex-1 space-y-1">
          <div className="flex flex-wrap items-center gap-1.5">
            <p className="m-0 text-xs font-semibold text-foreground truncate">
              {attachment.original_filename}
            </p>
            <Badge variant="secondary">
              {attachment.kind === "receipt"
                ? t("attachmentKindReceipt")
                : t("attachmentKindOther")}
            </Badge>
          </div>
          {attachment.caption && !editing && (
            <p className="m-0 text-xs text-muted-foreground break-words">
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
            aria-label={t("attachmentsTitle")}
            value={kind}
            onChange={(next) => setKind(next === "other" ? "other" : "receipt")}
            options={[
              { value: "receipt", label: t("attachmentKindReceipt") },
              { value: "other", label: t("attachmentKindOther") },
            ]}
          />
          <Field
            label={t("attachmentCaptionLabel")}
            htmlFor={`att-caption-${attachment.id}`}
            error={captionError ?? undefined}
          >
            <Input
              id={`att-caption-${attachment.id}`}
              size="touch"
              value={caption}
              onChange={(e) => setCaption(e.target.value)}
              placeholder={t("attachmentCaptionPlaceholder")}
            />
          </Field>
          <div className="flex items-center justify-end gap-2">
            <Button
              type="button"
              variant="secondary"
              size="touch"
              disabled={busy}
              onClick={() => {
                setEditing(false);
                setCaption(attachment.caption ?? "");
                setKind(attachment.kind);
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
              {t("saveCaption")}
            </Button>
          </div>
        </div>
      ) : (
        <div className="flex flex-wrap items-center gap-2">
          {isImage && file.url && (
            <Button
              type="button"
              variant="ghost"
              size="touch"
              onClick={() => setPreviewOpen(true)}
            >
              <Icon name="search" className="size-4" />
              <span>{t("viewFullImage")}</span>
            </Button>
          )}
          <Button
            type="button"
            variant="ghost"
            size="touch"
            onClick={() => void downloadFile()}
          >
            <Icon name="arrowIn" className="size-4" />
            <span>{t("downloadImage")}</span>
          </Button>
          {canEdit && (
            <>
              <Button
                type="button"
                variant="ghost"
                size="touch"
                disabled={busy}
                onClick={() => setEditing(true)}
              >
                <Icon name="edit" className="size-4" />
                <span>{t("edit")}</span>
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="touch"
                disabled={busy}
                onClick={() => void onDelete(attachment.id)}
              >
                <Icon name="close" className="size-4" />
                <span>{t("removeAttachment")}</span>
              </Button>
            </>
          )}
        </div>
      )}

      {isImage && file.url && (
        <Dialog open={previewOpen} onOpenChange={setPreviewOpen}>
          <DialogContent>
            <DialogHeader>
              <DialogTitle>
                {attachment.caption || attachment.original_filename}
              </DialogTitle>
            </DialogHeader>
            <img
              src={file.url}
              alt={attachment.caption || attachment.original_filename}
              className="max-h-[75vh] w-full rounded-lg object-contain"
            />
          </DialogContent>
        </Dialog>
      )}
    </div>
  );
}

export function EntryAttachmentsSection({
  entryId,
  attachments,
  hasReceipt,
  canAttach,
}: {
  entryId: string;
  attachments: readonly Attachment[];
  hasReceipt: boolean;
  canAttach: boolean;
}) {
  const { t, localizeDigits } = useI18n();
  const actions = useEntryAttachmentActions();
  const inputRef = useRef<HTMLInputElement>(null);
  const [uploadKind, setUploadKind] = useState<"receipt" | "other">("receipt");
  const [uploadCaption, setUploadCaption] = useState("");
  const [error, setError] = useState<string | null>(null);

  const slotsLeft = remainingAttachmentSlots(attachments.length);

  async function handleFilePicked(file: File | undefined) {
    if (!file) return;
    setError(null);
    if (!ACCEPTED_TYPES.includes(file.type)) {
      setError(t("expenseFileType"));
      return;
    }
    if (file.size > MAX_FILE_BYTES) {
      setError(t("expenseFileTooLarge"));
      return;
    }
    const captionErr = validateAttachmentCaption(uploadCaption);
    if (captionErr) {
      setError(t(captionErr));
      return;
    }
    try {
      await actions.addAttachment(entryId, {
        file,
        kind: uploadKind,
        ...(uploadCaption.trim() ? { caption: uploadCaption.trim() } : {}),
        position: attachments.length,
      });
      setUploadCaption("");
    } catch (failure) {
      setError(t(apiErrorMessageKey(failure)));
    }
  }

  return (
    <section className="space-y-2.5">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="flex items-center gap-2">
          <h3 className="m-0 text-xs font-semibold text-muted-foreground">
            {t("attachmentsTitle")}
          </h3>
          {attachments.length > 0 && (
            <Badge variant="secondary">
              {t("attachmentCountLabel").replace(
                "{n}",
                localizeDigits(String(attachments.length)),
              )}
            </Badge>
          )}
          {!hasReceipt && (
            <Badge variant="outline">{t("noReceiptBadge")}</Badge>
          )}
        </div>
      </div>

      {attachments.length === 0 ? (
        <p className="m-0 flex items-center gap-2 rounded-xl bg-muted/40 px-3 py-2.5 text-xs text-muted-foreground">
          <Icon name="camera" className="size-4 shrink-0" />
          <span>{t("expenseNoPhoto")}</span>
        </p>
      ) : (
        <div className="space-y-2">
          {!hasReceipt && (
            <p className="m-0 text-xs text-muted-foreground">
              {t("noReceiptOnlyOtherNotice")}
            </p>
          )}
          {attachments.map((att) => (
            <AttachmentItemRow
              key={att.id}
              entryId={entryId}
              attachment={att}
              canEdit={canAttach}
              busy={actions.pending}
              onSaveCaption={async (attachmentId, caption, kind) => {
                setError(null);
                try {
                  await actions.updateAttachment(entryId, attachmentId, {
                    caption,
                    kind,
                  });
                } catch (failure) {
                  setError(t(apiErrorMessageKey(failure)));
                }
              }}
              onDelete={async (attachmentId) => {
                setError(null);
                try {
                  await actions.deleteAttachment(entryId, attachmentId);
                } catch (failure) {
                  setError(t(apiErrorMessageKey(failure)));
                }
              }}
            />
          ))}
        </div>
      )}

      {error && (
        <Alert variant="destructive" role="alert">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}

      {canAttach &&
        slotsLeft > 0 &&
        attachments.length < MAX_ENTRY_ATTACHMENTS && (
          <div className="rounded-xl border border-dashed border-border p-3 space-y-2">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
              <div className="shrink-0">
                <SegmentedControl
                  size="md"
                  aria-label={t("attachmentsTitle")}
                  value={uploadKind}
                  onChange={(next) =>
                    setUploadKind(next === "other" ? "other" : "receipt")
                  }
                  options={[
                    { value: "receipt", label: t("attachmentKindReceipt") },
                    { value: "other", label: t("attachmentKindOther") },
                  ]}
                />
              </div>
              <div className="w-full min-w-0 sm:flex-1">
                <Input
                  aria-label={t("attachmentCaptionLabel")}
                  value={uploadCaption}
                  onChange={(e) => setUploadCaption(e.target.value)}
                  placeholder={t("attachmentCaptionPlaceholder")}
                />
              </div>
              <Input
                ref={inputRef}
                type="file"
                accept=".jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf"
                className="hidden"
                onChange={(e) => {
                  const picked = e.target.files?.[0];
                  e.target.value = "";
                  void handleFilePicked(picked);
                }}
              />
              <Button
                type="button"
                variant="outline"
                size="touch"
                disabled={actions.pending}
                onClick={() => inputRef.current?.click()}
              >
                <Icon name="plus" className="size-4" />
                <span>{t("addAttachment")}</span>
              </Button>
            </div>
          </div>
        )}
    </section>
  );
}
