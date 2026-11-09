"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ReceiptsPage from "../../../../components/ReceiptsPage";
import { useCurrentUser } from "../../../../lib/auth";
import { useReceiptActions } from "../../../../lib/data/receipts";
import { useOperations } from "../../../../lib/operations-context";

function ReceiptsRouteContent() {
  // Only the receipt writes are needed here; reading them directly avoids
  // subscribing this route to the whole inventory store.
  const { recordPayment, voidPayment } = useReceiptActions();
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <ReceiptsPage
      onOpenReceiptWizard={() => openAction("receipt")}
      recordPayment={recordPayment}
      voidPayment={voidPayment}
    />
  );
}

export default function ReceiptsRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <ReceiptsRouteContent />
    </Suspense>
  );
}
