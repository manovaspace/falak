"use client";

import type { ExpenseCategory } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  EmptyState,
  EntityBrowser,
  FloatingActionButton,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import {
  EXPENSE_CATEGORIES_QUERY_KEY,
  setExpenseCategoryActive,
  useExpenseCategoriesAdmin,
} from "../../lib/data/expense-categories";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { normalizeSearchText } from "../../lib/search-text";
import Icon from "../Icon";
import ListToolbar, {
  FilterGroup,
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";
import { useLoadingLabel } from "../loading/LoadingSpinner";
import { ExpenseCategoryDialog } from "./ExpenseCategoryDialog";

type CategoryStatusFilter = "all" | "active" | "inactive";

export default function ExpenseCategoriesPage() {
  const { t, locale, localizeDigits } = useI18n();
  const qc = useQueryClient();
  const { data: categories = [], isLoading } = useExpenseCategoriesAdmin();
  const [dialogOpen, setDialogOpen] = useState(false);
  const [editing, setEditing] = useState<ExpenseCategory | undefined>();
  const [actionError, setActionError] = useState<MessageKey | null>(null);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<CategoryStatusFilter>("all");

  const needle = normalizeSearchText(query);
  const visible = categories.filter((cat) => {
    if (status === "active" && !cat.is_active) return false;
    if (status === "inactive" && cat.is_active) return false;
    if (!needle) return true;
    return [cat.name_fa, cat.name_en].some((name) =>
      normalizeSearchText(name).includes(needle),
    );
  });

  const statusOptions: SortOption<CategoryStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "active", label: t("active") },
    { value: "inactive", label: t("inactive") },
  ];

  const activeCount = status === "all" ? 0 : 1;

  const resetFilters = () => setStatus("all");

  // One chip for the status filter; removing it resets only that filter.
  const chips: ListToolbarChip[] = [];
  if (status !== "all") {
    const statusLabel =
      statusOptions.find((option) => option.value === status)?.label ?? status;
    chips.push({
      id: "status",
      label: statusLabel,
      onRemove: () => setStatus("all"),
    });
  }

  const placeholder = isLoading
    ? t("searchCategories")
    : t("searchCategoriesCount").replace(
        "{n}",
        localizeDigits(String(visible.length)),
      );

  function openCreate() {
    setEditing(undefined);
    setDialogOpen(true);
  }

  async function toggleActive(cat: ExpenseCategory) {
    setActionError(null);
    try {
      await setExpenseCategoryActive(cat.id, !cat.is_active);
      await Promise.all([
        qc.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY }),
        qc.invalidateQueries({
          queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
        }),
      ]);
    } catch {
      setActionError("errorGeneric");
    }
  }

  return (
    <div className="space-y-6 pb-28 lg:pb-6">
      {actionError && (
        <p role="alert" className="text-sm font-medium text-destructive">
          {t(actionError)}
        </p>
      )}

      <div className="page !pt-1 !pb-4">
        <EntityBrowser
          className="space-y-2 !py-0 sm:!py-1 max-w-6xl [&>div:first-child]:flex-row [&>div:first-child]:items-center [&>div:first-child]:justify-between [&>div:last-child]:rounded-none [&>div:last-child]:border-0 [&>div:last-child]:shadow-none"
          aria-label={t("expenseCategories")}
          stickyToolbar
          primaryAction={
            <Button
              type="button"
              className="hidden lg:inline-flex min-h-11 size-11 rounded-full sm:size-auto sm:rounded-lg p-0 sm:px-3 sm:py-2 text-xs font-semibold gap-1.5 cursor-pointer shrink-0 bg-primary text-primary-foreground shadow-xs hover:bg-primary/90"
              onClick={openCreate}
              aria-label={t("addExpenseCategory")}
            >
              <Icon name="plus" className="size-5 shrink-0" />
              <span className="sr-only sm:not-sr-only">
                {t("addExpenseCategory")}
              </span>
            </Button>
          }
          toolbar={
            <ListToolbar
              id="expense-categories"
              search={{
                value: query,
                onChange: setQuery,
                placeholder,
              }}
              filter={{
                activeCount,
                onReset: resetFilters,
                resultCount: isLoading ? undefined : visible.length,
                children: (
                  <FilterGroup<CategoryStatusFilter>
                    label={t("status")}
                    options={statusOptions}
                    value={status}
                    onChange={setStatus}
                  />
                ),
              }}
              chips={chips}
              onClearChips={resetFilters}
            />
          }
        >
          {isLoading ? (
            <CategoryRowsSkeleton />
          ) : categories.length === 0 ? (
            <EmptyState title={t("noEntriesYet")} />
          ) : visible.length === 0 ? (
            <EmptyState
              title={t("noResults")}
              action={
                <Button
                  type="button"
                  variant="outline"
                  className="min-h-11"
                  onClick={() => {
                    setQuery("");
                    setStatus("all");
                  }}
                >
                  {t("clearAllFilters")}
                </Button>
              }
            />
          ) : (
            <RowList variant="inset">
              {visible.map((cat) => {
                const isActive = cat.is_active;
                const primaryName = locale === "fa" ? cat.name_fa : cat.name_en;
                const secondaryName =
                  locale === "fa" ? cat.name_en : cat.name_fa;
                return (
                  <Row
                    key={cat.id}
                    trailing={
                      <div className="flex items-center gap-1">
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          className="size-11"
                          aria-label={
                            isActive
                              ? t("deactivateCategory")
                              : t("activateCategory")
                          }
                          onClick={() => toggleActive(cat)}
                        >
                          <Icon
                            name={isActive ? "eye-off" : "eye"}
                            className="size-4"
                          />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          className="size-11"
                          aria-label={t("editExpenseCategory")}
                          onClick={() => {
                            setEditing(cat);
                            setDialogOpen(true);
                          }}
                        >
                          <Icon name="edit" className="size-4" />
                        </Button>
                      </div>
                    }
                  >
                    <div className="min-w-0 flex-1">
                      <div className="flex flex-wrap items-center gap-2">
                        <span className="text-sm font-semibold text-foreground">
                          {primaryName}
                        </span>
                        <Badge
                          variant={isActive ? "default" : "secondary"}
                          className={
                            isActive
                              ? "border-status-success/20 bg-status-success/15 text-[11px] text-success-ink"
                              : "text-[11px]"
                          }
                        >
                          {isActive ? t("active") : t("inactive")}
                        </Badge>
                      </div>
                      <div className="mt-0.5 text-xs text-muted-foreground">
                        {secondaryName}
                      </div>
                    </div>
                  </Row>
                );
              })}
            </RowList>
          )}
        </EntityBrowser>
      </div>

      <FloatingActionButton
        className="lg:hidden"
        label={t("addExpenseCategory")}
        icon={<Icon name="plus" className="size-6" />}
        onClick={openCreate}
      />

      <ExpenseCategoryDialog
        category={editing}
        open={dialogOpen}
        onClose={() => {
          setDialogOpen(false);
          setEditing(undefined);
        }}
      />
    </div>
  );
}

/** Placeholder rows shaped like the catalog Row, inside the same inset list. */
function CategoryRowsSkeleton({ rows = 4 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <RowList variant="inset">
      <span className="sr-only" role="status">
        {label}
      </span>
      {Array.from({ length: rows }, (_, row) => (
        <Row
          key={row}
          aria-hidden="true"
          trailing={
            <div className="flex items-center gap-1">
              <Skeleton className="falak-skeleton size-11 rounded-lg" />
              <Skeleton className="falak-skeleton size-11 rounded-lg" />
            </div>
          }
        >
          <div className="flex-1 space-y-2">
            <Skeleton className="falak-skeleton h-3.5 w-3/5 rounded" />
            <Skeleton className="falak-skeleton h-3 w-2/5 rounded" />
          </div>
        </Row>
      ))}
    </RowList>
  );
}
