import { Button, Field, Input, SelectableOptionCard } from "@manovaspace/ui";
import { PickerTrigger, ResponsiveSheet } from "@manovaspace/ui/experimental";
import Icon from "../../../components/Icon";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";

export type UnifiedAttachmentItem = {
  key: string;
  isPrimary: boolean;
  id?: string;
  name: string;
  size: number;
  kind: "receipt" | "other";
  caption: string;
  previewUrl: string;
};

/** Full-width photo-first attachment card with type picker, description, and bin delete. */
export function ExpenseWizardAttachmentCard({
  item,
  onPreview,
  onOpenKindPicker,
  onChangeCaption,
  onRequestRemove,
}: {
  item: UnifiedAttachmentItem;
  onPreview: (url: string) => void;
  onOpenKindPicker: () => void;
  onChangeCaption: (caption: string) => void;
  onRequestRemove: () => void;
}) {
  const { t, locale, localizeDigits } = useI18n();

  return (
    <div className="rounded-2xl border border-border bg-card overflow-hidden shadow-xs">
      {item.previewUrl ? (
        <div className="relative w-full h-44 bg-muted/30 overflow-hidden">
          <img
            src={item.previewUrl}
            alt={item.name}
            className="size-full object-contain"
          />
          <Button
            type="button"
            variant="secondary"
            size="sm"
            onClick={() => onPreview(item.previewUrl)}
            aria-label={t("viewFullImage")}
            className="absolute bottom-2 end-2"
          >
            <Icon name="search" className="size-3.5" />
            <span>{t("viewFullImage")}</span>
          </Button>
        </div>
      ) : (
        <div className="w-full h-24 bg-muted/30 flex flex-col items-center justify-center gap-1 text-muted-foreground px-4">
          <Icon name="receipt" className="size-7" />
          <span className="text-xs truncate max-w-full">{item.name}</span>
        </div>
      )}

      <div className="p-3.5 space-y-3 border-t border-border">
        <div className="flex items-center justify-between gap-2">
          <div className="min-w-0 flex items-center gap-2">
            <span className="text-xs font-medium text-foreground truncate">
              {item.name}
            </span>
            <span className="text-xs text-muted-foreground tabular-nums shrink-0">
              {formatFileSize(item.size, locale, localizeDigits, t)}
            </span>
          </div>
          <Button
            type="button"
            variant="ghost"
            size="icon-touch"
            aria-label={t("removeImage")}
            onClick={onRequestRemove}
          >
            <Icon name="waste" className="size-4 text-destructive" />
          </Button>
        </div>

        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <Field
            label={t("attachmentKindLabel")}
            htmlFor={`att-kind-${item.key}`}
          >
            <PickerTrigger
              id={`att-kind-${item.key}`}
              size="touch"
              label={
                item.kind === "receipt"
                  ? t("attachmentKindReceipt")
                  : t("attachmentKindOther")
              }
              placeholder={t("attachmentKindLabel")}
              changeLabel={t("change")}
              onClick={onOpenKindPicker}
            />
          </Field>
          <Field
            label={t("attachmentCaptionLabel")}
            htmlFor={`att-caption-${item.key}`}
          >
            <Input
              id={`att-caption-${item.key}`}
              size="touch"
              value={item.caption}
              onChange={(e) => onChangeCaption(e.target.value)}
              placeholder={t("attachmentCaptionPlaceholder")}
            />
          </Field>
        </div>
      </div>
    </div>
  );
}

/** Bottom sheet for picking an attachment type (`receipt` | `other`, extensible). */
export function AttachmentKindSheet({
  open,
  value,
  onClose,
  onSelect,
}: {
  open: boolean;
  value: "receipt" | "other";
  onClose: () => void;
  onSelect: (next: "receipt" | "other") => void;
}) {
  const { t } = useI18n();
  return (
    <ResponsiveSheet
      open={open}
      onOpenChange={(isOpen) => {
        if (!isOpen) onClose();
      }}
      title={t("attachmentKindSheetTitle")}
      closeLabel={t("close")}
    >
      <div className="space-y-2.5">
        <SelectableOptionCard
          name="attachment-kind-sheet"
          value="receipt"
          selected={value === "receipt"}
          onSelect={() => onSelect("receipt")}
          label={t("attachmentKindReceipt")}
          description={t("attachmentKindReceiptDesc")}
        />
        <SelectableOptionCard
          name="attachment-kind-sheet"
          value="other"
          selected={value === "other"}
          onSelect={() => onSelect("other")}
          label={t("attachmentKindOther")}
          description={t("attachmentKindOtherDesc")}
        />
      </div>
    </ResponsiveSheet>
  );
}
