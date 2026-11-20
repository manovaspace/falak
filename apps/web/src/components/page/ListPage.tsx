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
 * - Put the count in the search placeholder, not in a line of its own.
 * - `description` is one short hint line for admin pages; omit it elsewhere.
 */
export type ListPageProps = Pick<
  EntityBrowserProps,
  "aria-label" | "description" | "primaryAction" | "toolbar" | "footer"
> & {
  children: ReactNode;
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

export function ListPage({
  children,
  className = "",
  ...browser
}: ListPageProps) {
  const headerOnlyHoldsAction =
    Boolean(browser.primaryAction) && !browser.description;
  const browserClassName = [
    "space-y-3 !py-0 max-w-6xl [&_[data-sticky=true]]:!py-0 [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between",
    FLAT_BODY_CLASS,
    headerOnlyHoldsAction ? EMPTY_HEADER_BELOW_LG_CLASS : "",
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div className={`page !pt-0 !pb-28 lg:!pb-4 ${className}`.trim()}>
      <EntityBrowser className={browserClassName} stickyToolbar {...browser}>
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
