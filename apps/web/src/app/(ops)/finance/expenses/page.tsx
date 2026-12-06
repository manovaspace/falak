import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import { ExpensesRouteContent } from "../../../../features/finance/expenses/ExpensesRouteScreen";

export default function ExpensesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <ExpensesRouteContent />
    </Suspense>
  );
}
