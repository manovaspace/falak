import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import { ActivityRouteContent } from "../../../../features/inventory/ActivityRouteScreen";

export default function ActivityRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <ActivityRouteContent />
    </Suspense>
  );
}
