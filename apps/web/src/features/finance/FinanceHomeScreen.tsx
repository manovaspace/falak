"use client";

import AttentionStrip from "../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import { financeAttention } from "../../lib/attention";
import finance from "../../modules/finance/manifest";
import { useCan } from "../../shared/capabilities";
import { useUnpaidExpenseCount } from "./api/expenses";

export default function FinanceHomeScreen() {
  const can = useCan();
  const canReadExpenses = can("finance.entries.read");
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
