"use client";

import { Row, RowList, Skeleton } from "@manovaspace/ui";
import { useLoadingLabel } from "../../components/loading/LoadingSpinner";

/**
 * Placeholder rows shaped like the party rows: a title line and a detail line,
 * inside the same flush list and gutter.
 */
export function PartyRowsSkeleton({ rows = 5 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div>
      <span className="sr-only" role="status">
        {label}
      </span>
      <RowList variant="flush" aria-hidden="true">
        {Array.from({ length: rows }, (_, row) => (
          <Row
            key={row}
            aria-hidden="true"
            className="[--ui-row-gutter:0.5rem]"
          >
            <div className="flex w-full min-w-0 flex-col gap-2 py-3">
              <Skeleton className="h-3.5 w-3/5 rounded" />
              <Skeleton className="h-3 w-2/5 rounded" />
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}
