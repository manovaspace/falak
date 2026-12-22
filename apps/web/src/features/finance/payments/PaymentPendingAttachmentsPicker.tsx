"use client";

import { Alert, AlertDescription, Badge, Button, Input } from "@manovaspace/ui";
import { useRef, useState } from "react";
import Icon from "../../../components/Icon";
import { MAX_ENTRY_ATTACHMENTS } from "../../../lib/entry-rules";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";
import { compressReceiptFile } from "../model/image-compression";
import {
  hasAcceptedFileMagicBytes,
  transactionFileError,
} from "../model/transaction-wizard";

/**
 * Compact optional multi-file picker for payment creation sheets.
 * Defaults uploads to `kind = "receipt"` with no extra caption/kind friction.
 */
export function PaymentPendingAttachmentsPicker({
  files,
  onChange,
  disabled = false,
}: {
  files: readonly File[];
  onChange: (next: File[]) => void;
  disabled?: boolean;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const inputRef = useRef<HTMLInputElement>(null);
  const [error, setError] = useState<string | null>(null);
  const [processing, setProcessing] = useState(false);

  const slotsLeft = Math.max(0, MAX_ENTRY_ATTACHMENTS - files.length);

  async function handlePicked(picked: FileList | null) {
    if (!picked || picked.length === 0) return;
    setError(null);
    setProcessing(true);
    try {
      const next = [...files];
      for (const file of Array.from(picked)) {
        if (next.length >= MAX_ENTRY_ATTACHMENTS) {
          setError(t("attachmentUploadRejected"));
          break;
        }
        if (file.size <= 0) {
          setError(t("attachmentUploadRejected"));
          continue;
        }
        const fileErr = transactionFileError(file);
        if (fileErr) {
          setError(t(fileErr));
          continue;
        }
        if (!(await hasAcceptedFileMagicBytes(file))) {
          setError(t("transactionFileType"));
          continue;
        }
        const processed = await compressReceiptFile(file);
        const processedErr = transactionFileError(processed);
        if (processedErr) {
          setError(t(processedErr));
          continue;
        }
        next.push(processed);
      }
      onChange(next);
    } finally {
      setProcessing(false);
    }
  }

  return (
    <div className="space-y-2 rounded-xl border border-dashed border-border p-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <div className="min-w-0 space-y-0.5">
          <div className="flex items-center gap-1.5">
            <span className="text-xs font-semibold text-foreground">
              {t("paymentAttachReceipt")}
            </span>
            {files.length > 0 && (
              <Badge variant="secondary">
                {t("paymentAttachSelectedCount").replace(
                  "{n}",
                  localizeDigits(String(files.length)),
                )}
              </Badge>
            )}
          </div>
          <p className="m-0 text-xs text-muted-foreground">
            {t("paymentAttachHint")}
          </p>
        </div>

        <Input
          ref={inputRef}
          type="file"
          multiple
          accept=".jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf"
          className="hidden"
          disabled={disabled || processing || slotsLeft === 0}
          onChange={(e) => {
            const list = e.target.files;
            e.target.value = "";
            void handlePicked(list);
          }}
        />
        <Button
          type="button"
          variant="outline"
          size="touch"
          className="shrink-0"
          disabled={disabled || processing || slotsLeft === 0}
          onClick={() => inputRef.current?.click()}
        >
          <Icon name="paperclip" className="size-4" />
          <span>{t("addAttachment")}</span>
        </Button>
      </div>

      {files.length > 0 && (
        <ul className="m-0 list-none space-y-1.5 p-0">
          {files.map((file, index) => (
            <li
              key={`${file.name}-${file.size}-${index}`}
              className="flex items-center justify-between gap-2 rounded-lg bg-muted/40 px-2.5 py-1.5"
            >
              <div className="flex min-w-0 items-center gap-2">
                <Icon
                  name={file.type === "application/pdf" ? "receipt" : "camera"}
                  className="size-4 shrink-0 text-muted-foreground"
                />
                <span className="truncate text-xs font-medium text-foreground">
                  {file.name}
                </span>
                <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                  {formatFileSize(file.size, locale, localizeDigits, t)}
                </span>
              </div>
              {!disabled && (
                <Button
                  type="button"
                  variant="ghost"
                  size="touch"
                  className="shrink-0"
                  aria-label={t("paymentAttachRemoveSelected")}
                  onClick={() => onChange(files.filter((_, i) => i !== index))}
                >
                  <Icon name="close" className="size-4 text-muted-foreground" />
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}

      {error && (
        <Alert variant="destructive" role="alert">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
    </div>
  );
}
