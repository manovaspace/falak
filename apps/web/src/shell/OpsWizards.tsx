"use client";

import dynamic from "next/dynamic";
import type { ComponentProps } from "react";
import { useInventoryStore } from "../features/inventory";
import type { OperationAction, User } from "../lib/store";

const AdjustWizard = dynamic(
  () => import("../features/inventory").then((mod) => mod.AdjustWizard),
  { ssr: false },
);

const MovementWizard = dynamic(
  () => import("../features/inventory").then((mod) => mod.MovementWizard),
  { ssr: false },
);

const TransactionWizard = dynamic(
  () => import("../features/finance").then((mod) => mod.TransactionWizard),
  { ssr: false },
);

/**
 * Mounts `useInventoryStore()` only while an inventory wizard is open, so
 * non-inventory routes (for example `/finance/*`) do not fetch waste reasons
 * on boot.
 */
function ActiveInventoryWizard({
  action,
  user,
  onClose,
}: {
  action: Exclude<OperationAction, "transaction">;
  user: User;
  onClose: () => void;
}) {
  const { store, addTransaction, setActualBalance } = useInventoryStore();
  if (action === "adjust") {
    return (
      <AdjustWizard
        store={store}
        user={user}
        onSubmit={setActualBalance}
        onClose={onClose}
      />
    );
  }
  return (
    <MovementWizard
      type={action}
      store={store}
      user={user}
      onSubmit={addTransaction}
      onClose={onClose}
    />
  );
}

export function OpsActiveWizard({
  action,
  orgId,
  user,
  draftId,
  onCreateExpense,
  onClose,
}: {
  action: OperationAction;
  orgId: string | null;
  user: User;
  draftId: string | null;
  onCreateExpense: ComponentProps<typeof TransactionWizard>["onSubmit"];
  onClose: () => void;
}) {
  if (action === "transaction") {
    return (
      <TransactionWizard
        orgId={orgId}
        userId={user.id}
        draftId={draftId}
        onSubmit={onCreateExpense}
        onClose={onClose}
      />
    );
  }
  return (
    <ActiveInventoryWizard action={action} user={user} onClose={onClose} />
  );
}
