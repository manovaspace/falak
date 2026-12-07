"use client";

import { Button } from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { InlineLoadError } from "../../components/InlineLoadError";
import { useCurrentUser, usePermissions } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import { useTransactionOperatorName } from "./api/activity-lookups";
import { useLedgerPage } from "./api/ledger";
import { TransactionPage } from "./TransactionPage";
import { useInventoryStore } from "./use-inventory-store";

// A transaction is one batch of rows; the API returns at most 100 per page.
const TRANSACTION_ROWS_LIMIT = 100;

export default function TransactionRouteScreen({ id }: { id: string }) {
  const router = useRouter();
  const { store } = useInventoryStore();
  const activeUser = useCurrentUser();
  const permissions = usePermissions();
  const { t } = useI18n();
  const ledger = useLedgerPage(
    { transaction_id: id },
    TRANSACTION_ROWS_LIMIT,
    Boolean(activeUser),
  );
  // Same ledger query as above (shared cache), read for the operator's name.
  const operatorName = useTransactionOperatorName(
    id,
    TRANSACTION_ROWS_LIMIT,
    Boolean(activeUser),
  );
  if (!activeUser || ledger.isLoading) return null;

  if (ledger.isError) {
    return (
      <div className="pt-12 pb-8 max-[35rem]:pt-8 space-y-3">
        <InlineLoadError
          message={t("historyLoadFailed")}
          onRetry={ledger.retry}
        />
        <Button
          variant="secondary"
          onClick={() => router.replace("/inventory/history")}
        >
          {t("back")}
        </Button>
      </div>
    );
  }

  const transaction = ledger.transactions.find((entry) => entry.id === id);
  // Holders of movements.read.all can view others' transactions; otherwise only own.
  const visible =
    transaction &&
    (permissions.has("movements.read.all") ||
      transaction.userId === activeUser.id);

  if (!visible) {
    return (
      <div className="pt-12 pb-8 max-[35rem]:pt-8 space-y-3">
        <p role="alert" className="font-medium text-destructive">
          {t("transactionNotFound")}
        </p>
        <Button
          variant="secondary"
          onClick={() => router.replace("/inventory/history")}
        >
          {t("back")}
        </Button>
      </div>
    );
  }

  return (
    <TransactionPage
      store={store}
      transaction={transaction}
      operatorName={operatorName}
      hasHiddenLines={ledger.hasHiddenLines}
      onBack={() => router.back()}
    />
  );
}
