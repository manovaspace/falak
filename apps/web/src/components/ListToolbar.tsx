"use client";

import {
  Button,
  EntitySearchField,
  FilterPillBar,
  type FilterPillGroup,
} from "@manovaspace/ui";
import {
  type KeyboardEvent as ReactKeyboardEvent,
  type ReactNode,
  useEffect,
  useRef,
  useState,
} from "react";
import { useI18n } from "../lib/i18n";
import { nextOptionIndex } from "../lib/list/next-option-index";
import Icon from "./Icon";
import ResponsiveSheet from "./Sheet";

export type SortOption<T extends string = string> = {
  value: T;
  label: string;
};

export type ListToolbarChip = {
  id: string;
  label: string;
  onRemove: () => void;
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
  /**
   * Inline filters: one horizontally scrollable pill row under the search.
   * Use instead of `filter` and `chips`; the pills show the active filters.
   * Lists with multi-select filters keep the `filter` sheet.
   */
  pills?: {
    "aria-label": string;
    groups: FilterPillGroup[];
    /** Resets every group; shows a clear-all pill while any filter is set. */
    onClearAll?: () => void;
  };
  /** Active filter chips rendered below the toolbar row. */
  chips?: ListToolbarChip[];
  /** Optional handler to clear all chips when more than one chip is present. */
  onClearChips?: () => void;
  className?: string;
};

const toolButton =
  "relative inline-grid size-11 shrink-0 place-items-center rounded-xl text-foreground transition-colors hover:bg-surface-sunken/60 focus-visible:outline-2 focus-visible:outline-primary";

const CHIP_EXIT_MS = 150;

type ChipEntry = { chip: ListToolbarChip; leaving: boolean };

/**
 * Keeps a removed chip mounted for CHIP_EXIT_MS so its exit animation can play.
 * Entries are keyed by chip id; order follows the previous row, new chips are
 * inserted after the chip that precedes them.
 */
function useChipEntries(chips: ListToolbarChip[] | undefined): ChipEntry[] {
  const [entries, setEntries] = useState<ChipEntry[]>(() =>
    (chips ?? []).map((chip) => ({ chip, leaving: false })),
  );
  // The chips array is rebuilt on every render, so sync on the ids only.
  const chipKey = (chips ?? []).map((chip) => chip.id).join("|");

  // biome-ignore lint/correctness/useExhaustiveDependencies: keyed on chipKey by design.
  useEffect(() => {
    const current = chips ?? [];
    const byId = new Map(current.map((chip) => [chip.id, chip]));
    setEntries((prev) => {
      const next: ChipEntry[] = prev.map((entry) => {
        const latest = byId.get(entry.chip.id);
        return latest
          ? { chip: latest, leaving: false }
          : { chip: entry.chip, leaving: true };
      });
      current.forEach((chip, index) => {
        if (next.some((entry) => entry.chip.id === chip.id)) return;
        const before = current[index - 1];
        const at = before
          ? next.findIndex((entry) => entry.chip.id === before.id) + 1
          : 0;
        next.splice(at, 0, { chip, leaving: false });
      });
      return next;
    });
  }, [chipKey]);

  useEffect(() => {
    if (!entries.some((entry) => entry.leaving)) return;
    const timer = window.setTimeout(() => {
      setEntries((prev) => prev.filter((entry) => !entry.leaving));
    }, CHIP_EXIT_MS);
    return () => window.clearTimeout(timer);
  }, [entries]);

  return entries;
}

/**
 * Standard list toolbar: filter (start) · search (fill) · sort (end), with
 * an optional pill row of inline filters under it. Filter opens a full-screen
 * sheet and sort a bottom one, so the pattern stays one row on phones.
 */
