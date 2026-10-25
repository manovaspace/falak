"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import HomePage from "../../components/HomePage";
import { TransactionPage } from "../../components/TransactionPage";
import { AdjustWizard, MovementWizard } from "../../components/wizards";
import { type ActionType, type User, useStore } from "../../lib/store";

export default function HomeRoute() {
  const router = useRouter();
  const { store, addTransaction, setActualBalance } = useStore();
  const [activeAction, setActiveAction] = useState<ActionType | null>(null);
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

  const handleAction = (action: ActionType) => {
    if (activeUser.role === "staff" && action === "adjust") {
      return;
    }
    setActiveAction(action);
  };

  const selectedTransaction = store.transactions.find(
    (t) => t.id === selectedTransactionId,
  );

  if (activeAction) {
    if (activeAction === "adjust" && activeUser.role === "staff") {
      setActiveAction(null);
      return null;
    }
    return activeAction === "adjust" ? (
      <AdjustWizard
        store={store}
        user={activeUser}
        onSubmit={setActualBalance}
        onClose={() => setActiveAction(null)}
      />
    ) : (
      <MovementWizard
        type={activeAction}
        store={store}
        user={activeUser}
        onSubmit={addTransaction}
        onClose={() => setActiveAction(null)}
      />
    );
  }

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
      onAction={handleAction}
      onViewActivity={() => router.push("/activity")}
      onOpenTransaction={setSelectedTransactionId}
    />
  );
}
