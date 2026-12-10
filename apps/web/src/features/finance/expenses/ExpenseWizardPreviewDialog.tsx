import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@manovaspace/ui";
import { useI18n } from "../../../lib/i18n";

/** Full-size receipt preview modal lightbox for ExpenseWizard. */
export function ExpenseWizardPreviewDialog({
  open,
  onOpenChange,
  previewUrl,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  previewUrl: string;
}) {
  const { t } = useI18n();
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-3xl w-full">
        <DialogHeader>
          <DialogTitle>{t("expenseImage")}</DialogTitle>
          <DialogDescription className="sr-only">
            {t("expenseImage")}
          </DialogDescription>
        </DialogHeader>
        {previewUrl && (
          <div className="overflow-auto p-2 flex items-center justify-center max-h-[75vh]">
            <img
              src={previewUrl}
              alt="Full expense"
              className="max-h-[70vh] w-auto object-contain rounded-lg"
            />
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
