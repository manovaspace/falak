"use client";

import { useEffect, useState } from "react";
import ReceiptsPage from "../../../components/ReceiptsPage";
import { useOperations } from "../../../lib/operations-context";
import { type User, useStore } from "../../../lib/store";

export default function ReceiptsRoute() {
  const { store, update } = useStore();
  const { openAction } = useOperations();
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

  return (
    <ReceiptsPage
      store={store}
      update={update}
      onOpenReceiptWizard={() => openAction("receipt")}
      user={activeUser}
    />
  );
}
