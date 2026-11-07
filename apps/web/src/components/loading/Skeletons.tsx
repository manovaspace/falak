"use client";

import { Skeleton, TableCell, TableRow } from "@manovaspace/ui";
import Icon from "../Icon";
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
              <Skeleton className={`falak-skeleton h-4 rounded ${width}`} />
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
          <Skeleton className="falak-skeleton size-10 shrink-0 rounded-lg" />
          <div className="flex-1 space-y-2">
            <Skeleton className="falak-skeleton h-3.5 w-3/5 rounded" />
            <Skeleton className="falak-skeleton h-3 w-2/5 rounded" />
          </div>
          <Skeleton className="falak-skeleton h-3.5 w-14 rounded" />
        </div>
      ))}
    </div>
  );
}

/** One home-screen activity row with the same wrapper, icon and chevron as ActivityRow. */
export function ActivityRowSkeleton() {
  return (
    <div className="activity-row" aria-hidden="true">
      <span className="activity-row__icon">
        <Skeleton className="falak-skeleton size-full rounded-xl" />
      </span>
      <span className="activity-row__copy">
        <Skeleton className="falak-skeleton h-4 w-2/5 rounded" />
        <Skeleton className="falak-skeleton h-3 w-3/5 rounded" />
      </span>
      <Icon name="chevron" className="activity-row__arrow" />
    </div>
  );
}

/**
 * List page placeholder: header, the ListToolbar row (sort · search · filter)
 * and mobile-sized rows. Used by route and boot states.
 */
export function ListPageSkeleton({ rows = 6 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div className="page space-y-4 p-4">
      <span className="sr-only" role="status">
        {label}
      </span>
      <div className="flex items-center justify-between border-b border-border pb-3">
        <div className="space-y-2">
          <Skeleton className="falak-skeleton h-6 w-32 rounded" />
          <Skeleton className="falak-skeleton h-3.5 w-48 rounded" />
        </div>
        <Skeleton className="falak-skeleton h-9 w-24 rounded-lg" />
      </div>
      <div className="flex items-center gap-2" aria-hidden="true">
        <Skeleton className="falak-skeleton size-11 shrink-0 rounded-xl" />
        <Skeleton className="falak-skeleton h-11 min-w-0 flex-1 rounded-xl" />
        <Skeleton className="falak-skeleton size-11 shrink-0 rounded-xl" />
      </div>
      <div className="pt-2" aria-hidden="true">
        {Array.from({ length: rows }, (_, row) => (
          <div key={row} className="flex items-center gap-3 p-3.5">
            <Skeleton className="falak-skeleton size-12 shrink-0 rounded-lg" />
            <div className="flex-1 space-y-2">
              <Skeleton className="falak-skeleton h-3.5 w-3/5 rounded" />
              <Skeleton className="falak-skeleton h-3 w-2/5 rounded" />
            </div>
          </div>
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
        <Skeleton className="falak-skeleton h-8 w-16 rounded-lg" />
        <Skeleton className="falak-skeleton h-6 w-32 rounded" />
      </div>
      <Skeleton className="falak-skeleton h-10 w-full rounded-lg" />
      <div className="flex gap-2">
        <Skeleton className="falak-skeleton h-8 w-24 rounded-lg" />
        <Skeleton className="falak-skeleton h-8 w-24 rounded-lg" />
      </div>
      <div className="space-y-2">
        {Array.from({ length: rows }, (_, row) => (
          <Skeleton
            key={row}
            className="falak-skeleton h-11 w-full rounded-xl"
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
      className="falak-skeleton mt-2 h-7 w-24 rounded-md"
      aria-hidden="true"
    />
  );
}

/** Reports placeholder: title, segmented control, date navigator, metric cards, chart. */
export function ReportsSkeleton() {
  const label = useLoadingLabel();
  return (
    <div
      className="page space-y-4 max-w-5xl mx-auto px-4 py-6"
      aria-busy="true"
    >
      <span className="sr-only" role="status">
        {label}
      </span>
      <div className="flex items-center justify-between text-xs text-muted-foreground font-medium">
        <Skeleton className="falak-skeleton h-4 w-28 rounded" />
      </div>
      <Skeleton className="falak-skeleton h-10 w-full rounded-xl" />
      <Skeleton className="falak-skeleton h-12 w-full rounded-xl" />
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-3">
        {Array.from({ length: 5 }, (_, i) => (
          <div
            key={i}
            className="bg-card p-3 rounded-xl border border-border flex flex-col gap-2 shadow-xs"
          >
            <Skeleton className="falak-skeleton h-3 w-16 rounded" />
            <Skeleton className="falak-skeleton h-6 w-12 rounded" />
          </div>
        ))}
      </div>
      <Skeleton className="falak-skeleton h-64 w-full rounded-xl" />
    </div>
  );
}
