"use client";

import { Suspense } from "react";
import ExpenseCategoriesPage from "../../../../components/expenses/ExpenseCategoriesPage";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";

export default function FinanceCategoriesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ExpenseCategoriesPage />
    </Suspense>
  );
}
