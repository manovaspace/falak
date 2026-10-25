"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import TeamPage from "../../../components/TeamPage";
import { type User, useStore } from "../../../lib/store";

export default function TeamRoute() {
  const router = useRouter();
  const { store, update } = useStore();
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

  return (
    <TeamPage
      store={store}
      update={update}
      user={activeUser}
      onOpenTransaction={(id) => router.push(`/activity?transaction=${id}`)}
    />
  );
}
