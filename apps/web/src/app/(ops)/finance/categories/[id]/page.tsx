import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../../components/loading/Skeletons";
import ExpenseCategoryDetailPage from "../../../../../features/finance/expenses/ExpenseCategoryDetailPage";

export default async function FinanceCategoryDetailRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return (
    <Suspense fallback={<ListPageSkeleton rows={4} />}>
      <ExpenseCategoryDetailPage id={id} />
    </Suspense>
  );
}
