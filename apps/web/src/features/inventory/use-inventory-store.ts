import { useCallback, useMemo } from "react";
import { useCurrentUser, useModules, usePermissions } from "../../lib/auth";
import { useInventoryActions } from "../../lib/data/inventory";
import { wasteReasons } from "../../lib/data/mappers";
import type { Store } from "../../lib/store";

/**
 * The inventory read model and its writes. The store holds what the role may
 * see and the fixed waste reasons; the writes go to the API and refresh the
 * inventory queries on success.
 */
export function useInventoryStore() {
  const account = useCurrentUser();
  const permissions = usePermissions();
  const modules = useModules();
  const actions = useInventoryActions();

  const store = useMemo<Store>(
    () => ({
      users: account ? [account] : [],
      balancesVisible:
        permissions.has("inventory.balance.read") && modules.has("inventory"),
      canManageCatalog: permissions.has("inventory.catalog.manage"),
      reasons: wasteReasons(),
    }),
    [account, permissions, modules],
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
