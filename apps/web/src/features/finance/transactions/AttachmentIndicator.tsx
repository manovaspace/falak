"use client";

import Icon from "../../../components/Icon";
import { useI18n } from "../../../lib/i18n";

/** Non-interactive paperclip + localized attachment count for an transaction row. */
export function AttachmentIndicator({ count }: { count: number }) {
  const { localizeDigits } = useI18n();
  if (count <= 0) return null;
  return (
    <span
      aria-hidden="true"
      className="inline-flex items-center gap-1 text-muted-foreground"
    >
      <Icon name="paperclip" className="size-3.5 shrink-0" />
      <span>{localizeDigits(String(count))}</span>
    </span>
  );
}
