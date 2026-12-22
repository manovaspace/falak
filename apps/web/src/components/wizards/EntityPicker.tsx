"use client";

import { Button, Row, RowList, SearchInput } from "@manovaspace/ui";
import { type ReactNode, useSyncExternalStore } from "react";
import { useI18n } from "../../lib/i18n";
import Icon, { type IconName } from "../Icon";
import ResponsiveSheet from "../Sheet";
import { ToneIcon } from "../ToneIcon";

const COARSE_POINTER_QUERY = "(pointer: coarse)";

function subscribeCoarsePointer(onChange: () => void) {
  if (
    typeof window === "undefined" ||
    typeof window.matchMedia !== "function"
  ) {
    return () => {};
  }
  const media = window.matchMedia(COARSE_POINTER_QUERY);
  media.addEventListener("change", onChange);
  return () => media.removeEventListener("change", onChange);
}

function getCoarsePointerSnapshot() {
  if (
    typeof window === "undefined" ||
    typeof window.matchMedia !== "function"
  ) {
    return false;
  }
  return window.matchMedia(COARSE_POINTER_QUERY).matches;
}

function useIsCoarsePointer() {
  return useSyncExternalStore(
    subscribeCoarsePointer,
    getCoarsePointerSnapshot,
    () => false,
  );
}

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
  /** Optional footer rendered below the list when not adding or loading. */
  listFooter?: ReactNode;
  /** Optional control (e.g. a category filter select) below the search input. */
  subheaderExtra?: ReactNode;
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
  listFooter,
  subheaderExtra,
}: EntityPickerSheetProps) {
  const { t } = useI18n();
  const isCoarsePointer = useIsCoarsePointer();

  const stickySearch = !isAdding ? (
    <div className="flex flex-col gap-2">
      <SearchInput
        className="search-field"
        autoFocus={!isCoarsePointer}
        value={query}
        onChange={(event) => onQueryChange(event.target.value)}
        placeholder={searchPlaceholder}
      />
      {subheaderExtra}
      {multi && (multi.onSelectAll || multi.onClear) && (
        <div className="flex gap-2">
          {multi.onSelectAll && (
            <Button
              type="button"
              variant="outline"
              size="touch"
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
              size="touch"
              onClick={multi.onClear}
            >
              {multi.clearLabel}
            </Button>
          )}
        </div>
      )}
    </div>
  ) : undefined;

  return (
    <ResponsiveSheet
      variant="bottom"
      pinned={!isAdding}
      lockHeight={!isAdding}
      lockReady={!isLoading || options.length > 0}
      initialFocusTarget={!isAdding && isCoarsePointer ? "heading" : "default"}
      stickySubheader={stickySearch}
      title={isAdding && addLabel ? addLabel : title}
      open={open}
      onClose={onClose}
      // The confirm stays pinned under the rows while the list scrolls.
      footer={
        multi && !isAdding ? (
          <Button
            type="button"
            size="touch"
            className="w-full"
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
          {isError ? (
            <div className="flex flex-col items-center gap-2 py-4">
              <p role="alert" className="text-center text-sm text-destructive">
                {errorMessage ?? t("partyLoadFailed")}
              </p>
              {onRetry && (
                <Button
                  type="button"
                  variant="outline"
                  size="touch"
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
            <div className="flex flex-col items-center gap-2 py-4">
              <p className="text-center text-sm text-muted-foreground">
                {t("noResults")}
              </p>
              {query.trim().length > 0 && (
                <Button
                  type="button"
                  variant="outline"
                  size="touch"
                  onClick={() => onQueryChange("")}
                >
                  {t("clearSearch")}
                </Button>
              )}
            </div>
          ) : null}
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
                          <ToneIcon tone="neutral">
                            <Icon name={option.icon} />
                          </ToneIcon>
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
              size="touch"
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
              size="touch"
              onClick={onAdd}
              className="w-full gap-2"
            >
              <Icon name="plus" className="size-3.5" />
              <span>{addLabel}</span>
            </Button>
          )}
          {!isLoading && !isError && listFooter}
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
    <span className="flex min-h-11 min-w-0 flex-col justify-center py-1.5">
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
