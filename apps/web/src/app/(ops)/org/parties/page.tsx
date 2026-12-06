"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import PartiesDirectoryPage from "../../../../features/finance/parties/PartiesDirectoryPage";

export default function OrgPartiesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <PartiesDirectoryPage />
    </Suspense>
  );
}
