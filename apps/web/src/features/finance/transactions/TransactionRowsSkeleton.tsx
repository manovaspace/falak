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
 * Placeholder for the transaction list: one flush row per TransactionRow, with the same
 * gutter and the same line order (title, status pill and date, amount).
 */
export function TransactionRowsSkeleton({ rows = 6 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div>
      <span className="sr-only" role="status">
        {label}
      </span>
      <RowList variant="flush" gutter="sm" aria-hidden="true">
        {Array.from({ length: rows }, (_, row) => (
          <Row
            key={row}
            aria-hidden="true"
            leading={
              <SkeletonBox className="size-8 shrink-0 overflow-hidden rounded-xl md:size-10" />
            }
          >
            <div className="flex min-h-11 w-full min-w-0 items-start py-1.5">
              <div className="flex min-w-0 flex-1 flex-col gap-2">
                <SkeletonBox className="h-3.5 w-3/5 overflow-hidden rounded" />
                <div className="flex min-w-0 items-start justify-between gap-3">
                  <SkeletonBox className="h-3 w-20 overflow-hidden rounded" />
                  <div className="flex shrink-0 flex-col items-end gap-1.5">
                    <SkeletonBox className="h-4 w-24 overflow-hidden rounded" />
                    <SkeletonBox className="h-5.5 w-16 overflow-hidden rounded-full" />
                  </div>
                </div>
              </div>
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}
