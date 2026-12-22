"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import type {
  CategoryFormValues,
  CategoryNature,
  CoreFieldTogglesPatch,
  TransactionCategory,
  TransactionCategoryPatch,
} from "../model/categories";
import { transactionCategoryKeys } from "./keys";

export function useTransactionCategories() {
  return useQuery({
    queryKey: transactionCategoryKeys.all,
    queryFn: () => opsApi.listTransactionCategories(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useTransactionCategoriesAdmin(enabled = true) {
  return useQuery({
    queryKey: transactionCategoryKeys.admin,
    queryFn: () => opsApi.listTransactionCategories({ include_inactive: true }),
    staleTime: 5 * 60 * 1000,
    enabled,
  });
}

export function useCreateTransactionCategory() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: CategoryFormValues) =>
      opsApi.createTransactionCategory({
        name_fa: input.name_fa.trim(),
        name_en: input.name_en.trim(),
        nature: input.nature,
        parent_id: input.parent_id?.trim() || null,
        standard_category_code:
          input.standard_category_code?.trim().toLowerCase() || null,
        field_toggles: input.field_toggles,
      }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionCategoryKeys.all });
      void client.invalidateQueries({
        queryKey: transactionCategoryKeys.admin,
      });
    },
  });
}

export function useUpdateTransactionCategory() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; patch: TransactionCategoryPatch }) =>
      opsApi.updateTransactionCategory(input.id, input.patch),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: transactionCategoryKeys.all });
      void client.invalidateQueries({
        queryKey: transactionCategoryKeys.admin,
      });
    },
  });
}

/** Creates a category when `id` is absent, otherwise patches the existing one. */
export function saveTransactionCategory(input: {
  id?: string;
  name_fa: string;
  name_en: string;
  nature?: CategoryNature;
  parent_id?: string | null;
  standard_category_code?: string | null;
  field_toggles?: CoreFieldTogglesPatch;
}): Promise<TransactionCategory> {
  const body = {
    name_fa: input.name_fa,
    name_en: input.name_en,
    ...(input.nature !== undefined ? { nature: input.nature } : {}),
    ...(input.parent_id !== undefined ? { parent_id: input.parent_id } : {}),
    ...(input.standard_category_code !== undefined
      ? { standard_category_code: input.standard_category_code }
      : {}),
    ...(input.field_toggles !== undefined
      ? { field_toggles: input.field_toggles }
      : {}),
  };
  return input.id
    ? opsApi.updateTransactionCategory(input.id, body)
    : opsApi.createTransactionCategory(body);
}

export function setTransactionCategoryActive(
  id: string,
  is_active: boolean,
): Promise<TransactionCategory> {
  return opsApi.updateTransactionCategory(id, { is_active });
}
