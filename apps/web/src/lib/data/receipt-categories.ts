"use client";

import type { ReceiptCategory } from "@falak/core/api/generated";
import { listReceiptCategories } from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";

export type { ReceiptCategory };

export const RECEIPT_CATEGORIES_QUERY_KEY = ["receipt-categories"] as const;

export function useReceiptCategories() {
  return useQuery({
    queryKey: RECEIPT_CATEGORIES_QUERY_KEY,
    queryFn: async () => {
      const { data } = await listReceiptCategories({ throwOnError: true });
      return data ?? [];
    },
    staleTime: 5 * 60 * 1000, // 5 minutes — categories change rarely
  });
}

export function useReceiptCategoriesAdmin() {
  return useQuery({
    queryKey: [...RECEIPT_CATEGORIES_QUERY_KEY, "all"],
    queryFn: async () => {
      const { data } = await listReceiptCategories({
        query: { include_inactive: true },
        throwOnError: true,
      });
      return data ?? [];
    },
    staleTime: 5 * 60 * 1000,
  });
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
