"use client";

import type { Movement, OpsState } from "@fryto/ops-core";
import { OPS_SCHEMA_VERSION, OpsApiClient } from "@fryto/ops-core";
import type { ReactNode } from "react";
import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import { useAuth } from "@/components/auth/auth-provider";

interface OpsContextValue {
  state: OpsState;
  dashboardSummary: Awaited<ReturnType<OpsApiClient["getDashboardSummary"]>>;
  movementTotal: number;
  ready: boolean;
  error: string | null;
  refresh: () => Promise<void>;
  listMovements: (
    query: Parameters<OpsApiClient["listMovements"]>[0],
  ) => ReturnType<OpsApiClient["listMovements"]>;
  listBalances: (
    query: Parameters<OpsApiClient["listBalances"]>[0],
  ) => ReturnType<OpsApiClient["listBalances"]>;
  loadItemBalances: (
    itemId: string,
    locationIds?: string[],
  ) => Promise<Map<string, number>>;
  listItems: (
    query: Parameters<OpsApiClient["listItems"]>[0],
  ) => ReturnType<OpsApiClient["listItems"]>;
  listLocations: (
    query: Parameters<OpsApiClient["listLocations"]>[0],
  ) => ReturnType<OpsApiClient["listLocations"]>;
  listItemLocationSettings: (
    query: Parameters<OpsApiClient["listItemLocationSettings"]>[0],
  ) => ReturnType<OpsApiClient["listItemLocationSettings"]>;
  recordMovement: (movement: Movement) => Promise<void>;
  createCategory: (
    input: Parameters<OpsApiClient["createCategory"]>[0],
  ) => Promise<Awaited<ReturnType<OpsApiClient["createCategory"]>>>;
  updateCategory: (
    id: string,
    input: Parameters<OpsApiClient["updateCategory"]>[1],
  ) => Promise<void>;
  setCategoryActive: (id: string, active: boolean) => Promise<void>;
  createLocation: (
    input: Parameters<OpsApiClient["createLocation"]>[0],
  ) => Promise<Awaited<ReturnType<OpsApiClient["createLocation"]>>>;
  updateLocation: (
    id: string,
    input: Parameters<OpsApiClient["updateLocation"]>[1],
  ) => Promise<void>;
  setLocationActive: (id: string, active: boolean) => Promise<void>;
  createItem: (
    input: Parameters<OpsApiClient["createItem"]>[0],
  ) => Promise<Awaited<ReturnType<OpsApiClient["createItem"]>>>;
  updateItem: (
    id: string,
    input: Parameters<OpsApiClient["updateItem"]>[1],
  ) => Promise<void>;
  setItemActive: (id: string, active: boolean) => Promise<void>;
  saveLocationThresholds: (
    itemId: string,
    locationId: string,
    input: Parameters<OpsApiClient["saveLocationThresholds"]>[2],
  ) => Promise<void>;
}

const emptyState = (): OpsState => ({
  schemaVersion: OPS_SCHEMA_VERSION,
  items: [],
  locations: [],
  categories: [],
  locationPars: [],
  movements: [],
  meta: { seededAt: "" },
});
const OpsContext = createContext<OpsContextValue | null>(null);

