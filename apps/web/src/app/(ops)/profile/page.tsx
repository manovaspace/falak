"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import ProfilePage from "../../../components/ProfilePage";
import { markMessageRead, type User, useStore } from "../../../lib/store";

export default function ProfileRoute() {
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

  const userMessages = store.messages.filter((m) => m.userId === activeUser.id);

  return (
    <ProfilePage
      user={activeUser}
      messages={userMessages}
      onReadMessage={(id) => update((s) => markMessageRead(s, id))}
      onBack={() => router.back()}
      onLogout={() => {
        try {
          localStorage.removeItem("fryto-session");
        } catch {}
        router.push("/login");
      }}
    />
  );
}
