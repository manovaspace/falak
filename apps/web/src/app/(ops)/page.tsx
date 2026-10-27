"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import HomePage from "../../components/HomePage";
import { TransactionPage } from "../../components/TransactionPage";
import { useCurrentUser } from "../../lib/auth";
import { useOperations } from "../../lib/operations-context";
import { useStore } from "../../lib/store";

export default function HomeRoute() {
  const router = useRouter();
  const { store } = useStore();
  const { openAction } = useOperations();
  const [selectedTransactionId, setSelectedTransactionId] = useState<
    string | null
  >(null);
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  const selectedTransaction = store.transactions.find(
    (t) => t.id === selectedTransactionId,
  );

  if (selectedTransaction) {
    return (
      <TransactionPage
        store={store}
        transaction={selectedTransaction}
        onBack={() => setSelectedTransactionId(null)}
      />
    );
  }

  return (
    <HomePage
      store={store}
      user={activeUser}
      onAction={openAction}
      onViewActivity={() => router.push("/activity")}
      onOpenTransaction={setSelectedTransactionId}
    />
  );
}
