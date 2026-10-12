"use client";

import type { Category, Item, Location } from "@fryto/ops-core";
import { OpsApiClient } from "@fryto/ops-core";
import { Button, DataValue, Input } from "@manovaspace/ui";
import { useCallback, useEffect, useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale } from "@/components/i18n/locale-provider";
import { asState, useOps } from "./ops-provider";

const emptySnapshot = {
  items: [],
  locations: [],
  categories: [],
  locationSettings: [],
  balances: [],
};
type Query = {
  page: number;
  page_size: number;
  q?: string;
  is_active?: boolean;
};

function useLookup<T extends { id: string }>(
  initial: T[],
  load: (query: Query) => Promise<{ items: T[]; total: number }>,
  query: string,
  selectedIds: string[],
  enabled: boolean,
  activeOnly: boolean,
) {
  const [rows, setRows] = useState(initial);
  const [pagination, setPagination] = useState({ query, page: 1 });
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const page = pagination.query === query ? pagination.page : 1;
  const selected = selectedIds.filter(Boolean).join(",");
  useEffect(() => {
    if (!enabled) return;
    let current = true;
    setLoading(true);
    setError(null);
    const timer = setTimeout(() => {
      void load({
        page,
        page_size: 50,
        ...(query ? { q: query } : {}),
        ...(activeOnly ? { is_active: true } : {}),
      })
        .then((result) => {
          if (!current) return;
          // Retain only selected records across pages, never visited page history.
          setRows((previous) => [
            ...result.items,
            ...previous.filter(
              (row) =>
                selected.split(",").includes(row.id) &&
                !result.items.some((entry) => entry.id === row.id),
            ),
          ]);
          setTotal(result.total);
        })
        .catch((cause: unknown) => {
          if (current)
            setError(
              cause instanceof Error
                ? cause.message
                : "Unable to load inventory",
            );
        })
        .finally(() => {
          if (current) setLoading(false);
        });
    }, 200);
    return () => {
      current = false;
      clearTimeout(timer);
    };
  }, [load, page, query, selected, enabled, activeOnly]);
  return {
    rows,
    page,
    total,
    loading,
    error,
    setPage: (next: number) => setPagination({ query, page: next }),
  };
}

export function useInventoryLookups({
  itemQuery = "",
  itemId = "",
  locationIds = [],
  categoryIds = [],
  itemsEnabled = true,
  locationsEnabled = true,
  categoriesEnabled = false,
  activeOnly = true,
}: {
  itemQuery?: string;
  itemId?: string;
  locationIds?: string[];
  categoryIds?: string[];
  itemsEnabled?: boolean;
  locationsEnabled?: boolean;
  categoriesEnabled?: boolean;
  activeOnly?: boolean;
} = {}) {
  const { request } = useAuth();
  const { state } = useOps();
  const client = useMemo(() => new OpsApiClient(request), [request]);
  const [locationQuery, setLocationQuery] = useState("");
  const loadItems = useCallback(
    async (query: Query) => {
      const result = await client.listItems(query);
      return {
        items: asState({ ...emptySnapshot, items: result.items }).items,
        total: result.total,
      };
    },
    [client],
  );
  const loadLocations = useCallback(
    async (query: Query) => {
      const result = await client.listLocations(query);
      return {
        items: asState({ ...emptySnapshot, locations: result.items }).locations,
        total: result.total,
      };
    },
    [client],
  );
  const loadCategories = useCallback(
    async ({ page, page_size, is_active }: Query) => {
      const result = await client.listCategories({
        page,
        page_size,
        is_active,
      });
      return {
        items:
          asState({ ...emptySnapshot, categories: result.items }).categories ??
          [],
        total: result.total,
      };
    },
    [client],
  );
  const itemLookup = useLookup<Item>(
    state.items,
    loadItems,
    itemQuery,
    [itemId],
    itemsEnabled,
    activeOnly,
  );
  const locationLookup = useLookup<Location>(
    state.locations,
    loadLocations,
    locationQuery,
    locationIds,
    locationsEnabled,
    activeOnly,
  );
  const categoryLookup = useLookup<Category>(
    state.categories ?? [],
    loadCategories,
    "",
    categoryIds,
    categoriesEnabled,
    activeOnly,
  );
  return {
    items: itemLookup.rows,
    locations: locationLookup.rows,
    categories: categoryLookup.rows,
    itemLookup,
    locationLookup,
    categoryLookup,
    locationQuery,
    setLocationQuery,
  };
}

export function LookupControls({
  lookup,
  search,
  onSearch,
  label,
}: {
  lookup: {
    page: number;
    total: number;
    loading: boolean;
    error: string | null;
    setPage: (page: number) => void;
  };
  search?: string;
  onSearch?: (query: string) => void;
  label: string;
}) {
  const { t, locale } = useLocale();
  return (
    <div className="space-y-2">
      {onSearch ? (
        <Input
          aria-label={label}
          placeholder={label}
          value={search ?? ""}
          onChange={(event) => onSearch(event.target.value)}
        />
      ) : null}
      {lookup.error ? (
        <p className="text-sm text-destructive" role="alert">
          {lookup.error}
        </p>
      ) : null}
      <div
        className="flex items-center justify-between gap-2"
        aria-label={label}
      >
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={lookup.loading || lookup.page <= 1}
          onClick={() => lookup.setPage(lookup.page - 1)}
        >
          {t("wizard.back")}
        </Button>
        <span className="text-sm text-muted-foreground" role="status">
          {lookup.loading ? (
            t("common.loading")
          ) : (
            <>
              <DataValue
                value={lookup.page}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />{" "}
              /{" "}
              <DataValue
                value={Math.max(1, Math.ceil(lookup.total / 50))}
                locale={locale === "fa" ? "fa-IR" : "en-US"}
              />
            </>
          )}
        </span>
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={lookup.loading || lookup.page * 50 >= lookup.total}
          onClick={() => lookup.setPage(lookup.page + 1)}
        >
          {t("wizard.next")}
        </Button>
      </div>
    </div>
  );
}
