"use client";

import { useRouter } from "next/navigation";
import HomePage from "../../../components/HomePage";
import { useCurrentUser } from "../../../lib/auth";
import { transactionHref } from "../../../lib/operations";
import { useOperations } from "../../../lib/operations-context";
import { useStore } from "../../../lib/store";

export default function InventoryOverviewRoute() {
  const router = useRouter();
  const { store } = useStore();
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <HomePage
      store={store}
      user={activeUser}
      onAction={openAction}
      onViewActivity={() => router.push("/inventory/history")}
      onOpenTransaction={(id) => router.push(transactionHref(id))}
    />
  );
}
