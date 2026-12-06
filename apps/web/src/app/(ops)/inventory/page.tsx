"use client";

import { useStockAlerts } from "../../../features/inventory/api/lookups";
import HomePage from "../../../features/inventory/HomePage";
import { inventoryAttention } from "../../../lib/attention";
import { useCurrentUser, usePermissions } from "../../../lib/auth";
import { useOperations } from "../../../lib/operations-context";

export default function InventoryOverviewRoute() {
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  const permissions = usePermissions();
  const canReadStock = permissions.has("inventory.balance.read");
  const alerts = useStockAlerts(canReadStock);
  if (!activeUser) return null;

  return (
    <HomePage
      user={activeUser}
      onAction={openAction}
      attention={inventoryAttention({
        permitted: canReadStock,
        out: alerts.out,
        low: alerts.low,
      })}
    />
  );
}
