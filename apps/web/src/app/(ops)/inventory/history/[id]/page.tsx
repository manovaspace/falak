"use client";

import { Button } from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { use } from "react";
import { InlineLoadError } from "../../../../../components/InlineLoadError";
import { useTransactionOperatorName } from "../../../../../features/inventory/api/activity-lookups";
import { useLedgerPage } from "../../../../../features/inventory/api/ledger";
import { TransactionPage } from "../../../../../features/inventory/TransactionPage";
import { useInventoryStore } from "../../../../../features/inventory/use-inventory-store";
import { useCurrentUser } from "../../../../../lib/auth";
import { useI18n } from "../../../../../lib/i18n";

// A transaction is one batch of rows; the API returns at most 100 per page.
const TRANSACTION_ROWS_LIMIT = 100;

export default function TransactionRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { store } = useInventoryStore();
  const activeUser = useCurrentUser();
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
      <div className="page space-y-3">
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
  // Staff only see their own movements in History; the API enforces this too.
  const visible =
    transaction &&
    (activeUser.role !== "staff" || transaction.userId === activeUser.id);

  if (!visible) {
    return (
      <div className="page space-y-3">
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
      onBack={() => router.back()}
    />
  );
}
