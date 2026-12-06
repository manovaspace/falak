"use client";

import { useCurrentUser } from "../../../lib/auth";
import { useOperations } from "../../../lib/operations-context";
import { useExpenseActions } from "../api/expenses";
import ExpensesPage from "./ExpensesPage";

export function ExpensesRouteContent() {
  // Only the expense writes are needed here; reading them directly avoids
  // subscribing this route to the whole inventory store.
  const { recordPayment, voidPayment } = useExpenseActions();
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <ExpensesPage
      onOpenExpenseWizard={() => openAction("expense")}
      recordPayment={recordPayment}
      voidPayment={voidPayment}
    />
  );
}
