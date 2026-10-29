"use client";

import ReceiptsPage from "../../../components/ReceiptsPage";
import { useCurrentUser } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { useOperations } from "../../../lib/operations-context";
import { useStore } from "../../../lib/store";

export default function ReceiptsRoute() {
  const { store, receiptsStatus, recordPayment, voidPayment } = useStore();
  const { openAction } = useOperations();
  const { t } = useI18n();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;
  // The API grants receipts to admins only; other roles get no data, not a failed request.
  if (receiptsStatus === "disabled") {
    return <p className="page text-muted-foreground">{t("noAccess")}</p>;
  }

  return (
    <ReceiptsPage
      store={store}
      status={receiptsStatus}
      onOpenReceiptWizard={() => openAction("receipt")}
      recordPayment={recordPayment}
      voidPayment={voidPayment}
      user={activeUser}
    />
  );
}
