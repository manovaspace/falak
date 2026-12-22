import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import { TransactionsRouteContent } from "../../../../features/finance/transactions/TransactionsRouteScreen";

export default function TransactionsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <TransactionsRouteContent />
    </Suspense>
  );
}
