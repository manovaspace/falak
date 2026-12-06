"use client";

import { Badge, Button, Input, SegmentedControl } from "@manovaspace/ui";
import { useRef, useState } from "react";
import Icon from "../../../components/Icon";
import {
  MAX_ENTRY_ATTACHMENTS,
  remainingAttachmentSlots,
  validateAttachmentCaption,
} from "../../../lib/entry-rules";
import { formatFileSize } from "../../../lib/file-size";
import { useI18n } from "../../../lib/i18n";

const MAX_FILE_BYTES = 10 * 1024 * 1024;
const ACCEPTED_TYPES = ["image/jpeg", "image/png", "application/pdf"];

export type PendingEntryAttachment = {
  id: string;
  file: File;
  kind: "receipt" | "other";
  caption: string;
};

export function EntryExtraAttachmentsPanel({
  primaryAttachedCount,
  primaryKind,
  primaryCaption,
  onPrimaryKindChange,
  onPrimaryCaptionChange,
  items,
  onAdd,
  onUpdate,
  onRemove,
  requiredHint,
}: {
  primaryAttachedCount: number;
  primaryKind: "receipt" | "other";
  primaryCaption: string;
  onPrimaryKindChange: (kind: "receipt" | "other") => void;
  onPrimaryCaptionChange: (caption: string) => void;
  items: readonly PendingEntryAttachment[];
  onAdd: (item: PendingEntryAttachment) => void;
  onUpdate: (
    id: string,
    patch: Partial<Pick<PendingEntryAttachment, "kind" | "caption">>,
  ) => void;
  onRemove: (id: string) => void;
  requiredHint?: string;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const extraFileRef = useRef<HTMLInputElement>(null);
  const [nextKind, setNextKind] = useState<"receipt" | "other">("receipt");
  const [nextCaption, setNextCaption] = useState("");
  const [error, setError] = useState<string | null>(null);

  const totalCount = primaryAttachedCount + items.length;
  const slotsLeft = remainingAttachmentSlots(totalCount);

  function handlePicked(picked: File | undefined) {
    if (!picked) return;
    setError(null);
    if (!ACCEPTED_TYPES.includes(picked.type)) {
      setError(t("expenseFileType"));
      return;
    }
    if (picked.size > MAX_FILE_BYTES) {
      setError(t("expenseFileTooLarge"));
      return;
    }
    const captionErr = validateAttachmentCaption(nextCaption);
    if (captionErr) {
      setError(t(captionErr));
      return;
    }
    onAdd({
      id: `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
      file: picked,
      kind: nextKind,
      caption: nextCaption.trim(),
    });
    setNextCaption("");
  }

  return (
    <div className="mt-4 space-y-3">
      {requiredHint && (
        <p className="m-0 text-xs text-muted-foreground">{requiredHint}</p>
      )}

      {primaryAttachedCount > 0 && (
        <div className="rounded-xl border border-border bg-card p-3 space-y-2">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div className="shrink-0">
              <SegmentedControl
                size="md"
                aria-label={t("attachmentsTitle")}
                value={primaryKind}
                onChange={(val) =>
                  onPrimaryKindChange(val === "other" ? "other" : "receipt")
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
                value={primaryCaption}
                onChange={(e) => onPrimaryCaptionChange(e.target.value)}
                placeholder={t("attachmentCaptionPlaceholder")}
              />
            </div>
          </div>
        </div>
      )}

      {items.length > 0 && (
        <div className="space-y-2">
          {items.map((item) => (
            <div
              key={item.id}
              className="rounded-xl border border-border bg-muted/30 p-3 space-y-2"
            >
              <div className="flex items-center justify-between gap-2">
                <div className="flex items-center gap-2 min-w-0">
                  <Badge variant="outline">
                    {item.kind === "receipt"
                      ? t("attachmentKindReceipt")
                      : t("attachmentKindOther")}
                  </Badge>
                  <span className="truncate text-xs font-medium text-foreground">
                    {item.file.name}
                  </span>
                  <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                    {formatFileSize(item.file.size, locale, localizeDigits, t)}
                  </span>
                </div>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label={t("removeAttachment")}
                  onClick={() => onRemove(item.id)}
                >
                  <Icon name="close" className="size-4" />
                </Button>
              </div>
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
                <div className="shrink-0">
                  <SegmentedControl
                    size="md"
                    aria-label={t("attachmentsTitle")}
                    value={item.kind}
                    onChange={(val) =>
                      onUpdate(item.id, {
                        kind: val === "other" ? "other" : "receipt",
                      })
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
                    value={item.caption}
                    onChange={(e) =>
                      onUpdate(item.id, { caption: e.target.value })
                    }
                    placeholder={t("attachmentCaptionPlaceholder")}
                  />
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {error && <p className="m-0 text-xs text-destructive">{error}</p>}

      {slotsLeft > 0 && totalCount < MAX_ENTRY_ATTACHMENTS && (
        <div className="rounded-xl border border-dashed border-border p-3">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
            <div className="shrink-0">
              <SegmentedControl
                size="md"
                aria-label={t("attachmentsTitle")}
                value={nextKind}
                onChange={(val) =>
                  setNextKind(val === "other" ? "other" : "receipt")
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
                value={nextCaption}
                onChange={(e) => setNextCaption(e.target.value)}
                placeholder={t("attachmentCaptionPlaceholder")}
              />
            </div>
            <Input
              ref={extraFileRef}
              type="file"
              accept=".jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf"
              className="hidden"
              onChange={(e) => {
                const picked = e.target.files?.[0];
                e.target.value = "";
                handlePicked(picked);
              }}
            />
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => extraFileRef.current?.click()}
            >
              <Icon name="plus" className="size-4" />
              <span>{t("addAttachment")}</span>
            </Button>
          </div>
        </div>
      )}
    </div>
  );
}
