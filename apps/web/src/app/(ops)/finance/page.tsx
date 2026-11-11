"use client";

import ModuleHomeGrid from "../../../components/ModuleHomeGrid";
import finance from "../../../modules/finance/manifest";

export default function FinanceOverviewRoute() {
  return (
    <div className="mx-auto max-w-5xl">
      <ModuleHomeGrid manifest={finance} />
    </div>
  );
}
