"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import FinanceAccountsPage from "../../../../features/finance/FinanceAccountsPage";

export default function FinanceAccountsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <FinanceAccountsPage />
    </Suspense>
  );
}
