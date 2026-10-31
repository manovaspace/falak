"use client";

import { useRouter } from "next/navigation";
import TeamPage from "../../../components/TeamPage";
import { useCurrentUser } from "../../../lib/auth";
import { transactionHref } from "../../../lib/operations";
import { useStore } from "../../../lib/store";

export default function TeamRoute() {
  const router = useRouter();
  const { store } = useStore();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <TeamPage
      store={store}
      onOpenTransaction={(id) => router.push(transactionHref(id))}
      onOpenSettings={() => router.push("/settings")}
    />
  );
}
