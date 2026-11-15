"use client";

import { apiErrorCode } from "@falak/core";
import type { ReceiptCategory } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../api";

export type { ReceiptCategory };

export const RECEIPT_CATEGORIES_QUERY_KEY = ["receipt-categories"] as const;

export function useReceiptCategories() {
  return useQuery({
    queryKey: RECEIPT_CATEGORIES_QUERY_KEY,
    queryFn: () => opsApi.listReceiptCategories(),
    staleTime: 5 * 60 * 1000, // 5 minutes — categories change rarely
  });
}

export function useReceiptCategoriesAdmin() {
  return useQuery({
    queryKey: [...RECEIPT_CATEGORIES_QUERY_KEY, "all"],
    queryFn: () => opsApi.listReceiptCategories({ include_inactive: true }),
    staleTime: 5 * 60 * 1000,
  });
}

/** Creates a category when `id` is absent, otherwise renames the existing one. */
export function saveReceiptCategory(input: {
  id?: string;
  name_fa: string;
  name_en: string;
}): Promise<ReceiptCategory> {
  const body = { name_fa: input.name_fa, name_en: input.name_en };
  return input.id
    ? opsApi.updateReceiptCategory(input.id, body)
    : opsApi.createReceiptCategory(body);
}

export function setReceiptCategoryActive(
  id: string,
  is_active: boolean,
): Promise<ReceiptCategory> {
  return opsApi.updateReceiptCategory(id, { is_active });
}

/** True when the API rejected the write because the category name already exists. */
export function isCategoryConflict(error: unknown): boolean {
  return apiErrorCode(error) === "receipt_category_exists";
}

/** Resolve a category id to its localized name. Returns the id if not found. */
export function categoryName(
  categories: ReceiptCategory[],
  id: string,
  locale: "fa" | "en",
): string {
  const cat = categories.find((c) => c.id === id);
  if (!cat) return id;
  return locale === "fa" ? cat.name_fa : cat.name_en;
}
