"use client";

import { useRouter } from "next/navigation";
import ProfilePage from "../../../components/ProfilePage";
import { useAuthState, useCurrentUser } from "../../../lib/auth";
import { signOut, updateDisplayName } from "../../../lib/auth-client";
import { useStore } from "../../../lib/store";

export default function ProfileRoute() {
  const router = useRouter();
  useStore();
  const activeUser = useCurrentUser();
  const auth = useAuthState();
  if (!activeUser) return null;

  return (
    <ProfilePage
      user={activeUser}
      displayName={auth.session?.displayName ?? ""}
      onSaveName={updateDisplayName}
      onBack={() => router.back()}
      onLogout={() => {
        void signOut();
        router.push("/login");
      }}
    />
  );
}
