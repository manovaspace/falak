import type { FilterSheetField, FilterSheetSearch } from "@manovaspace/ui";
import type { ReactNode } from "react";

export type FieldOption<T extends string = string> = {
  value: T;
  label: string;
};

/**
 * Builds a `single` row of the filter sheet from a plain value and onChange.
 * With `allValue`, that option becomes the sheet's all row (`allLabel`) and is
 * removed from the list; the sheet's `null` maps to `allValue` both ways.
 */
export function singleField<T extends string>({
  id,
  label,
  options,
  value,
  allValue,
  onChange,
  search,
  after,
  status,
  summary,
  icon,
}: {
  id: string;
  label: string;
  options: FieldOption<T>[];
  value: T;
  /** Value meaning "no filter". Its option becomes the all row (allLabel) and is removed from the list. Omit when a value is required. */
  allValue?: T;
  onChange: (value: T) => void;
  search?: FilterSheetSearch;
  after?: ReactNode;
  status?: ReactNode;
  summary?: string;
  icon?: ReactNode;
}): FilterSheetField {
  const hasAll = allValue !== undefined;
  const allOption = hasAll
    ? options.find((option) => option.value === allValue)
    : undefined;
  const choices = hasAll
    ? options.filter((option) => option.value !== allValue)
    : options;

  return {
    kind: "single",
    id,
    label,
    icon,
    options: choices,
    value: hasAll && value === allValue ? null : value,
    allLabel: allOption?.label,
    onValueChange: (next) => {
      if (next === null) {
        if (hasAll) onChange(allValue);
        return;
      }
      onChange(next as T);
    },
    search,
    after,
    status,
    summary,
  };
}
