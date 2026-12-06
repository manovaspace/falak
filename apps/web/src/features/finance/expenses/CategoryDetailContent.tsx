"use client";

import { EntityPagination, RowList } from "@manovaspace/ui";
import { useQuery } from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import { expenseKeys } from "../api/keys";
import {
  CORE_FIELD_TOGGLE_KEYS,
  type ExpenseCategory,
  normalDirectionForNature,
} from "../model/categories";
import { expensesPageToResult, toExpenseSortKey } from "../model/expense-list";
import { PartyFact } from "../PartyFact";
import { PartyStatusToggle } from "../PartyStatusToggle";
import {
  CATEGORY_NATURE_LABEL_KEYS,
  CORE_FIELD_MODE_LABEL_KEYS,
  CORE_FIELD_TOGGLE_LABEL_KEYS,
  standardCategoryLabelKey,
} from "./category-helpers";
import { ExpenseRow } from "./ExpenseRow";

/** Expenses per page in the expenses-in-category section. */
const CATEGORY_EXPENSE_PAGE_SIZE = 20;

export function CategoryFacts({
  category,
  categories,
}: {
  category: ExpenseCategory;
  categories: readonly ExpenseCategory[];
}) {
  const { t, locale, localizeDigits } = useI18n();
  const parent = category.parent_id
    ? categories.find((c) => c.id === category.parent_id)
    : undefined;
  const parentLabel = parent
    ? locale === "fa"
      ? parent.name_fa
      : parent.name_en
    : "—";
  const stdKey = standardCategoryLabelKey(category.standard_category_code);
  const standardLabel = stdKey
    ? t(stdKey)
    : (category.standard_category_code ?? "—");
  const directionLabel =
    normalDirectionForNature(category.nature) === "in"
      ? t("categoryDirectionIn")
      : t("categoryDirectionOut");

  return (
    <div className="grid grid-cols-2 gap-3 text-xs">
      <PartyFact label={t("expenseCategoryNameFA")}>
        {category.name_fa}
      </PartyFact>
      <PartyFact label={t("expenseCategoryNameEN")} ltr>
        {category.name_en}
      </PartyFact>
      <PartyFact label={t("categoryNature")}>
        {`${t(CATEGORY_NATURE_LABEL_KEYS[category.nature])} · ${directionLabel}`}
      </PartyFact>
      <PartyFact label={t("status")}>
        {category.is_active ? t("active") : t("inactive")}
      </PartyFact>
      <PartyFact label={t("categoryParent")}>{parentLabel}</PartyFact>
      <PartyFact label={t("categoryLevel")}>
        {t("categoryLevelValue").replace(
          "{n}",
          localizeDigits(String(category.depth)),
        )}
      </PartyFact>
      <PartyFact label={t("categoryStandardCode")} className="col-span-2">
        {standardLabel}
      </PartyFact>
      <PartyFact label={t("categoryFieldToggles")} className="col-span-2">
        <span className="flex flex-wrap gap-x-3 gap-y-1 font-normal">
          {CORE_FIELD_TOGGLE_KEYS.map((key) => {
            const mode = category.field_toggles[key];
            return (
              <span key={key}>
                {`${t(CORE_FIELD_TOGGLE_LABEL_KEYS[key])}: ${t(CORE_FIELD_MODE_LABEL_KEYS[mode])}`}
              </span>
            );
          })}
        </span>
      </PartyFact>
    </div>
  );
}

export function CategoryArchiveSection({
  category,
  pending,
  failed,
  onToggle,
}: {
  category: ExpenseCategory;
  pending: boolean;
  failed: boolean;
  onToggle: (isActive: boolean) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <PartyStatusToggle
        isActive={category.is_active}
        pending={pending}
        deactivateLabel={t("deactivateCategory")}
        activateLabel={t("activateCategory")}
        deactivateBody={t("deactivateCategoryBody")}
        onChange={onToggle}
      />
      {failed && (
        <p role="alert" className="m-0 text-xs text-destructive">
          {t("errorGeneric")}
        </p>
      )}
    </>
  );
}

/**
 * One server page of expenses in the category. Fetched only when the viewer
 * can read expenses (`finance.entries.read`); the caller decides that.
 */
export function CategoryExpenses({
  categoryId,
  rowListClassName,
}: {
  categoryId: string;
  rowListClassName?: string;
}) {
  const { locale, t, localizeDigits } = useI18n();
  const router = useRouter();
  const [page, setPage] = useState(1);
  const result = useQuery({
    queryKey: [...expenseKeys.list, "category", categoryId, page],
    queryFn: () =>
      opsApi.listExpenses({
        category_id: categoryId,
        page,
        page_size: CATEGORY_EXPENSE_PAGE_SIZE,
        sort: toExpenseSortKey(null),
      }),
    placeholderData: (previous) => previous,
  });
  const { items: expenses, total } = result.data
    ? expensesPageToResult(result.data)
    : { items: [], total: 0 };
  const totalPages = Math.max(1, Math.ceil(total / CATEGORY_EXPENSE_PAGE_SIZE));
  const count = result.data ? ` (${localizeDigits(String(total))})` : "";

  return (
    <section className="space-y-3 pt-2">
      <h3 className="m-0 text-sm font-semibold text-foreground">
        {t("expensesInCategory")}
        {count}
      </h3>
      {result.isError && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={() => void result.refetch()}
        />
      )}
      {!result.data && !result.isError && (
        <p role="status" className="m-0 text-xs text-muted-foreground">
          {t("loading")}
        </p>
      )}
      {result.data && total === 0 && (
        <p className="m-0 text-xs text-muted-foreground">{t("empty")}</p>
      )}
      {expenses.length > 0 && (
        <RowList variant="flush" className={rowListClassName}>
          {expenses.map((expense) => (
            <ExpenseRow
              key={expense.id}
              expense={expense}
              selected={false}
              onOpen={(opened) =>
                router.push(`/finance/expenses?expense=${opened.id}`)
              }
            />
          ))}
        </RowList>
      )}
      {totalPages > 1 && (
        <EntityPagination
          page={page}
          totalPages={totalPages}
          prevLabel={t("paginationPrevious")}
          nextLabel={t("paginationNext")}
          pageOf={({ page: p, total: tot }) =>
            t("expensesPageOf")
              .replace("{page}", String(p))
              .replace("{of}", String(tot))
          }
          onPageChange={setPage}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
        />
      )}
    </section>
  );
}
