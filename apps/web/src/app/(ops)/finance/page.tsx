"use client";

import ModuleHomeGrid, { ModuleHome } from "../../../components/ModuleHomeGrid";
import finance from "../../../modules/finance/manifest";

export default function FinanceOverviewRoute() {
  return (
    <ModuleHome>
      <ModuleHomeGrid manifest={finance} />
    </ModuleHome>
  );
}
