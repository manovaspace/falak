"use client";

import { Suspense } from "react";
import ProvidersPage from "../../../../components/finance/ProvidersPage";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";

export default function FinanceProvidersRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ProvidersPage />
    </Suspense>
  );
}
