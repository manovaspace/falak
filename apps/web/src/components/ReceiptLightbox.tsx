"use client";

import { Dialog, DialogContent, DialogTitle } from "@manovaspace/ui";
import { useState } from "react";
import { useReceiptFile } from "../lib/data/receipts";
import { useI18n } from "../lib/i18n";
import type { Receipt } from "../lib/store";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import { IconButton } from "./ui";

/** Full-size receipt image over the details dialog; shows the picture only. */
export function ReceiptLightbox({
  receipt,
  open,
  onOpenChange,
}: {
  receipt: Pick<Receipt, "id">;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useI18n();
  const { url } = useReceiptFile(receipt.id, open);
  const [loaded, setLoaded] = useState(false);
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent
        showCloseButton={false}
        aria-modal="true"
        className="w-[min(94vw,72rem)] max-w-none sm:max-w-none gap-0 p-0 border-0 bg-transparent shadow-none rounded-none duration-300 ease-out motion-reduce:data-[state=open]:[--tw-enter-scale:1]"
      >
        <DialogTitle className="sr-only">{t("viewFullImage")}</DialogTitle>
        <IconButton
          type="button"
          icon="close"
          label={t("close")}
          onClick={() => onOpenChange(false)}
          className="absolute -top-12 end-0 bg-card text-foreground"
        />
        <div className="relative flex min-h-[40dvh] w-full items-center justify-center">
          {url && (
            <img
              src={url}
              alt={t("receiptDetails")}
              onLoad={() => setLoaded(true)}
              className={`max-h-[80dvh] w-full rounded-2xl bg-card object-contain shadow-2xl transition-opacity duration-200 ease-out ${loaded ? "opacity-100" : "opacity-0"}`}
            />
          )}
          <div
            className={`pointer-events-none absolute inset-0 flex items-center justify-center transition-opacity duration-200 ease-out ${loaded ? "opacity-0" : "opacity-100"}`}
          >
            <LoadingSpinner size="lg" />
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}

export default ReceiptLightbox;
