"use client";

import { Button, cn, Row, RowList, SearchInput } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { useI18n } from "../../lib/i18n";
import Icon, { type IconName } from "../Icon";
import ResponsiveSheet from "../Sheet";

export type EntityPickerOption = {
  id: string;
  label: string;
  description?: string;
  icon: IconName;
};

export type EntityPickerSheetProps = {
  open: boolean;
  onClose: () => void;
  title: string;
  searchPlaceholder: string;
  query: string;
  onQueryChange: (query: string) => void;
  options: EntityPickerOption[];
  /** Null when nothing is chosen; with `noneOption` that selects the none row. */
  selectedId: string | null;
  /** Receives null when the none row is chosen. */
  onSelect: (id: string | null) => void;
  /** Offered first when present; choosing it clears the field. */
  noneOption?: { label: string; description?: string };
  isLoading?: boolean;
  isError?: boolean;
  /** Shown with the load error; refetches the list. */
  onRetry?: () => void;
  /** Create action. While `isAdding`, `addForm` replaces the list. */
  addLabel?: string;
  onAdd?: () => void;
  isAdding?: boolean;
  addForm?: ReactNode;
};

/**
 * Bottom sheet for choosing one entity: search, a list of rows and an optional
 * inline create form. It rises at its content height, like the date picker.
 * The caller owns the query, the choice and whether the sheet is open.
 */
export function EntityPickerSheet({
  open,
  onClose,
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
  onRetry,
  addLabel,
  onAdd,
  isAdding,
  addForm,
}: EntityPickerSheetProps) {
  const { t } = useI18n();

  return (
    <ResponsiveSheet
      variant="bottom"
      title={isAdding && addLabel ? addLabel : title}
      open={open}
      onClose={onClose}
    >
      {isAdding ? (
        addForm
      ) : (
        <div className="flex flex-col gap-3">
          <SearchInput
            className="search-field"
            value={query}
            onChange={(event) => onQueryChange(event.target.value)}
            placeholder={searchPlaceholder}
          />
          {isError ? (
            <div className="flex flex-col items-center gap-2 py-4">
              <p role="alert" className="text-center text-sm text-destructive">
                {t("partyLoadFailed")}
              </p>
              {onRetry && (
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={onRetry}
                >
                  {t("retry")}
                </Button>
              )}
            </div>
          ) : isLoading && options.length === 0 ? (
            <p className="py-4 text-center text-sm text-muted-foreground">
              {t("loading")}
            </p>
          ) : options.length === 0 && !noneOption ? (
            <p className="py-4 text-center text-sm text-muted-foreground">
              {t("noResults")}
            </p>
          ) : null}
          {(noneOption || options.length > 0) && (
            <RowList variant="inset">
              {noneOption && (
                <Row
                  selected={selectedId === null}
                  onPress={() => onSelect(null)}
                >
                  <EntityPickerRowText
                    label={noneOption.label}
                    description={noneOption.description}
                  />
                </Row>
              )}
              {options.map((option) => (
                <Row
                  key={option.id}
                  selected={selectedId === option.id}
                  onPress={() => onSelect(option.id)}
                  leading={
                    <span className="sheet-option__icon">
                      <Icon name={option.icon} />
                    </span>
                  }
                >
                  <EntityPickerRowText
                    label={option.label}
                    description={option.description}
                  />
                </Row>
              ))}
            </RowList>
          )}
          {onAdd && (
            <Button
              type="button"
              variant="outline"
              onClick={onAdd}
              className="min-h-11 w-full gap-2"
            >
              <Icon name="plus" className="size-3.5" />
              <span>{addLabel}</span>
            </Button>
          )}
        </div>
      )}
    </ResponsiveSheet>
  );
}

function EntityPickerRowText({
  label,
  description,
}: {
  label: string;
  description?: string;
}) {
  return (
    <span className="block min-w-0">
      <span className="block truncate text-sm font-semibold text-foreground">
        {label}
      </span>
      {description ? (
        <span className="block truncate text-xs text-muted-foreground">
          {description}
        </span>
      ) : null}
    </span>
  );
}

/**
 * Field button that opens a picker sheet. Shows the chosen label, or the
 * placeholder while nothing is chosen.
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
        <Icon name="chevron" className="size-4 rtl:-scale-x-100" />
      </div>
    </button>
  );
}
