"use client";

import { Tabs, TabsContent, TabsList, TabsTrigger } from "@manovaspace/ui";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useCallback, useState } from "react";
import { NotAllowed } from "../../../components/NotAllowed";
import { useI18n } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { useSiteOptions } from "../../org";
import { usePartyBalances } from "../api/party-balances";
import {
  triggerBlobDownload,
  useCashReport,
  useProfitAndLossReport,
  useReferenceUnits,
  useTotalsReport,
} from "./api/reports";
import { CashReportTab } from "./CashReportTab";
import {
  availableReportUnits,
  buildReportsSearch,
  type ReportsUrlState,
  type ReportTab,
  reportsStateFromSearch,
} from "./model/report-query";
import { PartyBalancesTab } from "./PartyBalancesTab";
import { ProfitAndLossTab } from "./ProfitAndLossTab";
import { ReportsToolbar } from "./ReportsToolbar";
import { TotalsReportTab } from "./TotalsReportTab";

export function FinanceReportsPage() {
  const can = useCan();
  if (!can("reports.read")) {
    return <NotAllowed />;
  }
  return <FinanceReportsContent />;
}

function FinanceReportsContent() {
  const { t } = useI18n();
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const state = reportsStateFromSearch(searchParams.toString());
  const [exporting, setExporting] = useState(false);

  const updateState = useCallback(
    (patch: Partial<ReportsUrlState>) => {
      const next: ReportsUrlState = { ...state, ...patch };
      const qs = buildReportsSearch(next).toString();
      router.replace(qs ? `${pathname}?${qs}` : pathname, { scroll: false });
    },
    [state, pathname, router],
  );

  const can = useCan();
  const { sites } = useSiteOptions(can("structure.sites.read"));
  const unitsQuery = useReferenceUnits(true);
  const units = availableReportUnits(unitsQuery.data?.items ?? []);

  const pnlQuery = useProfitAndLossReport(
    {
      from: state.from || undefined,
      to: state.to || undefined,
      site_id: state.siteId || undefined,
      unit: state.unit,
    },
    state.tab === "pnl",
  );
  const cashQuery = useCashReport(
    {
      at: state.at || undefined,
      site_id: state.siteId || undefined,
    },
    state.tab === "cash",
  );
  const totalsQuery = useTotalsReport(
    {
      group_by: state.groupBy,
      from: state.from || undefined,
      to: state.to || undefined,
      site_id: state.siteId || undefined,
      unit: state.unit,
    },
    state.tab === "totals",
  );
  const partyBalancesQuery = usePartyBalances(state.tab === "party-balances");

  const exportCsv = async () => {
    setExporting(true);
    try {
      if (state.tab === "pnl") {
        const blob = await opsApi.exportProfitAndLossReportCsv({
          from: state.from || undefined,
          to: state.to || undefined,
          site_id: state.siteId || undefined,
          unit: state.unit,
        });
        triggerBlobDownload(blob, "profit-and-loss.csv");
      } else if (state.tab === "cash") {
        const blob = await opsApi.exportCashReportCsv({
          at: state.at || undefined,
          site_id: state.siteId || undefined,
        });
        triggerBlobDownload(blob, "cash-report.csv");
      } else {
        const blob = await opsApi.exportTotalsReportCsv({
          group_by: state.groupBy,
          from: state.from || undefined,
          to: state.to || undefined,
          site_id: state.siteId || undefined,
          unit: state.unit,
        });
        triggerBlobDownload(blob, "totals-report.csv");
      }
    } finally {
      setExporting(false);
    }
  };

  return (
    <div className="mx-auto max-w-7xl space-y-4">
      <Tabs
        value={state.tab}
        onValueChange={(next) => updateState({ tab: next as ReportTab })}
      >
        <TabsList>
          <TabsTrigger value="pnl">{t("reportsTabPnl")}</TabsTrigger>
          <TabsTrigger value="cash">{t("reportsTabCash")}</TabsTrigger>
          <TabsTrigger value="totals">{t("reportsTabTotals")}</TabsTrigger>
          <TabsTrigger value="party-balances">
            {t("reportsTabPartyBalances")}
          </TabsTrigger>
        </TabsList>

        <div className="mt-4 space-y-4">
          {state.tab !== "party-balances" && (
            <ReportsToolbar
              state={state}
              units={units}
              sites={sites}
              exporting={exporting}
              onUpdate={updateState}
              onExportCsv={() => void exportCsv()}
            />
          )}

          <TabsContent value="pnl">
            <ProfitAndLossTab
              report={pnlQuery.data}
              unit={state.unit}
              isLoading={pnlQuery.isLoading}
              isError={pnlQuery.isError}
              onRetry={() => void pnlQuery.refetch()}
              onClearFilters={() =>
                updateState({ from: "", to: "", siteId: "" })
              }
            />
          </TabsContent>

          <TabsContent value="cash">
            <CashReportTab
              report={cashQuery.data}
              isLoading={cashQuery.isLoading}
              isError={cashQuery.isError}
              onRetry={() => void cashQuery.refetch()}
            />
          </TabsContent>

          <TabsContent value="totals">
            <TotalsReportTab
              report={totalsQuery.data}
              unit={state.unit}
              isLoading={totalsQuery.isLoading}
              isError={totalsQuery.isError}
              onRetry={() => void totalsQuery.refetch()}
              onClearFilters={() =>
                updateState({ from: "", to: "", siteId: "" })
              }
            />
          </TabsContent>

          <TabsContent value="party-balances">
            <PartyBalancesTab
              items={partyBalancesQuery.data?.items}
              isLoading={partyBalancesQuery.isLoading}
              isError={partyBalancesQuery.isError}
              onRetry={() => void partyBalancesQuery.refetch()}
            />
          </TabsContent>
        </div>
      </Tabs>
    </div>
  );
}

export default FinanceReportsPage;
