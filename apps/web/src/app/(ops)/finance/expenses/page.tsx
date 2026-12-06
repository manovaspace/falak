"use client";

import { Suspense } from "react";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import ExpensesPage from "../../../../features/finance/expenses/ExpensesPage";
import { useCurrentUser } from "../../../../lib/auth";
import { useExpenseActions } from "../../../../lib/data/expenses";
import { useOperations } from "../../../../lib/operations-context";

function ExpensesRouteContent() {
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

export default function ExpensesRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <ExpensesRouteContent />
    </Suspense>
  );
}
