"use client";

import { Row, RowList, Skeleton, TableCell, TableRow } from "@manovaspace/ui";
import { ToneIcon } from "../ToneIcon";
import { useLoadingLabel } from "./LoadingSpinner";

/**
 * Product sizing wrapper around kit Skeleton so height and radius live on a
 * wrapper element instead of overriding the kit component.
 */
function SkeletonBox({
  className,
  "aria-hidden": ariaHidden,
}: {
  className: string;
  "aria-hidden"?: boolean | "true" | "false";
}) {
  return (
    <div className={`flex ${className}`} aria-hidden={ariaHidden}>
      <Skeleton className="w-full" />
    </div>
  );
}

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
            <TableCell key={col}>
              <div className="py-1 px-2">
                {col === 0 && <span className="sr-only">{label}</span>}
                <SkeletonBox className={`h-4 ${width}`} />
              </div>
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
    <div>
      <span className="sr-only">{label}</span>
      <RowList variant="flush" aria-hidden="true">
        {Array.from({ length: rows }, (_, row) => (
          <Row
            key={row}
            aria-hidden="true"
            leading={
              <SkeletonBox className="size-10 shrink-0 overflow-hidden rounded-lg" />
            }
            trailing={<SkeletonBox className="h-3.5 w-14" />}
          >
            <div className="flex-1 space-y-2">
              <SkeletonBox className="h-3.5 w-3/5" />
              <SkeletonBox className="h-3 w-2/5" />
            </div>
          </Row>
        ))}
      </RowList>
    </div>
  );
}

/** One home-screen activity row with the same wrapper, icon and chevron as ActivityRow. */
export function ActivityRowSkeleton() {
  return (
    <Row
      aria-hidden="true"
      chevron
      leading={
        <ToneIcon tone="neutral">
          <SkeletonBox className="size-full overflow-hidden rounded-xl" />
        </ToneIcon>
      }
    >
      <div className="min-w-0 space-y-1">
        <SkeletonBox className="h-4 w-2/5" />
        <SkeletonBox className="h-3 w-3/5" />
      </div>
    </Row>
  );
}

/**
 * List page placeholder, shaped like ListPage: no title block, no header row
 * below lg (the add action is a FloatingActionButton there), from lg the add
 * button at the end of a header row, then the sticky toolbar row (sort · search
 * · filter) with the same padding and border, then generic rows. Used by route
 * and boot states.
 */
export function ListPageSkeleton({ rows = 6 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <div className="pt-0 pb-28 lg:pb-4">
      <span className="sr-only" role="status">
        {label}
      </span>
      <div
        className="mx-auto max-w-6xl space-y-4 px-4 sm:px-6 lg:px-8"
        aria-hidden="true"
      >
        <div className="hidden justify-end lg:flex">
          <SkeletonBox className="h-11 w-28" />
        </div>
        {/* Same offset as the ListPage sticky bar: cancels the main padding above it. */}
        <div className="-mt-4 space-y-2 border-b border-border pb-3 pt-4 sm:-mt-6 lg:-mt-4">
          <div className="flex items-center gap-2">
            <SkeletonBox className="size-11 shrink-0 overflow-hidden rounded-xl" />
            <SkeletonBox className="h-11 min-w-0 flex-1 overflow-hidden rounded-xl" />
            <SkeletonBox className="size-11 shrink-0 overflow-hidden rounded-xl" />
          </div>
        </div>
        <div className="[--page-gutter:0px]">
          <RowList variant="flush" aria-hidden="true">
            {Array.from({ length: rows }, (_, row) => (
              <Row
                key={row}
                className="[--ui-row-gutter:0.5rem]"
                aria-hidden="true"
              >
                <div className="flex w-full min-w-0 flex-col gap-1 py-3">
                  <SkeletonBox className="h-3.5 w-3/5" />
                  <div className="flex items-center justify-between gap-3">
                    <SkeletonBox className="h-3 w-2/5" />
                    <SkeletonBox className="h-4 w-20" />
                  </div>
                </div>
              </Row>
            ))}
          </RowList>
        </div>
      </div>
    </div>
  );
}

/** Metric card value placeholder, sized like a text-2xl figure. */
export function MetricSkeleton() {
  return <SkeletonBox className="mt-2 h-7 w-24" aria-hidden="true" />;
}

/** Reports placeholder: title, segmented control, date navigator, metric cards, chart. */
export function ReportsSkeleton() {
  const label = useLoadingLabel();
  return (
    <div
      className="pt-12 pb-8 max-[35rem]:pt-8 space-y-4 max-w-5xl mx-auto px-4"
      aria-busy="true"
    >
      <span className="sr-only" role="status">
        {label}
      </span>
      <div className="flex items-center justify-between text-xs text-muted-foreground font-medium">
        <SkeletonBox className="h-4 w-28" />
      </div>
      <SkeletonBox className="h-10 w-full overflow-hidden rounded-xl" />
      <SkeletonBox className="h-12 w-full overflow-hidden rounded-xl" />
      <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-5 gap-3">
        {Array.from({ length: 5 }, (_, i) => (
          <div
            key={i}
            className="bg-card p-3 rounded-xl border border-border flex flex-col gap-2 shadow-xs"
          >
            <SkeletonBox className="h-3 w-16" />
            <SkeletonBox className="h-6 w-12" />
          </div>
        ))}
      </div>
      <SkeletonBox className="h-64 w-full overflow-hidden rounded-xl" />
    </div>
  );
}
