"use client";

import type { PaymentAttachment } from "@falak/core/api/generated";
import { Button, cn } from "@manovaspace/ui";
import { useState } from "react";
import Icon from "../../../components/Icon";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import { usePaymentAttachmentFile } from "../api/payment-attachments";

function PaymentAttachmentChip({
  paymentId,
  attachment,
  voided,
}: {
  paymentId: string;
  attachment: PaymentAttachment;
  voided: boolean;
}) {
  const { t } = useI18n();
  const isImage = attachment.media_type.startsWith("image/");
  const file = usePaymentAttachmentFile(paymentId, attachment.id, isImage);
  const [previewOpen, setPreviewOpen] = useState(false);

  async function downloadPdf() {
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

  return (
    <>
      <div className={cn("max-w-full", voided && "opacity-60")}>
        <Button
          type="button"
          variant="outline"
          size="sm"
          className="max-w-full"
          onClick={() => {
            if (isImage) {
              setPreviewOpen(true);
            } else {
              void downloadPdf();
            }
          }}
        >
          <Icon
            name={isImage ? "camera" : "receipt"}
            className="size-3.5 shrink-0"
          />
          <span className="truncate text-xs">
            {attachment.caption || attachment.original_filename}
          </span>
        </Button>
      </div>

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
    </>
  );
}

/** Read-only inline attachment chips rendered inside ExpensePaymentsTimeline rows. */
export function PaymentAttachmentChips({
  paymentId,
  attachments,
  voided = false,
}: {
  paymentId: string;
  attachments?: readonly PaymentAttachment[];
  voided?: boolean;
}) {
  if (!attachments || attachments.length === 0) return null;
  return (
    <div className="flex flex-wrap gap-1.5 pt-1">
      {attachments.map((att) => (
        <PaymentAttachmentChip
          key={att.id}
          paymentId={paymentId}
          attachment={att}
          voided={voided}
        />
      ))}
    </div>
  );
}
