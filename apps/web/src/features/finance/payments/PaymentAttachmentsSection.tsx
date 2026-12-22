"use client";

import type { PaymentAttachment } from "@falak/core/api/generated";
import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Input,
  SegmentedControl,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import Icon from "../../../components/Icon";
import {
  MAX_ENTRY_ATTACHMENTS,
  remainingAttachmentSlots,
  validateAttachmentCaption,
} from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";
import { apiErrorMessageKey } from "../../../shared/errors";
import { usePaymentAttachmentActions } from "../api/payment-attachments";
import { compressReceiptFile } from "../model/image-compression";
import { classifyAttachmentUploadError } from "../model/transaction-attachments";
import {
  hasAcceptedFileMagicBytes,
  transactionFileError,
} from "../model/transaction-wizard";
import { PaymentAttachmentItemRow } from "./PaymentAttachmentItemRow";

type PendingPaymentUpload = {
  file: File;
  kind: "receipt" | "other";
  caption: string;
  position: number;
};

export function PaymentAttachmentsSection({
  paymentId,
  attachments,
  canAttach,
}: {
  paymentId: string;
  attachments: readonly PaymentAttachment[];
  canAttach: boolean;
}) {
  const { t, localizeDigits } = useI18n();
  const actions = usePaymentAttachmentActions();
  const inputRef = useRef<HTMLInputElement>(null);
  const [uploadKind, setUploadKind] = useState<"receipt" | "other">("receipt");
  const [uploadCaption, setUploadCaption] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [failedUpload, setFailedUpload] = useState<PendingPaymentUpload | null>(
    null,
  );

  const slotsLeft = remainingAttachmentSlots(attachments.length);

  async function uploadAttempt(attempt: PendingPaymentUpload) {
    setError(null);
    setFailedUpload(null);
    try {
      await actions.addAttachment(paymentId, {
        file: attempt.file,
        kind: attempt.kind,
        ...(attempt.caption ? { caption: attempt.caption } : {}),
        position: attempt.position,
      });
      setUploadCaption("");
    } catch (failure) {
      const classified = classifyAttachmentUploadError(failure);
      setError(t(classified.key));
      if (classified.retryable) {
        setFailedUpload(attempt);
      }
    }
  }

  async function handleFilePicked(file: File | undefined) {
    if (!file) return;
    setError(null);
    setFailedUpload(null);
    if (file.size <= 0) {
      setError(t("attachmentUploadRejected"));
      return;
    }
    const fileErr = transactionFileError(file);
    if (fileErr) {
      setError(t(fileErr));
      return;
    }
    if (!(await hasAcceptedFileMagicBytes(file))) {
      setError(t("transactionFileType"));
      return;
    }
    const captionErr = validateAttachmentCaption(uploadCaption);
    if (captionErr) {
      setError(t(captionErr));
      return;
    }
    const processed = await compressReceiptFile(file);
    const processedErr = transactionFileError(processed);
    if (processedErr) {
      setError(t(processedErr));
      return;
    }
    await uploadAttempt({
      file: processed,
      kind: uploadKind,
      caption: uploadCaption.trim(),
      position: attachments.length,
    });
  }

  return (
    <section className="space-y-2.5">
      <div className="flex flex-wrap items-center gap-2">
        <h3 className="m-0 text-xs font-semibold text-muted-foreground">
          {t("paymentAttachmentsTitle")}
        </h3>
        {attachments.length > 0 && (
          <Badge variant="secondary">
            {t("attachmentCountLabel").replace(
              "{n}",
              localizeDigits(String(attachments.length)),
            )}
          </Badge>
        )}
      </div>

      {attachments.length === 0 ? (
        <p className="m-0 flex items-center gap-2 rounded-xl bg-muted/40 px-3 py-2.5 text-xs text-muted-foreground">
          <Icon name="camera" className="size-4 shrink-0" />
          <span>{t("paymentNoAttachments")}</span>
        </p>
      ) : (
        <div className="space-y-2">
          {attachments.map((att) => (
            <PaymentAttachmentItemRow
              key={att.id}
              paymentId={paymentId}
              attachment={att}
              canEdit={canAttach}
              busy={actions.pending}
              onSaveCaption={async (attachmentId, caption, kind) => {
                setError(null);
                try {
                  await actions.updateAttachment(paymentId, attachmentId, {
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
                  await actions.deleteAttachment(paymentId, attachmentId);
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
          <AlertDescription className="flex flex-wrap items-center justify-between gap-2">
            <span>{error}</span>
            {failedUpload && (
              <Button
                type="button"
                variant="outline"
                size="sm"
                disabled={actions.pending}
                aria-label={t("attachmentRetryUpload")}
                onClick={() => void uploadAttempt(failedUpload)}
              >
                <Icon name="undo" className="size-3.5 shrink-0" />
                <span>{t("attachmentRetryShort")}</span>
              </Button>
            )}
          </AlertDescription>
        </Alert>
      )}

      {canAttach &&
        slotsLeft > 0 &&
        attachments.length < MAX_ENTRY_ATTACHMENTS && (
          <div className="space-y-2 rounded-xl border border-dashed border-border p-3">
            <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
              <div className="shrink-0">
                <SegmentedControl
                  size="md"
                  aria-label={t("paymentAttachmentsTitle")}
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
