"use client";

import AttentionStrip from "../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import finance from "../../modules/finance/manifest";
import { useAttention } from "../attention";

export default function FinanceHomeScreen() {
  const attention = useAttention("finance");

  return (
    <ModuleHome>
      <AttentionStrip
        entries={attention.entries}
        loadFailed={attention.loadFailed}
        onRetry={attention.retry}
      />
      <ModuleHomeGrid manifest={finance} />
    </ModuleHome>
  );
}
