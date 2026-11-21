"use client";

import { useParams } from "next/navigation";
import { Suspense } from "react";
import ExpenseCategoryDetailPage from "../../../../../components/expenses/ExpenseCategoryDetailPage";
import { ListPageSkeleton } from "../../../../../components/loading/Skeletons";

export default function FinanceCategoryDetailRoute() {
  const params = useParams<{ id: string }>();
  return (
    <Suspense fallback={<ListPageSkeleton rows={4} />}>
      <ExpenseCategoryDetailPage id={params.id} />
    </Suspense>
  );
}
