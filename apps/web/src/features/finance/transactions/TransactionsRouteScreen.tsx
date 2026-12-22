"use client";

import { useCurrentUser } from "../../../lib/auth";
import { useOperations } from "../../../lib/operations-context";
import { useTransactionActions } from "../api/transactions";
import TransactionsPage from "./TransactionsPage";

export function TransactionsRouteContent() {
  // Only the transaction writes are needed here; reading them directly avoids
  // subscribing this route to the whole inventory store.
  const { recordPayment, voidPayment } = useTransactionActions();
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <TransactionsPage
      onOpenTransactionWizard={() => openAction("transaction")}
      recordPayment={recordPayment}
      voidPayment={voidPayment}
    />
  );
}
