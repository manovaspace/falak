"use client";

import { SegmentedControl } from "@manovaspace/ui";
import type { CreateEntryKind } from "../../../lib/entry-rules";
import { useI18n } from "../../../lib/i18n";

export function EntryTypeSelector({
  value,
  allowedTypes,
  onChange,
}: {
  value: CreateEntryKind;
  allowedTypes: readonly CreateEntryKind[];
  onChange: (next: CreateEntryKind) => void;
}) {
  const { t } = useI18n();
  if (allowedTypes.length <= 1) return null;

  const labels: Record<CreateEntryKind, string> = {
    out: t("entryTypeOut"),
    in: t("entryTypeIn"),
    transfer: t("entryTypeTransfer"),
  };

  return (
    <div className="mb-4">
      <SegmentedControl
        size="md"
        aria-label={t("entryTypeLabel")}
        value={value}
        onChange={(next) => {
          if (allowedTypes.includes(next as CreateEntryKind)) {
            onChange(next as CreateEntryKind);
          }
        }}
        options={allowedTypes.map((kind) => ({
          value: kind,
          label: labels[kind],
        }))}
      />
    </div>
  );
}
