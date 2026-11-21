"use client";

import {
  Button,
  EntityBrowser,
  type EntityBrowserProps,
} from "@manovaspace/ui";
import type { ReactNode } from "react";
import Icon from "../Icon";

/**
 * The one list-page shell. Every directory, ledger and catalog screen renders
 * through it so the page padding, content width, sticky toolbar, header row and
 * result card are written once. Below `lg` the page's add action is the kit
 * FloatingActionButton, which each page renders itself next to this shell.
 *
 * - Put the search and filters in `toolbar` (use `ListToolbar`).
 * - Put the result count in `count` (header row, opposite the title), not in a
 *   line of its own. Pages that have not adopted it still use the placeholder.
 * - `description` is one short hint line for admin pages; omit it elsewhere.
 */
export type ListPageProps = Pick<
  EntityBrowserProps,
  "aria-label" | "description" | "primaryAction" | "toolbar" | "footer"
> & {
  children: ReactNode;
  /**
   * Result count shown in the header row, opposite the page title, before the
   * primary action. It stays visible below `lg`, where the action is hidden.
   */
  count?: string;
  /** Extra classes for the outer page element, e.g. a smaller bottom padding. */
  className?: string;
};

/**
 * Flat list convention: the kit wraps the body in a bordered, shadowed card. List
 * rows are full width with no card frame, so the body frame is removed here.
 */
const FLAT_BODY_CLASS =
  "[&>[data-slot=entity-browser-body]]:rounded-none [&>[data-slot=entity-browser-body]]:border-0 [&>[data-slot=entity-browser-body]]:shadow-none";

/**
 * Below lg the page add action is a FloatingActionButton, so a header row that
 * holds only `primaryAction` is empty there but would still take the gap above
 * the toolbar. Hide it below lg. Not applied with a `description`, which keeps
 * the header row visible.
 */
const EMPTY_HEADER_BELOW_LG_CLASS = "max-lg:[&>div:first-child]:hidden";

/**
 * Sticky toolbar spacing, constant at rest and pinned: 16 px above the toolbar
 * content and 12 px below it. The toolbar keeps its own bottom border and
 * opaque background.
 */
const STICKY_BAR_CLASS =
  "[&_[data-sticky=true]]:!pt-4 [&_[data-sticky=true]]:!pb-3";

/**
 * The main content padding (p-4, p-6 from sm) sits above the toolbar at rest
 * but not once it is pinned, so the gap would change on scroll. Pull the
 * toolbar up by the same amount so the resting and pinned gap match. Where the
 * header row is visible (from lg, or always when it holds a count or a
 * description), that row's own bottom margin is cancelled here instead, so the
 * gap between the header row and the toolbar stays as it was.
 */
const STICKY_BAR_OFFSET_CLASS =
  "[&>[data-sticky=true]]:-mt-4 sm:[&>[data-sticky=true]]:-mt-6 lg:[&>[data-sticky=true]]:-mt-4";
const STICKY_BAR_OFFSET_HEADER_VISIBLE_CLASS = "[&>[data-sticky=true]]:-mt-4";

export function ListPage({
  children,
  className = "",
  count,
  primaryAction,
  ...browser
}: ListPageProps) {
  const hasCount = Boolean(count);
  const headerOnlyHoldsAction =
    Boolean(primaryAction) && !browser.description && !hasCount;
  const browserClassName = [
    "space-y-3 !py-0 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between",
    STICKY_BAR_CLASS,
    headerOnlyHoldsAction
      ? `${STICKY_BAR_OFFSET_CLASS} ${EMPTY_HEADER_BELOW_LG_CLASS}`
      : STICKY_BAR_OFFSET_HEADER_VISIBLE_CLASS,
    FLAT_BODY_CLASS,
  ]
    .filter(Boolean)
    .join(" ");
  // The count and the action share the end side of the header row.
  // Pages without a count pass their action through unchanged.
  const headerEnd = hasCount ? (
    <div className="flex items-center gap-2">
      <span className="inline-flex min-h-8 items-center rounded-full bg-surface-sunken px-3 text-xs font-semibold text-muted-foreground tabular-nums">
        {count}
      </span>
      {primaryAction}
    </div>
  ) : (
    primaryAction
  );

  return (
    <div className={`page !pt-0 !pb-28 lg:!pb-4 ${className}`.trim()}>
      <EntityBrowser
        className={browserClassName}
        stickyToolbar
        primaryAction={headerEnd}
        {...browser}
      >
        {children}
      </EntityBrowser>
    </div>
  );
}

/**
 * The labelled add button in the page header. It shows from `lg`; below that
 * the page shows a FloatingActionButton instead.
 */
export function PageAddButton({
  label,
  onClick,
}: {
  label: string;
  onClick: () => void;
}) {
  return (
    <Button
      type="button"
      className="hidden lg:inline-flex min-h-11 gap-1.5 px-3 text-xs font-semibold shrink-0 cursor-pointer"
      onClick={onClick}
    >
      <Icon name="plus" className="size-5 shrink-0" />
      {label}
    </Button>
  );
}
