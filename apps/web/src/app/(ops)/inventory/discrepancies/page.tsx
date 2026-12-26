import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import DiscrepanciesPage from "../../../../features/discrepancies/DiscrepanciesPage";

export default function InventoryDiscrepanciesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton />}>
      <DiscrepanciesPage lockedModule="inventory" />
    </Suspense>
  );
}
