"use client";

import type {
  ListMovementsData,
  StockMovement,
} from "@falak/core/api/generated";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import type { InventoryTransaction } from "../../../lib/store";
import { opsApi } from "../../../shared/api";
import { movementsToTransactions } from "../model/mappers";
import { inventoryKeys } from "./keys";

type LedgerFilter = Omit<
  NonNullable<ListMovementsData["query"]>,
  "page" | "page_size"
>;

/**
 * One bounded page of the ledger for detail views (an item's recent changes,
 * a person's recent work). The API filters and sorts newest first, so these
 * views never depend on how much history the app has loaded elsewhere.
 */
export function useLedgerPage(
  filter: LedgerFilter,
  pageSize: number,
  enabled = true,
): {
  transactions: InventoryTransaction[];
  total: number;
  hasHiddenLines: boolean;
  isLoading: boolean;
  isError: boolean;
  retry: () => void;
} {
  const query = useQuery({
    queryKey: [...inventoryKeys.movements, "page", filter, pageSize],
    queryFn: () =>
      opsApi.listMovements({ ...filter, page: 1, page_size: pageSize }),
    enabled,
    placeholderData: (previous) => previous,
  });
  const rows = query.data?.items as StockMovement[] | undefined;
  const transactions = useMemo(
    () => movementsToTransactions(rows ?? []),
    [rows],
  );
  return {
    transactions,
    total: query.data?.total ?? 0,
    hasHiddenLines: Boolean(
      (query.data as { has_hidden_lines?: boolean } | undefined)
        ?.has_hidden_lines,
    ),
    isLoading: query.isPending,
    isError: query.isError,
    retry: () => {
      void query.refetch();
    },
  };
}
