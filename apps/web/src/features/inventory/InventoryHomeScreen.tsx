"use client";

import { useCurrentUser } from "../../lib/auth";
import { useOperations } from "../../lib/operations-context";
import { useAttention } from "../attention";
import HomePage from "./HomePage";

export default function InventoryHomeScreen() {
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  const attention = useAttention("inventory");
  if (!activeUser) return null;

  return (
    <HomePage user={activeUser} onAction={openAction} attention={attention} />
  );
}
