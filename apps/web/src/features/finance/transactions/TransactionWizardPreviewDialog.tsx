import {
  Button,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@manovaspace/ui";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../lib/i18n";
import {
  type AttachmentFileLoader,
  isPdfAttachment,
  revokeObjectPreviewUrl,
  type WizardAttachment,
} from "../model/transaction-attachments";
import { AttachmentDocumentAction } from "./AttachmentDocumentAction";

/** Loads one attachment without changing its upload state. */
export function TransactionWizardPreviewDialog({
  open,
  onOpenChange,
  previewUrl = "",
  attachment,
  loadAttachmentFile,
  onRetry,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  previewUrl?: string;
  attachment?: WizardAttachment | null;
  loadAttachmentFile?: AttachmentFileLoader;
  onRetry?: () => void;
}) {
  const { t } = useI18n();
  const [loadedUrl, setLoadedUrl] = useState<string>();
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const loaderRef = useRef(loadAttachmentFile);
  loaderRef.current = loadAttachmentFile;
  const sourceUrl = attachment?.previewUrl || previewUrl;
  const isPdf = attachment ? isPdfAttachment(attachment) : false;
  const attachmentId = attachment?.id;
  const file = attachment?.file;

  useEffect(() => {
    setLoadedUrl(undefined);
    setFailed(false);
    setLoading(false);
    if (
      !open ||
      sourceUrl ||
      isPdf ||
      (!file && !loaderRef.current) ||
      !attachmentId
    )
      return;
    let cancelled = false;
    let ownedUrl: string | undefined;
    setLoading(true);
    void Promise.resolve(file ?? loaderRef.current!(attachment!))
      .then((blob) => {
        if (cancelled) return;
        ownedUrl = URL.createObjectURL(blob);
        setLoadedUrl(ownedUrl);
      })
      .catch(() => {
        if (!cancelled) setFailed(true);
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => {
      cancelled = true;
      revokeObjectPreviewUrl(ownedUrl);
    };
  }, [open, sourceUrl, isPdf, attachmentId, file, attempt]);

  const filename = attachment?.name || t("transactionImage");
  const url = sourceUrl || loadedUrl;
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl w-full">
        <DialogHeader>
          <DialogTitle>{filename}</DialogTitle>
          <DialogDescription className="sr-only">
            {t("attachmentPreviewNamed").replace("{name}", filename)}
          </DialogDescription>
        </DialogHeader>
        {isPdf && attachment ? (
          <AttachmentDocumentAction
            key={attachment.id}
            item={attachment}
            loadFile={loadAttachmentFile}
          />
        ) : loading ? (
          <p role="status">{t("attachmentPreviewLoading")}</p>
        ) : url && !failed ? (
          <div className="overflow-auto p-2 flex items-center justify-center max-h-[75vh]">
            <img
              src={url}
              alt={filename}
              decoding="async"
              onError={() => setFailed(true)}
              className="max-h-[70vh] w-auto object-contain rounded-lg"
            />
          </div>
        ) : (
          <div className="space-y-3">
            <p role="alert">{t("attachmentPreviewFailed")}</p>
            <Button
              type="button"
              size="touch"
              onClick={() => {
                setFailed(false);
                setAttempt((value) => value + 1);
                onRetry?.();
              }}
            >
              {t("attachmentRetryPreview")}
            </Button>
          </div>
        )}
        <DialogFooter>
          <Button
            type="button"
            variant="secondary"
            size="touch"
            onClick={() => onOpenChange(false)}
          >
            {t("back")}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
