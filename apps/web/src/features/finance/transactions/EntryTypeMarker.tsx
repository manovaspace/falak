"use client";

import { cn } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import type { IconName } from "../../../lib/icon-name";
import type { Transaction } from "../../../lib/store";

type EntryType = NonNullable<Transaction["type"]>;

const MARKER_META: Record<EntryType, { icon: IconName; className: string }> = {
  out: {
    icon: "arrowOut",
    className: "bg-avatar-sand-soft text-avatar-sand",
  },
  in: {
    icon: "arrowIn",
    className: "bg-avatar-sage-soft text-avatar-sage",
  },
  transfer: {
    icon: "transfer",
    className: "bg-tone-blue-soft text-tone-blue",
  },
  opening: {
    icon: "flag",
    className: "bg-tone-slate-soft text-tone-slate",
  },
  adjustment: {
    icon: "adjust",
    className: "bg-tone-gold-soft text-tone-gold",
  },
  reversal: {
    icon: "undo",
    className: "bg-avatar-clay-soft text-avatar-clay",
  },
};

/** Leading icon marker identifying the entry type in an transaction list row. */
export function EntryTypeMarker({
  type,
  muted = false,
}: {
  type?: Transaction["type"];
  muted?: boolean;
}) {
  const meta = MARKER_META[type ?? "out"];
  return (
    <span
      aria-hidden="true"
      className={cn(
        "size-8 md:size-10 shrink-0 rounded-xl inline-flex items-center justify-center",
        meta.className,
        muted && "opacity-60",
      )}
    >
      <Icon name={meta.icon} className="size-4 md:size-5" />
    </span>
  );
}
