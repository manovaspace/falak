"use client";

import { useRouter } from "next/navigation";
import TeamPage from "../../../components/TeamPage";
import { useCurrentUser } from "../../../lib/auth";
import { transactionHref } from "../../../lib/operations";
import { useStore } from "../../../lib/store";

export default function TeamRoute() {
  const router = useRouter();
  const { store, update } = useStore();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <TeamPage
      store={store}
      update={update}
      user={activeUser}
      onOpenTransaction={(id) => router.push(transactionHref(id))}
    />
  );
}
