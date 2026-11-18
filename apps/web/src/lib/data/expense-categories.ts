"use client";

import { apiErrorCode } from "@falak/core";
import type { ExpenseCategory } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../api";

export type { ExpenseCategory };

export const EXPENSE_CATEGORIES_QUERY_KEY = ["expense-categories"] as const;

export function useExpenseCategories() {
  return useQuery({
    queryKey: EXPENSE_CATEGORIES_QUERY_KEY,
    queryFn: () => opsApi.listExpenseCategories(),
    staleTime: 5 * 60 * 1000, // 5 minutes — categories change rarely
  });
}

export function useExpenseCategoriesAdmin() {
  return useQuery({
    queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
    queryFn: () => opsApi.listExpenseCategories({ include_inactive: true }),
    staleTime: 5 * 60 * 1000,
  });
}

/** Creates a category when `id` is absent, otherwise renames the existing one. */
export function saveExpenseCategory(input: {
  id?: string;
  name_fa: string;
  name_en: string;
}): Promise<ExpenseCategory> {
  const body = { name_fa: input.name_fa, name_en: input.name_en };
  return input.id
    ? opsApi.updateExpenseCategory(input.id, body)
    : opsApi.createExpenseCategory(body);
}

export function setExpenseCategoryActive(
  id: string,
  is_active: boolean,
): Promise<ExpenseCategory> {
  return opsApi.updateExpenseCategory(id, { is_active });
}

/** True when the API rejected the write because the category name already exists. */
export function isCategoryConflict(error: unknown): boolean {
  return apiErrorCode(error) === "expense_category_exists";
}

/** Resolve a category id to its localized name. Returns the id if not found. */
export function categoryName(
  categories: ExpenseCategory[],
  id: string,
  locale: "fa" | "en",
): string {
  const cat = categories.find((c) => c.id === id);
  if (!cat) return id;
  return locale === "fa" ? cat.name_fa : cat.name_en;
}
