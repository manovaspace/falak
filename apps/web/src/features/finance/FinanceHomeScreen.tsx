"use client";

import AttentionStrip from "../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import finance from "../../modules/finance/manifest";
import { useAttention } from "../attention";
import { ChequeRemindersStrip } from "./cheques/calendar/ChequeRemindersStrip";

export default function FinanceHomeScreen() {
  const attention = useAttention("finance");

  return (
    <ModuleHome>
      <AttentionStrip
        entries={attention.entries}
        loadFailed={attention.loadFailed}
        onRetry={attention.retry}
      />
      <ChequeRemindersStrip />
      <ModuleHomeGrid manifest={finance} />
    </ModuleHome>
  );
}
