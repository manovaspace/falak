"use client";

import { Dialog, DialogContent, DialogTitle } from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { LoadingSpinner } from "../../../components/loading/LoadingSpinner";
import { IconButton } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import type { Transaction } from "../../../lib/store";
import { lightboxView } from "../../../lib/transaction-lightbox";
import { useTransactionFile } from "../api/attachments";

/** Full-size transaction image over the details dialog; shows the picture only. */
export function TransactionLightbox({
  transaction,
  open,
  onOpenChange,
}: {
  transaction: Pick<Transaction, "id">;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useI18n();
  const { url, failed, retry } = useTransactionFile(transaction.id, open);
  // Load state belongs to one picture: it is keyed by the url, so a new
  // picture starts from scratch without an effect that could race the image's
  // own load event.
  const [image, setImage] = useState<{
    url?: string;
    loaded: boolean;
    broken: boolean;
  }>({ loaded: false, broken: false });
  const imageLoaded = image.url === url && image.loaded;
  const imageBroken = image.url === url && image.broken;

  const view = lightboxView({ url, failed, imageLoaded, imageBroken });

  const retryLoad = () => {
    setImage({ loaded: false, broken: false });
    retry();
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        aria-modal="true"
        className="w-full max-w-6xl sm:max-w-6xl gap-0 border-0 bg-transparent shadow-none motion-reduce:data-[state=open]:[--tw-enter-scale:1]"
      >
        <DialogTitle className="sr-only">{t("viewFullImage")}</DialogTitle>
        <IconButton
          type="button"
          icon="close"
          label={t("close")}
          onClick={() => onOpenChange(false)}
          className="absolute -top-12 end-0 bg-card text-foreground"
        />
        <div className="relative flex min-h-96 w-full items-center justify-center">
          {view.kind !== "error" && url && (
            <img
              key={url}
              src={url}
              alt={t("transactionDetails")}
              onLoad={() => setImage({ url, loaded: true, broken: false })}
              onError={() => setImage({ url, loaded: false, broken: true })}
              className={`max-h-[80dvh] w-full rounded-2xl bg-card object-contain shadow-2xl transition-opacity duration-200 ease-out ${view.kind === "ready" ? "opacity-100" : "opacity-0"}`}
            />
          )}
          {view.kind === "loading" && (
            <div className="pointer-events-none absolute inset-0 flex items-center justify-center">
              <LoadingSpinner size="lg" />
            </div>
          )}
          {view.kind === "error" && (
            <div className="w-full">
              <InlineLoadError
                message={t("transactionsLoadFailed")}
                onRetry={retryLoad}
              />
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}

export default TransactionLightbox;
