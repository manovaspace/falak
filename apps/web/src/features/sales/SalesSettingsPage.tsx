"use client";

import { Alert, AlertDescription, Skeleton } from "@manovaspace/ui";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useSearchParams } from "next/navigation";
import { useEffect, useState } from "react";
import { SKELETON_DELAY_MS } from "../../components/loading/min-skeleton";
import { useI18n } from "../../lib/i18n";
import { useShellTitle } from "../../lib/shell-title";
import { useCan } from "../../shared/capabilities";
import {
  useSalesPaymentMethods,
  useSalesSites,
  useSiteMappings,
} from "./api/day-closes";
import { useAllSalesChannels, useMoneyAccountOptions } from "./api/settings";
import SalesChannelsCard from "./settings/SalesChannelsCard";
import SalesMappingsCard from "./settings/SalesMappingsCard";

/** Sales settings: sales channels and per-site payment method account mappings. */
export default function SalesSettingsPage() {
  const { t } = useI18n();
  useShellTitle(t("salesSettingsTitle"));
  const can = useCan();
  const searchParams = useSearchParams();

  const canRead = can("sales.channels.read") || can("sales.day_close.read");
  const canManageChannels = can("sales.channels.manage");
  const canEditMappings =
    can("sales.channels.manage") || can("sales.day_close.finalize");

  const sitesQuery = useSalesSites(canRead);
  const sites = sitesQuery.data ?? [];
  const requestedSite = searchParams.get("site") ?? "";
  const [siteId, setSiteId] = useState(requestedSite);

  useEffect(() => {
    if (!siteId && sites.length > 0) {
      const match = sites.find((s) => s.id === requestedSite);
      setSiteId(match?.id ?? sites[0]?.id ?? "");
    }
  }, [siteId, sites, requestedSite]);

  const channelsQuery = useAllSalesChannels(canRead);
  const methodsQuery = useSalesPaymentMethods(canRead);
  const accountsQuery = useMoneyAccountOptions(
    canRead && (can("finance.accounts.read") || canEditMappings),
  );
  const mappingsQuery = useSiteMappings(siteId, canRead);

  const loading =
    sitesQuery.isPending || channelsQuery.isPending || methodsQuery.isPending;
  const showSkeleton = useDelayedLoading(loading, SKELETON_DELAY_MS);

  return (
    <div className="mx-auto flex w-full max-w-6xl flex-col gap-6 p-4 md:p-6">
      {!canManageChannels && !canEditMappings && (
        <Alert>
          <AlertDescription>{t("salesSettingsReadOnly")}</AlertDescription>
        </Alert>
      )}
      {loading && showSkeleton && (
        <div className="flex flex-col gap-4" aria-busy="true">
          <div className="flex h-48 w-full overflow-hidden rounded-xl">
            <Skeleton className="w-full" />
          </div>
          <div className="flex h-64 w-full overflow-hidden rounded-xl">
            <Skeleton className="w-full" />
          </div>
        </div>
      )}
      {!loading && (
        <>
          <SalesChannelsCard
            channels={channelsQuery.data ?? []}
            canManage={canManageChannels}
          />
          <SalesMappingsCard
            sites={sites}
            siteId={siteId}
            onSelectSite={setSiteId}
            channels={channelsQuery.data ?? []}
            paymentMethods={methodsQuery.data ?? []}
            moneyAccounts={accountsQuery.data ?? []}
            mappings={mappingsQuery.data ?? []}
            canEdit={canEditMappings}
          />
        </>
      )}
    </div>
  );
}
