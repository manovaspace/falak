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

export function ListPage({
  children,
  className = "",
  ...browser
}: ListPageProps) {
  return (
    <div className={`page !pt-1 !pb-28 lg:!pb-4 ${className}`.trim()}>
      <EntityBrowser
        className="space-y-3 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between"
        stickyToolbar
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
