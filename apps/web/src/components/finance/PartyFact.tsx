"use client";

import { cn } from "@manovaspace/ui";
import type { ReactNode } from "react";

/** One labelled fact in a party detail sheet, in the same cell style as the expense facts. */
export function PartyFact({
  label,
  children,
  className,
  ltr,
}: {
  label: string;
  children: ReactNode;
  className?: string;
  /** Latin values such as phone numbers and card numbers read left to right. */
  ltr?: boolean;
}) {
  return (
    <div className={cn("min-w-0 rounded-lg bg-muted/40 p-2.5", className)}>
      <span className="block text-[11px] text-muted-foreground">{label}</span>
      <span className="mt-0.5 block break-words font-semibold text-foreground">
        {/* The value reads left to right but aligns with the other facts. */}
        {ltr ? (
          <span dir="ltr" className="tabular-nums">
            {children}
          </span>
        ) : (
          children
        )}
      </span>
    </div>
  );
}
