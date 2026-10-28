"use client";

import type {
  Item as ApiItem,
  InventoryBalance,
  MovementBatchInput,
  StockMovement,
} from "@fryto/ops-core/api/generated";
import { useMutation, useQueries, useQueryClient } from "@tanstack/react-query";
import { useCallback, useMemo } from "react";
import { opsApi } from "../api";
import type {
  CatalogEntry,
  CatalogKind,
  Item,
  NamedEntity,
  Store,
  Transaction,
  User,
} from "../store";
import {
  balancesToUi,
  categoryInputFromUi,
  categoryToUi,
  itemInputFromUi,
  itemToUi,
  locationInputFromUi,
  locationToUi,
  movementsToTransactions,
  operatorsFromMovements,
  wasteReasons,
} from "./mappers";

const PAGE_SIZE = 100;
// Ledger and balances are bounded for now; server-side filtering is a follow-up.
const MAX_PAGES = { catalog: 10, balances: 30, movements: 5 };

type Page<T> = { items: T[]; total: number };

async function fetchAll<T>(
  load: (page: number) => Promise<Page<T>>,
  maxPages: number,
): Promise<T[]> {
  const all: T[] = [];
  for (let page = 1; page <= maxPages; page += 1) {
    const result = await load(page);
    all.push(...result.items);
    if (all.length >= result.total || result.items.length === 0) break;
  }
  return all;
}

const query = (page: number) => ({ page, page_size: PAGE_SIZE });

export const inventoryKeys = {
  all: ["inventory"] as const,
  categories: ["inventory", "categories"] as const,
  locations: ["inventory", "locations"] as const,
  items: ["inventory", "items"] as const,
  balances: ["inventory", "balances"] as const,
  movements: ["inventory", "movements"] as const,
};

export type InventoryData = Pick<
  Store,
  "items" | "categories" | "locations" | "reasons" | "transactions" | "balances"
> & { operators: (users: User[]) => User[] };

export type InventoryStatus = "disabled" | "loading" | "ready" | "error";

/** Reads the whole inventory read model; every list refreshes after a write. */
export function useInventoryData(
  enabled: boolean,
  permissions: ReadonlySet<string>,
) {
  // Balances are a separate permission; roles without it still work with the
  // catalog and their own movements, and the server enforces stock limits.
  const canReadBalances = permissions.has("inventory.balance.read");
  const results = useQueries({
    queries: [
      {
        queryKey: inventoryKeys.categories,
        queryFn: () =>
          fetchAll(
            (page) => opsApi.listCategories(query(page)),
            MAX_PAGES.catalog,
          ),
        enabled,
      },
      {
        queryKey: inventoryKeys.locations,
        queryFn: () =>
          fetchAll(
            (page) => opsApi.listLocations(query(page)),
            MAX_PAGES.catalog,
          ),
        enabled,
      },
      {
        queryKey: inventoryKeys.items,
        queryFn: () =>
          fetchAll((page) => opsApi.listItems(query(page)), MAX_PAGES.catalog),
        enabled,
      },
      {
        queryKey: inventoryKeys.balances,
        queryFn: () =>
          fetchAll(
            (page) => opsApi.listBalances(query(page)),
            MAX_PAGES.balances,
          ),
        enabled: enabled && canReadBalances,
      },
      {
        queryKey: inventoryKeys.movements,
        queryFn: () =>
          fetchAll(
            (page) => opsApi.listMovements(query(page)),
            MAX_PAGES.movements,
          ),
        enabled,
      },
    ],
  });
  const [categories, locations, items, balances, movements] = results;

  const required = results.filter((_, index) => index !== 3 || canReadBalances);
  const status: InventoryStatus = !enabled
    ? "disabled"
    : required.some((result) => result.isError)
      ? "error"
      : required.every((result) => result.isSuccess)
        ? "ready"
        : "loading";

  const data = useMemo<InventoryData>(() => {
    const ledger = (movements?.data ?? []) as StockMovement[];
    return {
      categories: (categories?.data ?? []).map(categoryToUi),
      locations: (locations?.data ?? []).map(locationToUi),
      items: ((items?.data ?? []) as ApiItem[]).map(itemToUi),
      balances: balancesToUi((balances?.data ?? []) as InventoryBalance[]),
      reasons: wasteReasons(),
      transactions: movementsToTransactions(ledger),
      operators: (users) => operatorsFromMovements(ledger, users),
    };
  }, [
    categories?.data,
    locations?.data,
    items?.data,
    balances?.data,
    movements?.data,
  ]);

  const refetch = useCallback(() => {
    for (const result of results) void result.refetch();
  }, [results]);

  return {
    data,
    status,
    refetch,
    canReadBalances,
    apiItems: items?.data as ApiItem[] | undefined,
  };
}

