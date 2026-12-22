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
      <RowList variant="flush" gutter="sm" aria-hidden="true">
        {Array.from({ length: rows }, (_, row) => (
          <Row key={row} aria-hidden="true">
            <div className="flex min-h-11 w-full min-w-0 flex-col justify-center gap-2 py-1.5">
              <Skeleton className="h-3.5 w-3/5" />
              <Skeleton className="h-3 w-2/5" />
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}
