"use client";

import { Badge, Button, EmptyState, Row, RowList } from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useSearchParams } from "next/navigation";
import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useState,
} from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import type { SortOption } from "../../../components/ListToolbar";
import { MIN_SKELETON_MS } from "../../../components/loading/min-skeleton";
import {
  AppListPage,
  type AppListPageFilters,
} from "../../../components/page/AppListPage";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { replaceListSearch } from "../../../lib/list";
import { singleField } from "../../../lib/list/filter-fields";
import {
  useExpenseCategories,
  useExpenseCategoriesAdmin,
} from "../api/categories";
import {
  CATEGORY_NATURES,
  type CategoryNatureFilter,
  type CategoryStatusFilter,
  createCan,
  type ExpenseCategory,
  filterCategories,
  orderCategoriesTree,
} from "../model/categories";
import { PartyRowsSkeleton } from "../PartyRows";
import { CATEGORY_NATURE_LABEL_KEYS } from "./category-helpers";
import { ExpenseCategoryDetailSheet } from "./ExpenseCategoryDetailSheet";
import { ExpenseCategoryDialog } from "./ExpenseCategoryDialog";

function openParamFromSearch(searchParams: URLSearchParams): string | null {
  return searchParams.get("open")?.trim() || null;
}

export default function ExpenseCategoriesPage() {
  const { t, locale, localizeDigits } = useI18n();
  const permissions = usePermissions();
  const can = createCan(permissions);
  const canManage = can("finance.categories.manage");
  const searchParams = useSearchParams();

  const adminQuery = useExpenseCategoriesAdmin(canManage);
  const activeQuery = useExpenseCategories();
  const listQuery = canManage ? adminQuery : activeQuery;

  const loading = listQuery.isPending;
  const showSkeleton = useMinimumVisible(loading, MIN_SKELETON_MS) || loading;

  const [createOpen, setCreateOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState<CategoryStatusFilter>("all");
  const [nature, setNature] = useState<CategoryNatureFilter>("all");
  const [openId, setOpenId] = useState<string | null>(() =>
    openParamFromSearch(searchParams),
  );

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    if (openId) params.set("open", openId);
    else params.delete("open");
    replaceListSearch(params);
  }, [openId]);

  const categories = useMemo(() => listQuery.data ?? [], [listQuery.data]);
  const ordered = useMemo(() => orderCategoriesTree(categories), [categories]);
  const visibleIds = useMemo(
    () =>
      new Set(
        filterCategories(categories, status, nature, query).map((c) => c.id),
      ),
    [categories, status, nature, query],
  );
  const visibleNodes = useMemo(
    () => ordered.filter((node) => visibleIds.has(node.category.id)),
    [ordered, visibleIds],
  );

  const openCategory = categories.find((c) => c.id === openId);

  const statusOptions: SortOption<CategoryStatusFilter>[] = [
    { value: "all", label: t("allStatuses") },
    { value: "active", label: t("active") },
    { value: "inactive", label: t("inactive") },
  ];
  const natureOptions: SortOption<CategoryNatureFilter>[] = [
    { value: "all", label: t("allNatures") },
    ...CATEGORY_NATURES.map((item) => ({
      value: item,
      label: t(CATEGORY_NATURE_LABEL_KEYS[item]),
    })),
  ];

  const activeCount = (status === "all" ? 0 : 1) + (nature === "all" ? 0 : 1);

  const resetFilters = () => {
    setStatus("all");
    setNature("all");
  };

  const clearAll = () => {
    setQuery("");
    resetFilters();
  };

  const chips: AppListPageFilters["chips"] = [];
  if (status !== "all") {
    chips.push({
      id: "status",
      label: status === "active" ? t("active") : t("inactive"),
      onRemove: () => setStatus("all"),
    });
  }
  if (nature !== "all") {
    chips.push({
      id: "nature",
      label: t(CATEGORY_NATURE_LABEL_KEYS[nature]),
      onRemove: () => setNature("all"),
    });
  }

  const placeholder = loading
    ? t("searchCategories")
    : t("searchCategoriesCount").replace(
        "{n}",
        localizeDigits(String(visibleNodes.length)),
      );

  const closeOpen = useCallback(() => setOpenId(null), []);
  const onMissing = useCallback(() => setOpenId(null), []);

  let body: ReactNode;
  if (showSkeleton) {
    body = <PartyRowsSkeleton />;
  } else if (listQuery.isError) {
    body = (
      <InlineLoadError
        message={t("catalogLoadFailed")}
        onRetry={() => void listQuery.refetch()}
      />
    );
  } else if (categories.length === 0) {
    body = (
      <EmptyState
        title={t("noEntriesYet")}
        action={
          canManage ? (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => setCreateOpen(true)}
            >
              {t("addExpenseCategory")}
            </Button>
          ) : undefined
        }
      />
    );
  } else if (visibleNodes.length === 0) {
    body = (
      <EmptyState
        title={t("noResults")}
        action={
          <Button
            type="button"
            variant="outline"
            size="touch"
            onClick={clearAll}
          >
            {t("clearAllFilters")}
          </Button>
        }
      />
    );
  } else {
    body = (
      <RowList variant="flush">
        {visibleNodes.map(({ category, parentChain }) => (
          <CategoryRow
            key={category.id}
            category={category}
            parentChain={parentChain}
            locale={locale}
            onPress={() => setOpenId(category.id)}
          />
        ))}
      </RowList>
    );
  }

  return (
    <>
      <AppListPage
        aria-label={t("expenseCategories")}
        addAction={
          canManage
            ? {
                label: t("addExpenseCategory"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setCreateOpen(true),
              }
            : undefined
        }
        search={{
          id: "expense-categories",
          placeholder,
          value: query,
          onValueChange: setQuery,
        }}
        filters={{
          chips,
          activeCount,
          resultCount: loading ? undefined : visibleNodes.length,
          onClearChips: resetFilters,
          sheet: {
            fields: [
              singleField<CategoryStatusFilter>({
                id: "status",
                label: t("status"),
                options: statusOptions,
                value: status,
                allValue: "all",
                onChange: setStatus,
              }),
              singleField<CategoryNatureFilter>({
                id: "nature",
                label: t("categoryNature"),
                options: natureOptions,
                value: nature,
                allValue: "all",
                onChange: setNature,
              }),
            ],
            onReset: resetFilters,
            resetDisabled: activeCount === 0,
          },
        }}
      >
        {body}
      </AppListPage>

      <ExpenseCategoryDetailSheet
        categoryId={openId}
        category={openCategory}
        categories={categories}
        listPending={loading}
        listError={listQuery.isError}
        onRetryList={() => void listQuery.refetch()}
        onClose={closeOpen}
        onMissing={onMissing}
      />

      {canManage && (
        <ExpenseCategoryDialog
          open={createOpen}
          categories={categories}
          onClose={() => setCreateOpen(false)}
          onCreated={(created) => setOpenId(created.id)}
        />
      )}
    </>
  );
}

