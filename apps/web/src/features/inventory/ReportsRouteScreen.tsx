"use client";

import { useRouter } from "next/navigation";
import { transactionHref } from "../../lib/operations";
import ReportsPage from "./ReportsPage";

export default function ReportsRouteScreen() {
  const router = useRouter();

  return (
    <ReportsPage
      onBack={() => router.back()}
      onOpenTransaction={(id) => router.push(transactionHref(id))}
    />
  );
}
