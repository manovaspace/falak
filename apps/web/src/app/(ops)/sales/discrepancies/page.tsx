import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import DiscrepanciesPage from "../../../../features/discrepancies/DiscrepanciesPage";

export default function SalesDiscrepanciesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton />}>
      <DiscrepanciesPage lockedModule="sales" />
    </Suspense>
  );
}
