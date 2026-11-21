"use client";

import { Row, RowList, Skeleton } from "@manovaspace/ui";
import { useLoadingLabel } from "../loading/LoadingSpinner";

/**
 * Placeholder for the expense list: one flush row per ExpenseRow, with the same
 * gutter and the same line order (title, status pill and date, amount).
 */
export function ExpenseRowsSkeleton({ rows = 6 }: { rows?: number }) {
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
            <div className="flex w-full min-w-0 flex-col gap-1 py-3">
              <Skeleton className="falak-skeleton h-3.5 w-3/5 rounded" />
              <div className="flex min-w-0 items-center gap-2">
                <Skeleton className="falak-skeleton h-5 w-14 rounded-md" />
                <Skeleton className="falak-skeleton h-3 w-20 rounded" />
              </div>
              <div className="flex items-center justify-end">
                <Skeleton className="falak-skeleton h-4 w-24 rounded" />
              </div>
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}
