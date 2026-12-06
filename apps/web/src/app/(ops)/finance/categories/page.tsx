"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ExpenseCategoriesPage from "../../../../features/finance/expenses/ExpenseCategoriesPage";

export default function FinanceCategoriesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ExpenseCategoriesPage />
    </Suspense>
  );
}
