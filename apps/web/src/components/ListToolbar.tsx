"use client";

import { EntitySearchField } from "@manovaspace/ui";
import { type ReactNode, useState } from "react";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";
import Sheet from "./Sheet";
import { Button } from "./ui";

export type SortOption<T extends string = string> = {
  value: T;
  label: string;
};

type ListToolbarProps<T extends string> = {
  id: string;
  /** Omit to hide the search field (e.g. very short lists). */
  search?: {
    value: string;
    onChange: (value: string) => void;
    placeholder: string;
  };
  /** Omit to hide the sort button. */
  sort?: {
    options: SortOption<T>[];
    value: T;
    onChange: (value: T) => void;
  };
  /** Omit to hide the filter button. `children` renders inside the filter sheet. */
  filter?: {
    activeCount: number;
    onReset: () => void;
    children: ReactNode;
  };
  className?: string;
};

const toolButton =
  "relative inline-grid size-11 shrink-0 place-items-center rounded-xl border border-border bg-card text-foreground transition-colors hover:bg-surface-sunken/60 focus-visible:outline-2 focus-visible:outline-primary";

/**
 * Standard list toolbar: sort (start) · search (fill) · filter (end).
 * Sort and filter open bottom sheets, so the pattern stays one row on phones.
 */
export default function ListToolbar<T extends string>({
  id,
  search,
  sort,
  filter,
  className = "",
}: ListToolbarProps<T>) {
  const { t, localizeDigits } = useI18n();
  const [sheet, setSheet] = useState<"sort" | "filter" | null>(null);

  return (
    <div
      className={`flex items-center gap-2 ${search ? "" : "justify-end"} ${className}`.trim()}
    >
      {sort && (
        <button
          type="button"
          className={toolButton}
          aria-label={t("sortBy")}
          aria-haspopup="dialog"
          title={t("sortBy")}
          onClick={() => setSheet("sort")}
        >
          <Icon name="sort" className="size-5" />
        </button>
      )}

      {search && (
        <div className="min-w-0 flex-1">
          <EntitySearchField
            id={`${id}-search`}
            label={search.placeholder}
            placeholder={search.placeholder}
            value={search.value}
            onValueChange={search.onChange}
            onClear={() => search.onChange("")}
            clearLabel={t("clearFilter")}
          />
        </div>
      )}

      {filter && (
        <button
          type="button"
          className={toolButton}
          aria-label={t("filters")}
          aria-haspopup="dialog"
          title={t("filters")}
          onClick={() => setSheet("filter")}
        >
          <Icon name="filter" className="size-5" />
          {filter.activeCount > 0 && (
            <span className="absolute -end-1 -top-1 grid min-w-5 place-items-center rounded-full bg-primary px-1 text-[11px] font-bold leading-5 text-primary-foreground tabular-nums">
              {localizeDigits(String(filter.activeCount))}
            </span>
          )}
        </button>
      )}

      {sheet === "sort" && sort && (
        <Sheet
          variant="drawer"
          title={t("sortBy")}
          onClose={() => setSheet(null)}
        >
          <div className="sheet-list">
            {sort.options.map((option) => {
              const selected = option.value === sort.value;
              return (
                <button
                  key={option.value}
                  type="button"
                  aria-pressed={selected}
                  className="sheet-option justify-between"
                  onClick={() => {
                    sort.onChange(option.value);
                    setSheet(null);
                  }}
                >
                  <span className="font-semibold">{option.label}</span>
                  {selected && (
                    <Icon name="check" className="size-5 text-primary" />
                  )}
                </button>
              );
            })}
          </div>
        </Sheet>
      )}

      {sheet === "filter" && filter && (
        <Sheet
          variant="drawer"
          title={t("filters")}
          onClose={() => setSheet(null)}
        >
          <div className="mt-4 space-y-5">{filter.children}</div>
          <div className="mt-6 flex gap-2">
            <Button
              variant="secondary"
              className="flex-1"
              disabled={filter.activeCount === 0}
              onClick={filter.onReset}
            >
              {t("clearAllFilters")}
            </Button>
            <Button className="flex-1" onClick={() => setSheet(null)}>
              {t("showResults")}
            </Button>
          </div>
        </Sheet>
      )}
    </div>
  );
}

/** Labelled group inside a filter sheet, with pill options. */
export function FilterGroup<T extends string>({
  label,
  options,
  value,
  onChange,
}: {
  label: string;
  options: SortOption<T>[];
  value: T;
  onChange: (value: T) => void;
}) {
  return (
    <fieldset className="m-0 min-w-0 border-0 p-0">
      <legend className="mb-2 text-xs font-semibold text-muted-foreground">
        {label}
      </legend>
      <div className="flex flex-wrap gap-2">
        {options.map((option) => {
          const selected = option.value === value;
          return (
            <button
              key={option.value}
              type="button"
              aria-pressed={selected}
              className={`h-9 rounded-full border px-3.5 text-sm font-medium transition-colors ${
                selected
                  ? "border-transparent bg-primary text-primary-foreground"
                  : "border-border bg-card text-muted-foreground hover:text-foreground"
              }`}
              onClick={() => onChange(option.value)}
            >
              {option.label}
            </button>
          );
        })}
      </div>
    </fieldset>
  );
}
