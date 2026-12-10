"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { queryRoots } from "../../../shared/query-keys";

export type UpsertUnitConversionInput = Parameters<
  typeof opsApi.upsertUnitConversion
>[0];

export const unitConversionKeys = {
  all: [...queryRoots.inventory, "unit-conversions"] as const,
  forItem: (itemId: string) =>
    [...queryRoots.inventory, "unit-conversions", "item", itemId] as const,
};

/** Lists supplier/item unit conversions for one inventory item. */
export function useItemUnitConversions(itemId: string) {
  const can = useCan();
  const enabled =
    Boolean(itemId) &&
    (can("discrepancies.read") || can("inventory.catalog.read"));
  return useQuery({
    queryKey: unitConversionKeys.forItem(itemId),
    queryFn: () => opsApi.listUnitConversions({ item_id: itemId }),
    enabled,
  });
}

/** Creates or updates a supplier/item unit conversion (`inventory.catalog.manage`). */
export function useUpsertUnitConversion(itemId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: UpsertUnitConversionInput) =>
      opsApi.upsertUnitConversion(body),
    onSuccess: () => {
      void client.invalidateQueries({
        queryKey: unitConversionKeys.forItem(itemId),
      });
    },
  });
}

/** Deletes a supplier/item unit conversion (`inventory.catalog.manage`). */
export function useDeleteUnitConversion(itemId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => opsApi.deleteUnitConversion(id),
    onSuccess: () => {
      void client.invalidateQueries({
        queryKey: unitConversionKeys.forItem(itemId),
      });
    },
  });
}
