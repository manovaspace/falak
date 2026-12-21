import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import SalesSettingsPage from "../../../../features/sales/SalesSettingsPage";

export default function SalesSettingsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <SalesSettingsPage />
    </Suspense>
  );
}
