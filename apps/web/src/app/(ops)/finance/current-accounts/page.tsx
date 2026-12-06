"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import CurrentAccountsPage from "../../../../features/finance/CurrentAccountsPage";

export default function FinanceCurrentAccountsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <CurrentAccountsPage />
    </Suspense>
  );
}
