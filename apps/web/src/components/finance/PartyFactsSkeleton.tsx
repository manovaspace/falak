"use client";

import { Skeleton } from "@manovaspace/ui";
import { useLoadingLabel } from "../loading/LoadingSpinner";

/**
 * Placeholder for the facts grid of a party sheet. Mirrors PartyFact cells:
 * the same grid, cell padding, label line and value line, with `half` cells
 * sharing a row and `full` cells taking it.
 */
export function PartyFactsSkeleton({
  cells,
}: {
  cells: readonly ("half" | "full")[];
}) {
  const label = useLoadingLabel();
  return (
    <div className="grid grid-cols-2 gap-3 text-xs" aria-busy="true">
      <span className="sr-only" role="status">
        {label}
      </span>
      <div aria-hidden="true" className="contents">
        {cells.map((cell, index) => (
          <div
            key={index}
            className={`min-w-0 rounded-lg bg-muted/40 p-2.5 ${cell === "full" ? "col-span-2" : ""}`}
          >
            <Skeleton className="falak-skeleton h-3 w-14 rounded" />
            <Skeleton className="falak-skeleton mt-1.5 h-4 w-3/4 rounded" />
          </div>
        ))}
      </div>
    </div>
  );
}
