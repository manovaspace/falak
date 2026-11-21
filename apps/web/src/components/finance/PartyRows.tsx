"use client";

import { Row, RowList, Skeleton } from "@manovaspace/ui";
import { useLoadingLabel } from "../loading/LoadingSpinner";

/**
 * Placeholder rows shaped like the party rows: a title line and a detail line,
 * inside the same flush list and gutter.
 */
export function PartyRowsSkeleton({ rows = 5 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <RowList variant="flush">
      <span className="sr-only" role="status">
        {label}
      </span>
      {Array.from({ length: rows }, (_, row) => (
        <Row key={row} aria-hidden="true" className="[--ui-row-gutter:0.5rem]">
          <div className="flex w-full min-w-0 flex-col gap-2 py-3">
            <Skeleton className="falak-skeleton h-3.5 w-3/5 rounded" />
            <Skeleton className="falak-skeleton h-3 w-2/5 rounded" />
          </div>
        </Row>
      ))}
    </RowList>
  );
}
