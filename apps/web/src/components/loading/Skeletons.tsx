"use client";

import { Skeleton, TableCell, TableRow } from "@manovaspace/ui";
import { useLoadingLabel } from "./LoadingSpinner";

/**
 * Placeholder rows for a table body. Each cell takes a width class so the
 * columns line up with the real table and the layout does not jump on load.
 */
export function TableRowsSkeleton({
  widths,
  rows = 6,
}: {
  widths: string[];
  rows?: number;
}) {
  const label = useLoadingLabel();
  return (
    <>
      {Array.from({ length: rows }, (_, row) => (
        <TableRow key={row} className="hover:bg-transparent">
          {widths.map((width, col) => (
            <TableCell key={col} className="py-3 px-4">
              {col === 0 && <span className="sr-only">{label}</span>}
              <Skeleton className={`fryto-skeleton h-4 rounded ${width}`} />
            </TableCell>
          ))}
        </TableRow>
      ))}
    </>
  );
}

/** Mobile counterpart of a table: a thumbnail, two lines and a trailing value. */
export function MobileRowsSkeleton({ rows = 5 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div className="divide-y divide-border">
      <span className="sr-only">{label}</span>
      {Array.from({ length: rows }, (_, row) => (
        <div
          key={row}
          className="flex items-center gap-3 p-3.5"
          aria-hidden="true"
        >
          <Skeleton className="fryto-skeleton size-10 shrink-0 rounded-lg" />
          <div className="flex-1 space-y-2">
            <Skeleton className="fryto-skeleton h-3.5 w-3/5 rounded" />
            <Skeleton className="fryto-skeleton h-3 w-2/5 rounded" />
          </div>
          <Skeleton className="fryto-skeleton h-3.5 w-14 rounded" />
        </div>
      ))}
    </div>
  );
}

/** Page placeholder: header, toolbar and a stack of rows. Used by route and boot states. */
export function ListPageSkeleton({ rows = 6 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div className="page space-y-4 p-4">
      <span className="sr-only" role="status">
        {label}
      </span>
      <div className="flex items-center justify-between border-b border-border pb-3">
        <div className="space-y-2">
          <Skeleton className="fryto-skeleton h-6 w-32 rounded" />
          <Skeleton className="fryto-skeleton h-3.5 w-48 rounded" />
        </div>
        <Skeleton className="fryto-skeleton h-9 w-24 rounded-lg" />
      </div>
      <div className="flex flex-wrap items-center gap-2">
        <Skeleton className="fryto-skeleton h-8 w-32 rounded-lg" />
        <Skeleton className="fryto-skeleton h-8 w-32 rounded-lg" />
        <Skeleton className="fryto-skeleton h-8 w-44 rounded-lg" />
      </div>
      <div className="space-y-2 pt-2">
        {Array.from({ length: rows }, (_, row) => (
          <Skeleton
            key={row}
            className="fryto-skeleton h-14 w-full rounded-xl"
          />
        ))}
      </div>
    </div>
  );
}

/** Picker placeholder: back link, search field, chips and a list of selectable rows. */
export function ItemPickerSkeleton({ rows = 8 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div className="page space-y-4 p-4">
      <span className="sr-only" role="status">
        {label}
      </span>
      <div className="flex items-center gap-2 border-b border-border pb-3">
        <Skeleton className="fryto-skeleton h-8 w-16 rounded-lg" />
        <Skeleton className="fryto-skeleton h-6 w-32 rounded" />
      </div>
      <Skeleton className="fryto-skeleton h-10 w-full rounded-lg" />
      <div className="flex gap-2">
        <Skeleton className="fryto-skeleton h-8 w-24 rounded-lg" />
        <Skeleton className="fryto-skeleton h-8 w-24 rounded-lg" />
      </div>
      <div className="space-y-2">
        {Array.from({ length: rows }, (_, row) => (
          <Skeleton
            key={row}
            className="fryto-skeleton h-11 w-full rounded-xl"
          />
        ))}
      </div>
    </div>
  );
}

/** Metric card value placeholder, sized like a text-2xl figure. */
export function MetricSkeleton() {
  return (
    <Skeleton
      className="fryto-skeleton mt-2 h-7 w-24 rounded-md"
      aria-hidden="true"
    />
  );
}
