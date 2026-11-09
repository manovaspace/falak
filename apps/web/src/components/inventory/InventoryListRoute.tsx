"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useCallback, useMemo } from "react";
import {
  type InventoryListState,
  type InventoryTab,
  parseInventoryListState,
  serializeInventoryListState,
} from "../../lib/inventory-list";
import { useStore } from "../../lib/store";
import InventoryPage from "../InventoryPage";
import { ListPageSkeleton } from "../loading/Skeletons";

function InventoryRouteContent({ tab }: { tab: InventoryTab }) {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { store, saveCatalogEntry, setCatalogEntryActive } = useStore();
  const paramsString = searchParams.toString();
  const list = useMemo(
    () => parseInventoryListState(paramsString),
    [paramsString],
  );

  // Replace, never push: typing a search or stepping a page must not add one
  // history entry per keystroke/page for the back button to replay.
  const writeList = useCallback(
    (next: InventoryListState) => {
      const qs = serializeInventoryListState(next);
      router.replace(`/inventory/${tab}${qs ? `?${qs}` : ""}`, {
        scroll: false,
      });
    },
    [router, tab],
  );

  // Items and locations are separate routes; a tab switch starts from a clean URL.
  const openTab = useCallback(
    (next: InventoryTab) => {
      router.push(`/inventory/${next}`, { scroll: false });
    },
    [router],
  );

  return (
    <InventoryPage
      store={store}
      catalog={{ save: saveCatalogEntry, setActive: setCatalogEntryActive }}
      list={list}
      onListChange={writeList}
      tab={tab}
      onTabChange={openTab}
    />
  );
}

export default function InventoryListRoute({ tab }: { tab: InventoryTab }) {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <InventoryRouteContent tab={tab} />
    </Suspense>
  );
}
