"use client";

import { Button, cn, SearchInput, SelectableOptionCard } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { useI18n } from "../../lib/i18n";
import Icon, { type IconName } from "../Icon";
import { StepSection } from "./StepContent";

export type EntityPickerOption = {
  id: string;
  label: string;
  description?: string;
  icon: IconName;
};

export type EntityPickerPageProps = {
  /** Shared radio-group name for the option cards on this page. */
  name: string;
  title: string;
  searchPlaceholder: string;
  query: string;
  onQueryChange: (query: string) => void;
  options: EntityPickerOption[];
  /** Null when nothing is chosen; with `noneOption` that selects the none card. */
  selectedId: string | null;
  /** Receives null when the none card is chosen. */
  onSelect: (id: string | null) => void;
  /** Offered first when present; choosing it clears the field. */
  noneOption?: { label: string; description?: string };
  isLoading?: boolean;
  isError?: boolean;
  /** Create action. While `isAdding`, `addForm` replaces the list. */
  addLabel?: string;
  onAdd?: () => void;
  isAdding?: boolean;
  addForm?: ReactNode;
};

/**
 * Picker page shown inside the wizard sheet: search, a list of option cards and
 * an optional inline create form. The caller owns the query and the choice.
 */
export function EntityPickerPage({
  name,
  title,
  searchPlaceholder,
  query,
  onQueryChange,
  options,
  selectedId,
  onSelect,
  noneOption,
  isLoading,
  isError,
  addLabel,
  onAdd,
  isAdding,
  addForm,
}: EntityPickerPageProps) {
  const { t } = useI18n();

  if (isAdding) {
    return <StepSection title={addLabel ?? title}>{addForm}</StepSection>;
  }

  return (
    <StepSection title={title}>
      <SearchInput
        className="search-field"
        value={query}
        onChange={(event) => onQueryChange(event.target.value)}
        placeholder={searchPlaceholder}
        autoFocus
      />
      <div className="-mx-1 max-h-[55vh] space-y-2 overflow-y-auto px-1 py-1">
        {noneOption && (
          <SelectableOptionCard
            name={name}
            value=""
            selected={selectedId === null}
            onSelect={() => onSelect(null)}
            label={noneOption.label}
            description={noneOption.description}
          />
        )}
        {options.map((option) => (
          <SelectableOptionCard
            key={option.id}
            name={name}
            value={option.id}
            selected={selectedId === option.id}
            onSelect={() => onSelect(option.id)}
            label={option.label}
            description={option.description}
            icon={
              <div className="size-8 rounded-lg bg-primary/10 text-primary flex items-center justify-center shrink-0">
                <Icon name={option.icon} className="size-4" />
              </div>
            }
          />
        ))}
      </div>
      {isError ? (
        <p role="alert" className="py-6 text-center text-sm text-destructive">
          {t("partyLoadFailed")}
        </p>
      ) : isLoading && options.length === 0 ? (
        <p className="py-6 text-center text-sm text-muted-foreground">
          {t("loading")}
        </p>
      ) : options.length === 0 && !noneOption ? (
        <p className="py-6 text-center text-sm text-muted-foreground">
          {t("noResults")}
        </p>
      ) : null}
      {onAdd && (
        <Button
          type="button"
          variant="outline"
          onClick={onAdd}
          className="min-h-11 w-full gap-2 text-xs font-semibold sm:text-sm"
        >
          <Icon name="plus" className="size-3.5" />
          <span>{addLabel}</span>
        </Button>
      )}
    </StepSection>
  );
}

/**
 * Field button that opens a picker page inside the sheet. Shows the chosen
 * label, or the placeholder while nothing is chosen.
 */
export function EntityPickerTrigger({
  id,
  icon,
  label,
  placeholder,
  ariaRequired,
  onClick,
}: {
  id: string;
  icon: IconName;
  label?: string;
  placeholder: string;
  ariaRequired?: boolean;
  onClick: () => void;
}) {
  const { t } = useI18n();
  return (
    <button
      id={id}
      type="button"
      aria-required={ariaRequired || undefined}
      onClick={onClick}
      className="min-h-11 px-3 flex items-center justify-between gap-2 rounded-lg border border-border bg-card text-foreground hover:border-primary/50 text-xs sm:text-sm font-medium transition-colors cursor-pointer text-start focus-visible:ring-2 focus-visible:ring-ring"
    >
      <div className="flex items-center gap-2 min-w-0">
        <div className="size-5 rounded bg-primary/10 text-primary flex items-center justify-center shrink-0">
          <Icon name={icon} className="size-3" />
        </div>
        <span className={cn("truncate", !label && "text-muted-foreground")}>
          {label || placeholder}
        </span>
      </div>
      <div className="flex items-center gap-1 text-muted-foreground shrink-0">
        <span className="text-[11px] text-muted-foreground hidden sm:inline">
          {t("change")}
        </span>
        <Icon name="chevron" className="size-4" />
      </div>
    </button>
  );
}
