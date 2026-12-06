"use client";

import { useRouter } from "next/navigation";
import ReportsPage from "../../../../features/inventory/ReportsPage";
import { transactionHref } from "../../../../lib/operations";

export default function ReportsRoute() {
  const router = useRouter();

  return (
    <ReportsPage
      onBack={() => router.back()}
      onOpenTransaction={(id) => router.push(transactionHref(id))}
    />
  );
}
