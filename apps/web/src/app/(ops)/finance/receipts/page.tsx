"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ReceiptsPage from "../../../../components/ReceiptsPage";
import { useCurrentUser, usePermissions } from "../../../../lib/auth";
import { useReceiptActions } from "../../../../lib/data/receipts";
import { useI18n } from "../../../../lib/i18n";
import { useOperations } from "../../../../lib/operations-context";

function ReceiptsRouteContent() {
  // Only the receipt writes are needed here; reading them directly avoids
  // subscribing this route to the whole inventory store.
  const { recordPayment, voidPayment } = useReceiptActions();
  const { openAction } = useOperations();
  const { t } = useI18n();
  const activeUser = useCurrentUser();
  const permissions = usePermissions();
  if (!activeUser) return null;
  // The API grants receipts to admins only; other roles get no data, not a failed request.
  if (!permissions.has("receipts.read")) {
    return <p className="page text-muted-foreground">{t("noAccess")}</p>;
  }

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
