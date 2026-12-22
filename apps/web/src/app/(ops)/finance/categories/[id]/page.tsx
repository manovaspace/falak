import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../../components/loading/Skeletons";
import TransactionCategoryDetailPage from "../../../../../features/finance/transactions/TransactionCategoryDetailPage";

export default async function FinanceCategoryDetailRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <Suspense fallback={<ListPageSkeleton rows={4} />}>
      <TransactionCategoryDetailPage id={id} />
    </Suspense>
  );
}
