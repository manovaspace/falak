"use client";

import { useRouter } from "next/navigation";
import ProfilePage from "../../../components/ProfilePage";
import { useAuthState, useCurrentUser } from "../../../lib/auth";
import { signOut, updateDisplayName } from "../../../lib/auth-client";
import { markMessageRead, useStore } from "../../../lib/store";

export default function ProfileRoute() {
  const router = useRouter();
  const { store, update } = useStore();
  const activeUser = useCurrentUser();
  const auth = useAuthState();
  if (!activeUser) return null;

  const userMessages = store.messages.filter((m) => m.userId === activeUser.id);

  return (
    <ProfilePage
      user={activeUser}
      displayName={auth.session?.displayName ?? ""}
      messages={userMessages}
      onReadMessage={(id) => update((s) => markMessageRead(s, id))}
      onSaveName={updateDisplayName}
      onBack={() => router.back()}
      onLogout={() => {
        void signOut();
        router.push("/login");
      }}
    />
  );
}
