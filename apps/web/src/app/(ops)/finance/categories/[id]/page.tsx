"use client";

import { useParams } from "next/navigation";
import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../../components/loading/Skeletons";
import ExpenseCategoryDetailPage from "../../../../../features/finance/expenses/ExpenseCategoryDetailPage";

export default function FinanceCategoryDetailRoute() {
  const params = useParams<{ id: string }>();
  return (
    <Suspense fallback={<ListPageSkeleton rows={4} />}>
      <ExpenseCategoryDetailPage id={params.id} />
    </Suspense>
  );
}
