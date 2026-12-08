import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import DayClosesPage from "../../../../features/sales/DayClosesPage";

export default function DayClosesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <DayClosesPage />
    </Suspense>
  );
}
