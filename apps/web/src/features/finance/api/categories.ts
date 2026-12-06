"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import type {
  CategoryFormValues,
  CategoryNature,
  CoreFieldTogglesPatch,
  ExpenseCategory,
  ExpenseCategoryPatch,
} from "../model/categories";
import { expenseCategoryKeys } from "./keys";

export function useExpenseCategories() {
  return useQuery({
    queryKey: expenseCategoryKeys.all,
    queryFn: () => opsApi.listExpenseCategories(),
    staleTime: 5 * 60 * 1000,
  });
}

export function useExpenseCategoriesAdmin(enabled = true) {
  return useQuery({
    queryKey: expenseCategoryKeys.admin,
    queryFn: () => opsApi.listExpenseCategories({ include_inactive: true }),
    staleTime: 5 * 60 * 1000,
    enabled,
  });
}

export function useCreateExpenseCategory() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: CategoryFormValues) =>
      opsApi.createExpenseCategory({
        name_fa: input.name_fa.trim(),
        name_en: input.name_en.trim(),
        nature: input.nature,
        parent_id: input.parent_id?.trim() || null,
        standard_category_code:
          input.standard_category_code?.trim().toLowerCase() || null,
        field_toggles: input.field_toggles,
      }),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseCategoryKeys.all });
      void client.invalidateQueries({
        queryKey: expenseCategoryKeys.admin,
      });
    },
  });
}

export function useUpdateExpenseCategory() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; patch: ExpenseCategoryPatch }) =>
      opsApi.updateExpenseCategory(input.id, input.patch),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseCategoryKeys.all });
      void client.invalidateQueries({
        queryKey: expenseCategoryKeys.admin,
      });
    },
  });
}

/** Creates a category when `id` is absent, otherwise patches the existing one. */
export function saveExpenseCategory(input: {
  id?: string;
  name_fa: string;
  name_en: string;
  nature?: CategoryNature;
  parent_id?: string | null;
  standard_category_code?: string | null;
  field_toggles?: CoreFieldTogglesPatch;
}): Promise<ExpenseCategory> {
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
    ? opsApi.updateExpenseCategory(input.id, body)
    : opsApi.createExpenseCategory(body);
}

export function setExpenseCategoryActive(
  id: string,
  is_active: boolean,
): Promise<ExpenseCategory> {
  return opsApi.updateExpenseCategory(id, { is_active });
}
