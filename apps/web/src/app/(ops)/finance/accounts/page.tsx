"use client";

import { Suspense } from "react";
import FinanceAccountsPage from "../../../../components/finance/FinanceAccountsPage";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";

export default function FinanceAccountsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <FinanceAccountsPage />
    </Suspense>
  );
}
