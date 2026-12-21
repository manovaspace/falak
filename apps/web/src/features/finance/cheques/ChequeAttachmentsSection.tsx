"use client";

import type { Cheque, ChequeAttachment } from "@falak/core/api/generated";
import {
  Button,
  Card,
  CardContent,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import { formatFileSize } from "../../../lib/file-size";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import {
  saveChequeAttachment,
  useDeleteChequeAttachment,
  useUploadChequeAttachment,
} from "./api/cheques";

type ChequeAttachmentKindOption =
  | "front_photo"
  | "back_photo"
  | "sayad_screenshot"
  | "non_payment_certificate"
  | "other";

const ATTACHMENT_KIND_LABELS: Record<ChequeAttachmentKindOption, MessageKey> = {
  front_photo: "chequesAttachmentKindFront",
  back_photo: "chequesAttachmentKindBack",
  sayad_screenshot: "chequesAttachmentKindSayad",
  non_payment_certificate: "chequesAttachmentKindCert",
  other: "chequesAttachmentKindOther",
};

/** Attachments section: download, plus upload and delete when the caller can edit cheques. */
export function AttachmentsSection({ cheque }: { cheque: Cheque }) {
  const { t } = useI18n();
  const can = useCan();
  const canWrite =
    can("finance.cheques.write") || can("finance.cheques.settle");
  const upload = useUploadChequeAttachment(cheque.id);
  const remove = useDeleteChequeAttachment(cheque.id);
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const [selectedKind, setSelectedKind] =
    useState<ChequeAttachmentKindOption>("front_photo");
  const [errorKey, setErrorKey] = useState<MessageKey | null>(null);
  const attachments = cheque.attachments ?? [];

  async function handleFileChange(file: File | undefined) {
    if (!file) return;
    setErrorKey(null);
    try {
      await upload.mutateAsync({
        file,
        kind: selectedKind,
      });
    } catch {
      setErrorKey("chequesAttachmentUploadFailed");
    } finally {
      if (fileInputRef.current) fileInputRef.current.value = "";
    }
  }

  async function handleDelete(attachmentId: string) {
    setErrorKey(null);
    try {
      await remove.mutateAsync(attachmentId);
    } catch {
      setErrorKey("chequesAttachmentDeleteFailed");
    }
  }

  return (
    <Card>
      <CardContent className="flex flex-col gap-3">
        <h3 className="m-0 text-sm font-semibold text-foreground">
          {t("chequesSheetAttachments")}
        </h3>
        {canWrite && (
          <div className="flex flex-wrap items-center gap-2">
            <Select
              value={selectedKind}
              onValueChange={(v) =>
                setSelectedKind(v as ChequeAttachmentKindOption)
              }
            >
              <SelectTrigger
                aria-label={t("chequesAttachmentKindLabel")}
                className="w-44"
              >
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {(
                  Object.keys(
                    ATTACHMENT_KIND_LABELS,
                  ) as ChequeAttachmentKindOption[]
                ).map((kind) => (
                  <SelectItem key={kind} value={kind}>
                    {t(ATTACHMENT_KIND_LABELS[kind])}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
            <Input
              ref={fileInputRef}
              type="file"
              className="hidden"
              onChange={(e) => void handleFileChange(e.target.files?.[0])}
            />
            <Button
              type="button"
              variant="outline"
              size="touch"
              disabled={upload.isPending}
              onClick={() => fileInputRef.current?.click()}
            >
              {upload.isPending
                ? t("chequesAttachmentUploading")
                : t("chequesAttachmentUpload")}
            </Button>
          </div>
        )}
        {attachments.length === 0 ? (
          <p className="m-0 text-sm text-muted-foreground">
            {t("chequesAttachmentsEmpty")}
          </p>
        ) : (
          <ul className="m-0 flex list-none flex-col gap-2 p-0">
            {attachments.map((attachment) => (
              <AttachmentRow
                key={attachment.id}
                cheque={cheque}
                attachment={attachment}
                canDelete={canWrite}
                deleting={remove.isPending}
                onDelete={() => void handleDelete(attachment.id)}
                onFailed={() => setErrorKey("chequesAttachmentFailed")}
              />
            ))}
          </ul>
        )}
        {errorKey && (
          <p role="alert" className="m-0 text-sm text-destructive">
            {t(errorKey)}
          </p>
        )}
      </CardContent>
    </Card>
  );
}

function AttachmentRow({
  cheque,
  attachment,
  canDelete,
  deleting,
  onDelete,
  onFailed,
}: {
  cheque: Cheque;
  attachment: ChequeAttachment;
  canDelete: boolean;
  deleting: boolean;
  onDelete: () => void;
  onFailed: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const kindLabel =
    attachment.kind && attachment.kind in ATTACHMENT_KIND_LABELS
      ? t(ATTACHMENT_KIND_LABELS[attachment.kind as ChequeAttachmentKindOption])
      : null;
  return (
    <li className="flex min-w-0 items-center justify-between gap-2">
      <span className="min-w-0 truncate text-sm text-foreground">
        {attachment.caption || attachment.original_filename}
        {kindLabel && (
          <span className="ms-2 text-xs text-muted-foreground">
            {kindLabel}
          </span>
        )}
        <span className="ms-2 text-xs text-muted-foreground">
          {formatFileSize(attachment.size_bytes, locale, localizeDigits, t)}
        </span>
      </span>
      <div className="flex shrink-0 items-center gap-1">
        <Button
          type="button"
          variant="ghost"
          size="touch"
          onClick={() => {
            void saveChequeAttachment(cheque, attachment).catch(onFailed);
          }}
        >
          {t("chequesAttachmentDownload")}
        </Button>
        {canDelete && (
          <Button
            type="button"
            variant="ghost"
            size="touch"
            disabled={deleting}
            onClick={onDelete}
          >
            {t("chequesAttachmentDelete")}
          </Button>
        )}
      </div>
    </li>
  );
}
