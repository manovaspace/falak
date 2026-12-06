"use client";

import AttentionStrip from "../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import { financeAttention } from "../../lib/attention";
import { usePermissions } from "../../lib/auth";
import finance from "../../modules/finance/manifest";
import { useUnpaidExpenseCount } from "./api/expenses";

export default function FinanceHomeScreen() {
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
