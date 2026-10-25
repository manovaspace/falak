"use client";

import { useRouter } from "next/navigation";
import ReportsPage from "../../../components/ReportsPage";
import { useStore } from "../../../lib/store";

export default function ReportsRoute() {
  const router = useRouter();
  const { store } = useStore();

  return (
    <ReportsPage
      store={store}
      onBack={() => router.back()}
      onOpenTransaction={(id) => router.push(`/activity?transaction=${id}`)}
    />
  );
}
