"use client";

import { inventoryAttention } from "../../lib/attention";
import { useCurrentUser, usePermissions } from "../../lib/auth";
import { useOperations } from "../../lib/operations-context";
import { useStockAlerts } from "./api/lookups";
import HomePage from "./HomePage";

export default function InventoryHomeScreen() {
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