export function asState(
  snapshot: Awaited<ReturnType<OpsApiClient["getInventorySnapshot"]>>,
): OpsState {
  const legacyCategorySlugs: Record<string, string> = {
    "raw-ingredients": "protein",
    sauces: "sauces_condiments",
  };
  const categories = snapshot.categories.map((row) => ({
    id: row.id,
    slug: row.slug,
    name: row.name_en || row.name_fa,
    parentId: row.parent_id ?? null,
    path: row.path,
    depth: row.depth,
    iconSlug: row.icon_slug || undefined,
    active: row.active,
  }));
  const items = snapshot.items.map((row) => ({
    id: row.id,
    sku: row.sku,
    name: row.name_en || row.name_fa,
    categoryId: row.category_id,
    categorySlug: (legacyCategorySlugs[row.category_slug] ??
      row.category_slug) as OpsState["items"][number]["categorySlug"],
    storageRequirement: row.storage_requirement,
    unit: row.unit as OpsState["items"][number]["unit"],
    minQty: row.min_threshold,
    warnQty: row.warn_threshold ?? undefined,
    imageSlug: row.image_slug ?? undefined,
    active: row.is_active,
  }));
  const locations = snapshot.locations.map((row) => ({
    id: row.id,
    code: row.code,
    name: row.name_en || row.name_fa,
    parentId: row.parent_id ?? null,
    path: row.path,
    depth: row.depth,
    isFacility: row.is_facility ?? false,
    storageCapability:
      row.storage_capability as OpsState["locations"][number]["storageCapability"],
    zoneSlug: row.zone_slug as OpsState["locations"][number]["zoneSlug"],
    classSlug: row.class_slug as OpsState["locations"][number]["classSlug"],
    active: row.is_active,
  }));
  const locationPars = snapshot.locationSettings.map((row) => ({
    itemId: row.item_id,
    locationId: row.location_id,
    minQty: row.min_threshold,
    warnQty: row.warn_threshold ?? undefined,
  }));
  return {
    schemaVersion: OPS_SCHEMA_VERSION,
    categories,
    items,
    locations,
    locationPars,
    movements: [],
    meta: { seededAt: "" },
  };
}

