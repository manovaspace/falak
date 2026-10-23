"use client";

import {
  Button,
  ChevronDownIcon,
  Input,
  MagnifyingGlassIcon,
  Popover,
  PopoverContent,
  PopoverTrigger,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";

export type SearchableOption = {
  value: string;
  label: string;
  sublabel?: string;
};

export type SearchableSelectProps = {
  value: string;
  onValueChange: (value: string) => void;
  options: SearchableOption[];
  placeholder: string;
  searchPlaceholder?: string;
  emptyMessage?: string;
  className?: string;
  triggerClassName?: string;
  disabled?: boolean;
};

export default function SearchableSelect({
  value,
  onValueChange,
  options,
  placeholder,
  searchPlaceholder = "جستجو...",
  emptyMessage = "موردی یافت نشد",
  className = "",
  triggerClassName = "",
  disabled = false,
}: SearchableSelectProps) {
  const [open, setOpen] = useState(false);
  const [query, setQuery] = useState("");

  const selectedOption = useMemo(
    () => options.find((opt) => opt.value === value),
    [options, value],
  );

  const filteredOptions = useMemo(() => {
    if (!query.trim()) return options;
    const lower = query.toLowerCase();
    return options.filter(
      (opt) =>
        opt.label.toLowerCase().includes(lower) ||
        Boolean(opt.sublabel?.toLowerCase().includes(lower)),
    );
  }, [options, query]);

  return (
    <div className={`relative w-full sm:w-auto ${className || ""}`}>
      <Popover
        open={open}
        onOpenChange={(next: boolean) => {
          setOpen(next);
          if (!next) setQuery("");
        }}
      >
        <PopoverTrigger asChild>
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={disabled}
            className={`w-full justify-between gap-2 text-start font-normal h-8 px-3 rounded-lg border-border bg-card text-foreground hover:bg-surface-sunken focus-visible:ring-1 focus-visible:ring-ring text-xs ${
              !selectedOption || selectedOption.value === "all"
                ? "text-muted-foreground"
                : ""
            } ${triggerClassName}`}
            aria-label={placeholder}
          >
            <span className="truncate">
              {selectedOption ? selectedOption.label : placeholder}
            </span>
            <ChevronDownIcon
              className="size-3.5 shrink-0 text-muted-foreground opacity-60"
              aria-hidden="true"
            />
          </Button>
        </PopoverTrigger>
        <PopoverContent
          align="start"
          className="w-64 p-2 border border-border bg-card rounded-xl shadow-lg z-50"
        >
          {/* Search bar inside the dropdown popover */}
          <div className="relative mb-2">
            <MagnifyingGlassIcon
              className="pointer-events-none absolute start-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground"
              aria-hidden="true"
            />
            <Input
              type="text"
              value={query}
              onChange={(e: React.ChangeEvent<HTMLInputElement>) =>
                setQuery(e.target.value)
              }
              placeholder={searchPlaceholder}
              className="h-8 ps-8 pe-2 text-xs rounded-lg border-border bg-surface-sunken/60 focus:bg-card"
              autoFocus
            />
          </div>

          {/* Scrollable list */}
          <div className="max-h-56 overflow-y-auto space-y-0.5 divide-y divide-border/20">
            {filteredOptions.length === 0 ? (
              <div className="py-4 text-center text-xs text-muted-foreground">
                {emptyMessage}
              </div>
            ) : (
              filteredOptions.map((opt) => {
                const isSelected = opt.value === value;
                return (
                  <button
                    key={opt.value}
                    type="button"
                    onClick={() => {
                      onValueChange(opt.value);
                      setOpen(false);
                      setQuery("");
                    }}
                    className={`w-full text-start px-2 py-1.5 rounded-md text-xs flex items-center justify-between transition-colors cursor-pointer ${
                      isSelected
                        ? "bg-surface-sunken font-semibold text-foreground"
                        : "text-foreground hover:bg-surface-sunken"
                    }`}
                  >
                    <span className="truncate">{opt.label}</span>
                    {opt.sublabel && (
                      <span className="text-[10px] text-muted-foreground shrink-0 ms-2">
                        {opt.sublabel}
                      </span>
                    )}
                  </button>
                );
              })
            )}
          </div>
        </PopoverContent>
      </Popover>
    </div>
  );
}
