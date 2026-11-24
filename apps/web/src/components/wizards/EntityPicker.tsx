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
  /** Leading icon of a single-choice row. Multi-select rows show a check instead. */
  icon?: IconName;
};

/**
 * Multi-select mode of the picker. Rows toggle, and a sticky confirm button at
 * the foot of the sheet commits the choice. Single-choice props and
 * `noneOption` are not used in this mode.
 */
export type EntityPickerMulti = {
  selectedIds: string[];
  onToggle: (id: string) => void;
  /** Select-all and clear actions above the list, when present. */
  onSelectAll?: () => void;
  onClear?: () => void;
  selectAllLabel?: string;
  clearLabel?: string;
  /** Sticky confirm button label, for example the done key with the selected count. */
  confirmLabel: string;
  onConfirm: () => void;
  /** A load-more button under the list while more rows exist on the server. */
  hasMore?: boolean;
  isFetchingMore?: boolean;
  onLoadMore?: () => void;
  loadMoreLabel?: string;
};

export type EntityPickerSheetProps = {
  open: boolean;
  onClose: () => void;
  title: string;
  searchPlaceholder: string;
  query: string;
  onQueryChange: (query: string) => void;
  options: EntityPickerOption[];
  /** Null when nothing is chosen; with `noneOption` that selects the none row. Single-choice only. */
  selectedId?: string | null;
  /** Receives null when the none row is chosen. Single-choice only. */
  onSelect?: (id: string | null) => void;
  /** Offered first when present; choosing it clears the field. Single-choice only. */
  noneOption?: { label: string; description?: string };
  /** Turns the rows into a multi-select list with a sticky confirm button. */
  multi?: EntityPickerMulti;
  isLoading?: boolean;
  isError?: boolean;
  /** Shown with the load error; defaults to the party copy. */
  errorMessage?: string;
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
  selectedId = null,
  onSelect,
  noneOption,
  multi,
  isLoading,
  isError,
  errorMessage,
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
      // The confirm stays pinned under the rows while the list scrolls.
      footer={
        multi && !isAdding ? (
          <Button
            type="button"
            className="min-h-11 w-full"
            onClick={multi.onConfirm}
          >
            {multi.confirmLabel}
          </Button>
        ) : undefined
      }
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
                {errorMessage ?? t("partyLoadFailed")}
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
          {multi && (multi.onSelectAll || multi.onClear) && (
            <div className="flex gap-2">
              {multi.onSelectAll && (
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  className="min-h-11"
                  disabled={options.length === 0}
                  onClick={multi.onSelectAll}
                >
                  {multi.selectAllLabel}
                </Button>
              )}
              {multi.onClear && (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="min-h-11"
                  onClick={multi.onClear}
                >
                  {multi.clearLabel}
                </Button>
              )}
            </div>
          )}
          {multi
            ? options.length > 0 && (
                <RowList variant="inset">
                  {options.map((option) => (
                    <Row
                      key={option.id}
                      pressed={multi.selectedIds.includes(option.id)}
                      onPress={() => multi.onToggle(option.id)}
                    >
                      <EntityPickerRowText
                        label={option.label}
                        description={option.description}
                      />
                    </Row>
                  ))}
                </RowList>
              )
            : (noneOption || options.length > 0) && (
                <RowList variant="inset">
                  {noneOption && (
                    <Row
                      selected={selectedId === null}
                      onPress={() => onSelect?.(null)}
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
                      onPress={() => onSelect?.(option.id)}
                      leading={
                        option.icon ? (
                          <span className="sheet-option__icon">
                            <Icon name={option.icon} />
                          </span>
                        ) : undefined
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
          {multi?.hasMore && multi.onLoadMore && (
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="min-h-11"
              disabled={multi.isFetchingMore}
              onClick={multi.onLoadMore}
            >
              {multi.loadMoreLabel}
            </Button>
          )}
          {onAdd && !multi && (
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
        <span className="text-xs text-muted-foreground hidden sm:inline">
          {t("change")}
        </span>
        <Icon name="chevron" className="size-4 rtl:-scale-x-100" />
      </div>
    </button>
  );
}
