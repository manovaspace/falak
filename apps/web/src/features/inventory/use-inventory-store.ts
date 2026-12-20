import { useQuery } from "@tanstack/react-query";
import { useCallback, useMemo } from "react";
import { useCurrentUser, useModules, usePermissions } from "../../lib/auth";
import type { Store } from "../../lib/store";
import { opsApi } from "../../shared/api";
import { useInventoryActions } from "./api/inventory";
import { inventoryKeys } from "./api/keys";
import { reasonToUi, wasteReasons } from "./model/mappers";

/**
 * The inventory read model and its writes. The store holds what the role may
 * see and the active waste reasons from the API (falling back to the default
 * list while loading); the writes go to the API and refresh the inventory
 * queries on success.
 */
export function useInventoryStore() {
  const account = useCurrentUser();
  const permissions = usePermissions();
  const modules = useModules();
  const actions = useInventoryActions();
  const inventoryEnabled = Boolean(account) && modules.has("inventory");

  const reasonsQuery = useQuery({
    queryKey: [...inventoryKeys.all, "reasons", "waste"],
    queryFn: () =>
      opsApi.listReasons({ type: "waste", is_active: true, page_size: 100 }),
    staleTime: 5 * 60_000,
    enabled: inventoryEnabled,
  });

  const reasons = useMemo(() => {
    const items = reasonsQuery.data?.items;
    if (!items || items.length === 0) return wasteReasons();
    return items.map(reasonToUi);
  }, [reasonsQuery.data]);

  const store = useMemo<Store>(
    () => ({
      users: account ? [account] : [],
      balancesVisible:
        permissions.has("inventory.balance.read") && modules.has("inventory"),
      canManageCatalog: permissions.has("inventory.catalog.manage"),
      reasons,
    }),
    [account, permissions, modules, reasons],
  );

  const setActualBalance = useCallback(
    (requestId: string, itemId: string, locationId: string, actual: number) =>
      actions.adjustBalance(requestId, itemId, locationId, actual),
    [actions],
  );

  return {
    store,
    addTransaction: actions.recordTransaction,
    setActualBalance,
    saveCatalogEntry: actions.saveEntry,
    setCatalogEntryActive: actions.setActive,
  };
}
