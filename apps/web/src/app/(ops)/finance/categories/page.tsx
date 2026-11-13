"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ReceiptCategoriesPage from "../../../../components/receipts/ReceiptCategoriesPage";

export default function FinanceCategoriesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ReceiptCategoriesPage />
    </Suspense>
  );
}
