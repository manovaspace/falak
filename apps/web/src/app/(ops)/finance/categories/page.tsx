import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import TransactionCategoriesPage from "../../../../features/finance/transactions/TransactionCategoriesPage";

export default function FinanceCategoriesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <TransactionCategoriesPage />
    </Suspense>
  );
}
