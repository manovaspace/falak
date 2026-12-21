"use client";

import { useRouter } from "next/navigation";
import { useCallback } from "react";
import { useCan } from "../../shared/capabilities";
import { useSiteOptions } from "../org";
import { usePartyOptions } from "./api/parties";
import { FinanceAccountDetailSheet } from "./FinanceAccountDetailSheet";

/**
 * Route wrapper for one money account detail sheet:
 * - `mode="sheet"`: rendered by `@sheet/(.)[id]/page.tsx` over the mounted
 *   accounts list; closing pops history with `router.back()`.
 * - `mode="standalone"`: rendered by `[id]/page.tsx` on cold loads/new tabs;
 *   loads only the single account + reconciliation history without fetching
 *   the full accounts list, and closes back to `/finance/accounts`.
 */
export function FinanceAccountSheetRoute({
  id,
  mode,
}: {
  id: string;
  mode: "sheet" | "standalone";
}) {
  const router = useRouter();
  const can = useCan();
  const canReadSites = can("structure.sites.read");
  const canReadParties = can("parties.read");
  const { sites } = useSiteOptions(canReadSites);
  const { parties } = usePartyOptions({
    includeInactive: true,
    enabled: canReadParties,
  });

  const handleClose = useCallback(() => {
    if (mode === "sheet") {
      router.back();
    } else {
      router.push("/finance/accounts");
    }
  }, [mode, router]);

  const handleMissing = useCallback(() => {
    router.replace("/finance/accounts");
  }, [router]);

  return (
    <FinanceAccountDetailSheet
      accountId={id}
      row={undefined}
      sites={sites}
      parties={parties}
      canReadSites={canReadSites}
      canReadParties={canReadParties}
      onClose={handleClose}
      onMissing={handleMissing}
    />
  );
}
