"use client";

import AttentionStrip from "../../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../../components/ModuleHomeGrid";
import { useUnpaidExpenseCount } from "../../../features/finance/api/expenses";
import { financeAttention } from "../../../lib/attention";
import { usePermissions } from "../../../lib/auth";
import finance from "../../../modules/finance/manifest";

export default function FinanceOverviewRoute() {
  const permissions = usePermissions();
  const canReadExpenses = permissions.has("finance.entries.read");
  const unpaid = useUnpaidExpenseCount(canReadExpenses);

  return (
    <ModuleHome>
      <ModuleHomeGrid manifest={finance} />
      <AttentionStrip
        entries={financeAttention({ permitted: canReadExpenses, unpaid })}
      />
    </ModuleHome>
  );
}