export function transactionToBatch(
  transaction: Transaction,
): MovementBatchInput {
  const base = { request_id: transaction.id, action: transaction.type };
  switch (transaction.type) {
    case "receive":
      return {
        ...base,
        action: "receive",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          location_id: line.to ?? null,
          quantity: line.quantity,
        })),
      };
    case "transfer":
      return {
        ...base,
        action: "transfer",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          from_location_id: line.from ?? null,
          to_location_id: line.to ?? null,
          quantity: line.quantity,
        })),
      };
    case "waste":
      return {
        ...base,
        action: "waste",
        reason_code: transaction.lines[0]?.reasonId ?? null,
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          location_id: line.from ?? null,
          quantity: line.quantity,
          notes: line.description ?? null,
        })),
      };
    case "consume":
      return {
        ...base,
        action: "consume",
        entries: transaction.lines.map((line) => ({
          item_id: line.itemId,
          location_id: line.from ?? null,
          quantity: line.quantity,
        })),
      };
    case "adjust":
      throw new Error("adjustments are recorded with a physical count");
  }
}

/** Writes that change inventory; each refreshes the read model on success. */
export function useInventoryActions(apiItems: ApiItem[] | undefined) {
  const client = useQueryClient();
  const refresh = () =>
    client.invalidateQueries({ queryKey: inventoryKeys.all });

  const record = useMutation({
    mutationFn: (batch: MovementBatchInput) =>
      opsApi.recordMovementBatch(batch),
    onSuccess: refresh,
  });

  const saveEntry = useMutation({
    mutationFn: async ({
      entry,
      creating,
    }: {
      entry: CatalogEntry;
      creating: boolean;
    }) => {
      switch (entry.kind) {
        case "items": {
          const existing = apiItems?.find((item) => item.id === entry.value.id);
          const input = itemInputFromUi(entry.value, existing);
          return creating
            ? opsApi.createItem(input)
            : opsApi.updateItem(entry.value.id, input);
        }
        case "categories": {
          const input = categoryInputFromUi(entry.value);
          return creating
            ? opsApi.createCategory(input)
            : opsApi.updateCategory(entry.value.id, input);
        }
        case "locations": {
          const input = locationInputFromUi(entry.value);
          return creating
            ? opsApi.createLocation(input)
            : opsApi.updateLocation(entry.value.id, input);
        }
        case "reasons":
          throw new Error("waste reasons are fixed and cannot be edited");
      }
    },
    onSuccess: refresh,
  });

  const setActive = useMutation({
    mutationFn: async ({
      kind,
      id,
      active,
    }: {
      kind: CatalogKind;
      id: string;
      active: boolean;
    }) => {
      switch (kind) {
        case "items":
          return opsApi.setItemActive(id, active);
        case "categories":
          return opsApi.setCategoryActive(id, active);
        case "locations":
          return opsApi.setLocationActive(id, active);
        case "reasons":
          throw new Error("waste reasons are fixed and cannot be changed");
      }
    },
    onSuccess: refresh,
  });

  const recordTransaction = useCallback(
    (transaction: Transaction) =>
      record.mutateAsync(transactionToBatch(transaction)).then(() => undefined),
    [record],
  );

  const adjustBalance = useCallback(
    (requestId: string, itemId: string, locationId: string, actual: number) =>
      record
        .mutateAsync({
          request_id: requestId,
          action: "adjust",
          entries: [
            {
              item_id: itemId,
              location_id: locationId,
              physical_count: actual,
            },
          ],
        })
        .then(() => undefined),
    [record],
  );

  return {
    recordTransaction,
    adjustBalance,
    saveEntry: (entry: CatalogEntry, creating: boolean) =>
      saveEntry.mutateAsync({ entry, creating }).then(() => undefined),
    setActive: (kind: CatalogKind, id: string, active: boolean) =>
      setActive.mutateAsync({ kind, id, active }).then(() => undefined),
  };
}

export type { Item, NamedEntity };
