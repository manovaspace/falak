"use client";

import HomePage from "../../../components/HomePage";
import { useCurrentUser } from "../../../lib/auth";
import { useOperations } from "../../../lib/operations-context";

export default function InventoryOverviewRoute() {
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return <HomePage user={activeUser} onAction={openAction} />;
}
