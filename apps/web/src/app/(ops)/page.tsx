"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import HomePage from "../../components/HomePage";
import { TransactionPage } from "../../components/TransactionPage";
import { useOperations } from "../../lib/operations-context";
import { type User, useStore } from "../../lib/store";

export default function HomeRoute() {
  const router = useRouter();
  const { store } = useStore();
  const { openAction } = useOperations();
  const [selectedTransactionId, setSelectedTransactionId] = useState<
    string | null
  >(null);
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    try {
      const saved = localStorage.getItem("fryto-session");
      if (saved) {
        const found = store.users.find((u) => u.id === saved);
        if (found) setUser(found);
      }
    } catch {}
  }, [store.users]);

  const activeUser = user ?? store.users[0];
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
