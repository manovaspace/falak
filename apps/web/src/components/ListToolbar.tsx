"use client";

import { Button, EntitySearchField } from "@manovaspace/ui";
import { type ReactNode, useState } from "react";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";
import Sheet from "./Sheet";

export type SortOption<T extends string = string> = {
  value: T;
  label: string;
};

type ListToolbarProps<T extends string> = {
  id: string;
  search: {
    value: string;
    onChange: (value: string) => void;
    placeholder: string;
    /** Keep the field visible but explain why it cannot be used. */
    disabled?: boolean;
    note?: string;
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
    /** Matches for the current filters; shown on the confirm button. */
    resultCount?: number;
    children: ReactNode;
  };
  className?: string;
};

const toolButton =
  "relative inline-grid size-11 shrink-0 place-items-center rounded-xl text-foreground transition-colors hover:bg-surface-sunken/60 focus-visible:outline-2 focus-visible:outline-primary";

/**
 * Standard list toolbar: sort (start) · search (fill) · filter (end).
 * Sort opens a bottom sheet and filter a full-screen one, so the pattern stays
 * one row on phones.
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
      className={`flex touch-target-field items-center gap-2 ${className}`.trim()}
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

      <div className="min-w-0 flex-1">
        <fieldset
          disabled={search.disabled}
          className="m-0 min-w-0 border-0 p-0"
        >
          <EntitySearchField
            id={`${id}-search`}
            label={search.placeholder}
            placeholder={search.placeholder}
            value={search.value}
            onValueChange={search.onChange}
            onClear={() => search.onChange("")}
            clearLabel={t("clearFilter")}
          />
        </fieldset>
        {search.note ? (
          <p className="mt-1 text-xs text-muted-foreground">{search.note}</p>
        ) : null}
      </div>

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

      {sort && (
        <Sheet
          variant="bottom"
          title={t("sortBy")}
          open={sheet === "sort"}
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

      {filter && (
        <Sheet
          variant="full"
          title={t("filters")}
          open={sheet === "filter"}
          onClose={() => setSheet(null)}
          footer={
            <>
              <Button
                variant="secondary"
                className="flex-1"
                disabled={filter.activeCount === 0}
                onClick={filter.onReset}
              >
                {t("clearAllFilters")}
              </Button>
              <Button className="flex-[2]" onClick={() => setSheet(null)}>
                {filter.resultCount === undefined
                  ? t("showResults")
                  : `${t("showResults")} (${localizeDigits(String(filter.resultCount))})`}
              </Button>
            </>
          }
        >
          <div className="flex flex-col gap-6">{filter.children}</div>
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
              className={chipClass(selected)}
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

/** Like FilterGroup, but any number of options can be on; none means "all". */
export function FilterMultiGroup<T extends string>({
  label,
  options,
  values,
  onChange,
}: {
  label: string;
  options: SortOption<T>[];
  values: T[];
  onChange: (values: T[]) => void;
}) {
  return (
    <fieldset className="m-0 min-w-0 border-0 p-0">
      <legend className="mb-2 text-xs font-semibold text-muted-foreground">
        {label}
      </legend>
      <div className="flex flex-wrap gap-2">
        {options.map((option) => {
          const selected = values.includes(option.value);
          return (
            <button
              key={option.value}
              type="button"
              aria-pressed={selected}
              className={chipClass(selected)}
              onClick={() =>
                onChange(
                  selected
                    ? values.filter((value) => value !== option.value)
                    : [...values, option.value],
                )
              }
            >
              {option.label}
            </button>
          );
        })}
      </div>
    </fieldset>
  );
}

function chipClass(selected: boolean) {
  return `min-h-10 rounded-full border px-4 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-primary ${
    selected
      ? "border-transparent bg-primary text-primary-foreground"
      : "border-border bg-card text-muted-foreground hover:text-foreground"
  }`;
}
