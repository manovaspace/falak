"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useCallback, useMemo } from "react";
import InventoryPage from "../../../components/InventoryPage";
import { ListPageSkeleton } from "../../../components/loading/Skeletons";
import {
  type InventoryListState,
  parseInventoryListState,
  serializeInventoryListState,
} from "../../../lib/inventory-list";
import { useStore } from "../../../lib/store";

function InventoryRouteContent() {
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
      router.replace(`/inventory${qs ? `?${qs}` : ""}`, { scroll: false });
    },
    [router],
  );

  return (
    <InventoryPage
      store={store}
      catalog={{ save: saveCatalogEntry, setActive: setCatalogEntryActive }}
      list={list}
      onListChange={writeList}
    />
  );
}

export default function InventoryRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <InventoryRouteContent />
    </Suspense>
  );
}
