"use client";

import type { ExpenseCategory } from "@falak/core/api/generated";
import {
  Badge,
  Button,
  EmptyState,
  FloatingActionButton,
  Row,
  RowList,
  Skeleton,
} from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import Link from "next/link";
import { useState } from "react";
import { useExpenseCategoriesAdmin } from "../../lib/data/expense-categories";
import { useI18n } from "../../lib/i18n";
import { singleField } from "../../lib/list/filter-fields";
import { normalizeSearchText } from "../../lib/search-text";
import Icon from "../Icon";
import ListToolbar, {
  type ListToolbarChip,
  type SortOption,
} from "../ListToolbar";
import { useLoadingLabel } from "../loading/LoadingSpinner";
import { MIN_SKELETON_MS } from "../loading/min-skeleton";
import { ListPage, PageAddButton } from "../page/ListPage";
import { ExpenseCategoryDialog } from "./ExpenseCategoryDialog";

type CategoryStatusFilter = "all" | "active" | "inactive";

export default function ExpenseCategoriesPage() {
  const { t, localizeDigits } = useI18n();
  const { data: categories = [], isLoading } = useExpenseCategoriesAdmin();
  // Held skeleton for the initial load only; a refetch never holds content.
  const showSkeleton = useMinimumVisible(isLoading, MIN_SKELETON_MS);
  const [dialogOpen, setDialogOpen] = useState(false);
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
    setDialogOpen(true);
  }

  return (
    <>
      <ListPage
        aria-label={t("expenseCategories")}
        primaryAction={
          <PageAddButton label={t("addExpenseCategory")} onClick={openCreate} />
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
              fields: [
                singleField<CategoryStatusFilter>({
                  id: "status",
                  label: t("status"),
                  options: statusOptions,
                  value: status,
                  allValue: "all",
                  onChange: setStatus,
                }),
              ],
            }}
            chips={chips}
            onClearChips={resetFilters}
          />
        }
      >
        {showSkeleton ? (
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
          <RowList variant="flush">
            {visible.map((cat) => (
              <CategoryRow key={cat.id} cat={cat} />
            ))}
          </RowList>
        )}
      </ListPage>

      <FloatingActionButton
        className="lg:hidden"
        label={t("addExpenseCategory")}
        icon={<Icon name="plus" className="size-6" />}
        onClick={openCreate}
      />

      <ExpenseCategoryDialog
        category={undefined}
        open={dialogOpen}
        onClose={() => setDialogOpen(false)}
      />
    </>
  );
}

/** One category as a link row; the whole row opens its detail page. */
function CategoryRow({ cat }: { cat: ExpenseCategory }) {
  const { locale, t } = useI18n();
  const isActive = cat.is_active;
  const primaryName = locale === "fa" ? cat.name_fa : cat.name_en;
  const secondaryName = locale === "fa" ? cat.name_en : cat.name_fa;
  return (
    <Row
      asChild
      chevron
      className="cursor-pointer"
      trailing={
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
      }
    >
      <Link href={`/finance/categories/${cat.id}`}>
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-semibold text-foreground">
            {primaryName}
          </span>
          <span className="mt-0.5 block truncate text-xs text-muted-foreground">
            {secondaryName}
          </span>
        </span>
      </Link>
    </Row>
  );
}

/** Placeholder rows shaped like the catalog Row, inside the same flush list. */
function CategoryRowsSkeleton({ rows = 4 }: { rows?: number }) {
  const label = useLoadingLabel();
  return (
    <RowList variant="flush">
      <span className="sr-only" role="status">
        {label}
      </span>
      {Array.from({ length: rows }, (_, row) => (
        <Row
          key={row}
          aria-hidden="true"
          trailing={
            <Skeleton className="falak-skeleton h-5 w-12 rounded-full" />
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
