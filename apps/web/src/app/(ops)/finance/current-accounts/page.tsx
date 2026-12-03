"use client";

import { Suspense } from "react";
import CurrentAccountsPage from "../../../../components/finance/CurrentAccountsPage";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";

export default function FinanceCurrentAccountsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <CurrentAccountsPage />
    </Suspense>
  );
}
