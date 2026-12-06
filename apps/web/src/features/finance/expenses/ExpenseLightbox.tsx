"use client";

import { Dialog, DialogContent, DialogTitle } from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { LoadingSpinner } from "../../../components/loading/LoadingSpinner";
import { IconButton } from "../../../components/ui";
import { useExpenseFile } from "../../../lib/data/expenses";
import { lightboxView } from "../../../lib/expense-lightbox";
import { useI18n } from "../../../lib/i18n";
import type { Expense } from "../../../lib/store";

/** Full-size expense image over the details dialog; shows the picture only. */
export function ExpenseLightbox({
  expense,
  open,
  onOpenChange,
}: {
  expense: Pick<Expense, "id">;
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useI18n();
  const { url, failed, retry } = useExpenseFile(expense.id, open);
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
        className="w-full max-w-6xl sm:max-w-6xl gap-0 p-0 border-0 bg-transparent shadow-none rounded-none duration-300 ease-out motion-reduce:data-[state=open]:[--tw-enter-scale:1]"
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
              alt={t("expenseDetails")}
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
                message={t("expensesLoadFailed")}
                onRetry={retryLoad}
              />
            </div>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}

export default ExpenseLightbox;