export function OpsProvider({ children }: { children: ReactNode }) {
  const { request, authenticated, ready: authReady, session } = useAuth();
  const client = useMemo(() => new OpsApiClient(request), [request]);
  const [state, setState] = useState<OpsState>(emptyState);
  const [dashboardSummary, setDashboardSummary] = useState<
    Awaited<ReturnType<OpsApiClient["getDashboardSummary"]>>
  >({
    activeItems: 0,
    activeLocations: 0,
    criticalStock: 0,
    approachingStock: 0,
    movementTotal: 0,
    recentMovements: [],
  });
  const [ready, setReady] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const pendingMovementRequests = useRef(
    new Map<
      string,
      Promise<Parameters<OpsApiClient["recordMovementBatch"]>[0]>
    >(),
  );
  const pendingMovementSubject = useRef<string | undefined>(session?.subject);

  useEffect(() => {
    if (pendingMovementSubject.current !== session?.subject) {
      pendingMovementRequests.current.clear();
      pendingMovementSubject.current = session?.subject;
    }
  }, [session?.subject]);

  const refresh = useCallback(async () => {
    if (!authenticated) {
      setState(emptyState());
      setDashboardSummary({
        activeItems: 0,
        activeLocations: 0,
        criticalStock: 0,
        approachingStock: 0,
        movementTotal: 0,
        recentMovements: [],
      });
      setError(null);
      setReady(true);
      return;
    }
    try {
      const [snapshot, summary] = await Promise.all([
        client.getInventorySnapshot(),
        client.getDashboardSummary(),
      ]);
      setState(asState(snapshot));
      setDashboardSummary(summary);
      setError(null);
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : "Unable to load inventory",
      );
      throw cause;
    } finally {
      setReady(true);
    }
  }, [authenticated, client]);

  useEffect(() => {
    if (authReady) void refresh().catch(() => undefined);
  }, [authReady, refresh]);

  const mutate = useCallback(
    async <T,>(action: () => Promise<T>): Promise<T> => {
      const result = await action();
      // A failed read must not make an acknowledged write look retryable.
      await refresh().catch(() => undefined);
      return result;
    },
    [refresh],
  );

  const recordMovement = useCallback(
    async (movement: Movement) => {
      const action =
        movement.type === "intake" || movement.type === "receive"
          ? "receive"
          : movement.type === "transfer"
            ? "transfer"
            : movement.type === "waste"
              ? "waste"
              : movement.type === "adjust"
                ? "adjust"
                : "consume";
      const locationId = movement.toLocationId ?? movement.fromLocationId;
      if (!locationId) throw new Error("Select an inventory location");
      // Key retries by user intent before looking up an adjustment's absolute target.
      const signature = JSON.stringify([
        action,
        movement.itemId,
        movement.qty,
        movement.fromLocationId,
        movement.toLocationId,
        movement.reasonCode,
        movement.notes,
        movement.usagePurpose,
      ]);
      let pending = pendingMovementRequests.current.get(signature);
      if (!pending) {
        pending = (async () => {
          const currentBalance =
            action === "adjust"
              ? await client.listBalances({
                  page: 1,
                  page_size: 1,
                  item_id: movement.itemId,
                  location_id: locationId,
                })
              : null;
          const entry =
            action === "transfer"
              ? {
                  item_id: movement.itemId,
                  from_location_id: movement.fromLocationId,
                  to_location_id: movement.toLocationId,
                  quantity: movement.qty,
                }
              : action === "adjust"
                ? {
                    item_id: movement.itemId,
                    location_id: locationId,
                    physical_count: Math.max(
                      0,
                      (currentBalance?.items[0]?.current_stock ?? 0) +
                        movement.qty,
                    ),
                  }
                : {
                    item_id: movement.itemId,
                    location_id: locationId,
                    quantity: movement.qty,
                  };
          const command: Omit<
            Parameters<OpsApiClient["recordMovementBatch"]>[0],
            "request_id"
          > = {
            action,
            entries: [entry],
            reason_code: movement.reasonCode,
            notes: movement.notes,
          };
          return { ...command, request_id: crypto.randomUUID() };
        })();
        pendingMovementRequests.current.set(signature, pending);
        // A failed balance read has not issued a write and can be attempted again.
        void pending.catch(() =>
          pendingMovementRequests.current.delete(signature),
        );
      }
      const command = await pending;
      await mutate(() => client.recordMovementBatch(command));
      pendingMovementRequests.current.delete(signature);
    },
    [client, mutate],
  );

  const loadItemBalances = useCallback(
    async (
      itemId: string,
      locationIds = state.locations.map((row) => row.id),
    ) => {
      // Query only displayed/selected location options, never all pages.
      const pages = await Promise.all(
        [...new Set(locationIds)].map((locationId) =>
          client.listBalances({
            page: 1,
            page_size: 1,
            item_id: itemId,
            location_id: locationId,
          }),
        ),
      );
      return new Map(
        pages.flatMap((page) =>
          page.items.map(
            (row) =>
              [`${row.item_id}:${row.location_id}`, row.current_stock] as const,
          ),
        ),
      );
    },
    [client, state.locations],
  );

  const value = useMemo<OpsContextValue>(
    () => ({
      state,
      dashboardSummary,
      movementTotal: dashboardSummary.movementTotal,
      ready,
      error,
      refresh,
      listMovements: (query) => client.listMovements(query),
      listBalances: (query) => client.listBalances(query),
      loadItemBalances,
      listItems: (query) => client.listItems(query),
      listLocations: (query) => client.listLocations(query),
      listItemLocationSettings: (query) =>
        client.listItemLocationSettings(query),
      recordMovement,
      createCategory: (input) => mutate(() => client.createCategory(input)),
      updateCategory: async (id, input) => {
        await mutate(() => client.updateCategory(id, input));
      },
      setCategoryActive: (id, active) =>
        mutate(() => client.setCategoryActive(id, active)),
      createLocation: (input) => mutate(() => client.createLocation(input)),
      updateLocation: async (id, input) => {
        await mutate(() => client.updateLocation(id, input));
      },
      setLocationActive: (id, active) =>
        mutate(() => client.setLocationActive(id, active)),
      createItem: (input) => mutate(() => client.createItem(input)),
      updateItem: async (id, input) => {
        await mutate(() => client.updateItem(id, input));
      },
      setItemActive: (id, active) =>
        mutate(() => client.setItemActive(id, active)),
      saveLocationThresholds: async (itemId, locationId, input) => {
        await mutate(() =>
          client.saveLocationThresholds(itemId, locationId, input),
        );
      },
    }),
    [
      state,
      dashboardSummary,
      ready,
      error,
      refresh,
      recordMovement,
      loadItemBalances,
      mutate,
      client,
    ],
  );

  return <OpsContext.Provider value={value}>{children}</OpsContext.Provider>;
}

export function useOps(): OpsContextValue {
  const ctx = useContext(OpsContext);
  if (!ctx) throw new Error("useOps must be used within OpsProvider");
  return ctx;
}
