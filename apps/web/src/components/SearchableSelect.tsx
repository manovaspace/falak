"use client";

import {
  cn,
  Popover,
  PopoverContent,
  PopoverTrigger,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import type React from "react";
import { useMemo, useState } from "react";
import { useOptionalI18n } from "../lib/i18n";
import Icon from "./Icon";
import { SearchField } from "./ui";

export interface SearchableSelectOption {
  id?: string;
  value?: string;
  label: string;
  sublabel?: string;
}

export type SearchableOption = SearchableSelectOption;

export interface SearchableSelectProps {
  value?: string;
  onValueChange: (value: string) => void;
  options: SearchableSelectOption[];
  placeholder: string;
  searchPlaceholder?: string;
  emptyMessage?: string;
  threshold?: number;
  className?: string;
  triggerClassName?: string;
}

function getOptionKey(opt: SearchableSelectOption): string {
  return opt.id ?? opt.value ?? "";
}

export function SearchableSelect({
  value,
  onValueChange,
  options,
  placeholder,
  searchPlaceholder,
  emptyMessage,
  threshold = 6,
  className,
  triggerClassName,
}: SearchableSelectProps): React.JSX.Element {
  const i18n = useOptionalI18n();
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");

  const effectiveClassName = triggerClassName ?? className;

  const selectedOption = useMemo(
    () => options.find((opt) => getOptionKey(opt) === value),
    [options, value],
  );

  const filteredOptions = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!q) return options;
    return options.filter(
      (opt) =>
        opt.label.toLowerCase().includes(q) ||
        opt.sublabel?.toLowerCase().includes(q),
    );
  }, [options, query]);

  if (options.length <= threshold) {
    return (
      <Select value={value || undefined} onValueChange={onValueChange}>
        <SelectTrigger
          className={
            effectiveClassName ??
            "w-full h-10 text-sm rounded-lg border-border bg-card text-foreground"
          }
        >
          <SelectValue placeholder={placeholder} />
        </SelectTrigger>
        <SelectContent className="rounded-xl border border-border bg-card shadow-lg z-50 max-h-60">
          {options.map((option) => {
            const key = getOptionKey(option);
            return (
              <SelectItem key={key} value={key} className="text-sm">
                <div className="flex flex-col">
                  <span>{option.label}</span>
                  {option.sublabel && (
                    <span className="text-xs text-muted-foreground">
                      {option.sublabel}
                    </span>
                  )}
                </div>
              </SelectItem>
            );
          })}
        </SelectContent>
      </Select>
    );
  }

  return (
    <Popover
      open={open}
      onOpenChange={(nextOpen: boolean) => {
        setOpen(nextOpen);
        if (!nextOpen) setQuery("");
      }}
    >
      <PopoverTrigger asChild>
        <button
          type="button"
          role="combobox"
          aria-expanded={open}
          className={cn(
            "flex w-full cursor-pointer items-center justify-between gap-2 rounded-lg border border-border bg-card px-3 text-sm text-foreground shadow-xs outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50",
            effectiveClassName ?? "h-10",
          )}
        >
          <span
            className={cn(
              "truncate",
              !selectedOption && "text-muted-foreground",
            )}
          >
            {selectedOption ? selectedOption.label : placeholder}
          </span>
          <Icon
            name="chevron"
            className="size-4 shrink-0 rotate-90 opacity-50"
          />
        </button>
      </PopoverTrigger>
      <PopoverContent
        align="start"
        className="w-[var(--radix-popover-trigger-width)] min-w-[220px] p-2 rounded-xl border border-border bg-card shadow-lg z-50 flex flex-col gap-2"
      >
        <SearchField
          placeholder={searchPlaceholder ?? placeholder}
          value={query}
          onChange={(e) => setQuery(e.target.value)}
          className="[&_input]:!h-9 [&_input]:!text-sm"
          autoFocus
        />
        <div className="overflow-y-auto max-h-48 flex flex-col gap-0.5">
          {filteredOptions.length === 0 ? (
            <div className="py-3 text-center text-xs text-muted-foreground">
              {emptyMessage ?? i18n?.t("noResults") ?? "No results found"}
            </div>
          ) : (
            filteredOptions.map((opt) => {
              const key = getOptionKey(opt);
              const isSelected = key === value;
              return (
                <button
                  key={key}
                  type="button"
                  onClick={() => {
                    onValueChange(key);
                    setOpen(false);
                    setQuery("");
                  }}
                  className={cn(
                    "flex items-center justify-between w-full px-2.5 py-1.5 text-sm rounded-md text-start transition-colors cursor-pointer hover:bg-muted/50",
                    isSelected && "bg-muted font-medium text-foreground",
                  )}
                >
                  <div className="flex flex-col text-start">
                    <span className="truncate">{opt.label}</span>
                    {opt.sublabel && (
                      <span className="text-xs text-muted-foreground">
                        {opt.sublabel}
                      </span>
                    )}
                  </div>
                  {isSelected && (
                    <Icon
                      name="check"
                      className="size-3.5 text-primary shrink-0"
                    />
                  )}
                </button>
              );
            })
          )}
        </div>
      </PopoverContent>
    </Popover>
  );
}

export default SearchableSelect;
