"use client";

import HomePage from "../../../components/HomePage";
import { useCurrentUser } from "../../../lib/auth";
import { useOperations } from "../../../lib/operations-context";
import { useStore } from "../../../lib/store";

export default function InventoryOverviewRoute() {
  const { store } = useStore();
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return <HomePage store={store} user={activeUser} onAction={openAction} />;
}