function CategoryRow({
  category,
  parentChain,
  locale,
  onPress,
}: {
  category: ExpenseCategory;
  parentChain: ExpenseCategory[];
  locale: "fa" | "en";
  onPress: () => void;
}) {
  const { t } = useI18n();
  const primaryName = locale === "fa" ? category.name_fa : category.name_en;
  const secondaryName = locale === "fa" ? category.name_en : category.name_fa;
  const parentPath = parentChain
    .map((p) => (locale === "fa" ? p.name_fa : p.name_en))
    .join(" › ");
  const subline = parentPath
    ? `${parentPath} · ${secondaryName}`
    : secondaryName;

  return (
    <Row data-row-id={category.id} chevron onPress={onPress}>
      <div className="flex w-full min-w-0 flex-col gap-1 py-3 text-start">
        <div className="flex min-w-0 flex-wrap items-center gap-1.5">
          <span className="min-w-0 break-words text-sm font-semibold text-foreground">
            {primaryName}
          </span>
          <Badge variant="outline">
            {t(CATEGORY_NATURE_LABEL_KEYS[category.nature])}
          </Badge>
          <Badge variant={category.is_active ? "default" : "secondary"}>
            {category.is_active ? t("active") : t("inactive")}
          </Badge>
        </div>
        <span className="truncate text-xs text-muted-foreground">
          {subline}
        </span>
      </div>
    </Row>
  );
}
