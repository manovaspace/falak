import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ChequesRegisterPage from "../../../../features/finance/cheques/ChequesRegisterPage";

export default function FinanceChequesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={6} />}>
      <ChequesRegisterPage />
    </Suspense>
  );
}