export default function ListToolbar<T extends string>({
  id,
  search,
  sort,
  filter,
  pills,
  chips,
  onClearChips,
  className = "",
}: ListToolbarProps<T>) {
  const { t, localizeDigits } = useI18n();
  const entries = useChipEntries(chips);
  const [sheet, setSheet] = useState<"sort" | "filter" | null>(null);
  const sortOpen = sheet === "sort";
  const sortOptionRefs = useRef<Array<HTMLDivElement | null>>([]);
  const selectedSortIndex = sort
    ? sort.options.findIndex((option) => option.value === sort.value)
    : -1;

  // Radix focuses the sheet's first tabbable control (the close button). The
  // sort sheet must open on the checked option, so move focus there ourselves.
  // The ref keeps the effect keyed on open/close only, not on every value change.
  const sortRef = useRef(sort);
  sortRef.current = sort;

  useEffect(() => {
    if (!sortOpen) return;
    const active = sortRef.current;
    if (!active) return;
    const index = active.options.findIndex(
      (option) => option.value === active.value,
    );
    // biome-ignore lint/complexity/useMathMinMax: index is -1 when no option matches; fall back to 0.
    sortOptionRefs.current[index >= 0 ? index : 0]?.focus();
  }, [sortOpen]);

  const onSortKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
    if (!sort) return;
    const direction =
      event.key === "ArrowDown"
        ? "next"
        : event.key === "ArrowUp"
          ? "previous"
          : event.key === "Home"
            ? "first"
            : event.key === "End"
              ? "last"
              : null;

    const focused = sortOptionRefs.current.indexOf(event.currentTarget);
    const current =
      focused >= 0
        ? focused
        : sort.options.findIndex((option) => option.value === sort.value);

    if (direction) {
      event.preventDefault();
      const index = nextOptionIndex(current, direction, sort.options.length);
      const option = sort.options[index];
      if (option) {
        sort.onChange(option.value);
        sortOptionRefs.current[index]?.focus();
      }
      return;
    }

    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      const option = sort.options[current];
      if (option) sort.onChange(option.value);
      setSheet(null);
    }
  };

  return (
    <div className={`space-y-2 ${className}`.trim()}>
      <div className="flex touch-target-field items-center gap-2">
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
              className="sm:max-w-none"
            />
          </fieldset>
          {search.note ? (
            <p className="mt-1 text-xs text-muted-foreground">{search.note}</p>
          ) : null}
        </div>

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
      </div>

      {pills && pills.groups.length > 0 && (
        <FilterPillBar
          aria-label={pills["aria-label"]}
          groups={pills.groups}
          clearLabel={t("clearAllFilters")}
          onClearAll={pills.onClearAll}
        />
      )}

      {chips && (
        // Collapses to 0 height when no chip is shown, so an empty filter row takes no space.
        <div
          data-slot="chip-row"
          className={`grid transition-[grid-template-rows] duration-200 ease-out motion-reduce:transition-none ${
            entries.length > 0 ? "grid-rows-[1fr]" : "grid-rows-[0fr]"
          }`}
        >
          <div className="min-h-0 overflow-hidden">
            <div className="-mt-1.5 flex flex-nowrap items-center gap-1.5 overflow-x-auto overscroll-x-contain py-2.5 [scrollbar-width:none] [&::-webkit-scrollbar]:hidden">
              {onClearChips && chips.length > 1 && (
                <button
                  type="button"
                  className="chip-enter relative inline-flex min-h-11 shrink-0 cursor-pointer items-center text-xs font-medium text-muted-foreground underline underline-offset-2 hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
                  onClick={onClearChips}
                >
                  {t("clearAllShort")}
                </button>
              )}
              {entries.map(({ chip, leaving }) => (
                <button
                  key={chip.id}
                  type="button"
                  disabled={leaving}
                  aria-label={`${t("clearFilter")}: ${chip.label}`}
                  // The pseudo-element lifts the hit area to about 44 px without making the chip taller.
                  className={`relative inline-flex shrink-0 cursor-pointer items-center gap-1 rounded-full border border-border bg-card px-2.5 py-1 text-xs font-medium text-foreground before:absolute before:inset-x-0 before:-inset-y-2.5 before:content-[''] hover:bg-muted focus-visible:outline-2 focus-visible:outline-primary ${
                    leaving ? "chip-leave" : "chip-enter"
                  }`}
                  onClick={chip.onRemove}
                >
                  <span>{chip.label}</span>
                  <Icon name="close" className="size-3 text-muted-foreground" />
                </button>
              ))}
            </div>
          </div>
        </div>
      )}

      {sort && (
        <ResponsiveSheet
          variant="bottom"
          title={t("sortBy")}
          open={sortOpen}
          onClose={() => setSheet(null)}
        >
          <div
            role="radiogroup"
            aria-label={t("sortBy")}
            className="sheet-list"
          >
            {sort.options.map((option, index) => {
              const selected = option.value === sort.value;
              return (
                // biome-ignore lint/a11y/useSemanticElements: the sort row is a styled sheet option; a native radio input would change the layout.
                <div
                  key={option.value}
                  ref={(element) => {
                    sortOptionRefs.current[index] = element;
                  }}
                  role="radio"
                  aria-checked={selected}
                  tabIndex={
                    selected || (selectedSortIndex < 0 && index === 0) ? 0 : -1
                  }
                  className="sheet-option cursor-pointer justify-between focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                  onClick={() => {
                    sort.onChange(option.value);
                    setSheet(null);
                  }}
                  onKeyDown={onSortKeyDown}
                >
                  <span className="font-semibold">{option.label}</span>
                  {selected && (
                    <Icon name="check" className="size-5 text-primary" />
                  )}
                </div>
              );
            })}
          </div>
        </ResponsiveSheet>
      )}

      {filter && (
        <ResponsiveSheet
          variant="full"
          title={t("filters")}
          open={sheet === "filter"}
          onClose={() => setSheet(null)}
          footer={
            <>
              <Button
                variant="secondary"
                disabled={filter.activeCount === 0}
                onClick={filter.onReset}
              >
                {t("clearAllFilters")}
              </Button>
              <Button onClick={() => setSheet(null)}>
                {filter.resultCount === undefined
                  ? t("showResults")
                  : `${t("showResults")} (${localizeDigits(String(filter.resultCount))})`}
              </Button>
            </>
          }
        >
          <div className="flex flex-col gap-6">{filter.children}</div>
        </ResponsiveSheet>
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
  return `min-h-11 touch-target rounded-full border px-4 text-sm font-medium transition-colors focus-visible:outline-2 focus-visible:outline-primary ${
    selected
      ? "border-transparent bg-primary text-primary-foreground"
      : "border-border bg-card text-muted-foreground hover:text-foreground"
  }`;
}
