"use client";

import { Row, RowList, Skeleton } from "@manovaspace/ui";
import { useLoadingLabel } from "../../../components/loading/LoadingSpinner";

/**
 * Product sizing wrapper around kit Skeleton so height and radius live on a
 * wrapper element instead of overriding the kit component.
 */
function SkeletonBox({ className }: { className: string }) {
  return (
    <div className={`flex ${className}`}>
      <Skeleton className="w-full" />
    </div>
  );
}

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
              <SkeletonBox className="h-3.5 w-3/5 overflow-hidden rounded" />
              <div className="flex min-w-0 items-center gap-2">
                <SkeletonBox className="h-5 w-14" />
                <SkeletonBox className="h-3 w-20 overflow-hidden rounded" />
              </div>
              <div className="flex items-center justify-end">
                <SkeletonBox className="h-4 w-24 overflow-hidden rounded" />
              </div>
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}
