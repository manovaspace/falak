"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ProvidersPage from "../../../../features/finance/ProvidersPage";

export default function FinanceProvidersRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ProvidersPage />
    </Suspense>
  );
}
