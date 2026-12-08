import { Suspense } from "react";
import { ListPageSkeleton } from "../../../components/loading/Skeletons";
import DayClosesPage from "../../../features/sales/DayClosesPage";

/** The sales module opens on the day closes list, the module's only section. */
export default function SalesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <DayClosesPage />
    </Suspense>
  );
}
