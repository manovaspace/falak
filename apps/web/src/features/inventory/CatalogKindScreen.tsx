"use client";

import { notFound } from "next/navigation";
import { Suspense } from "react";
import { ListPageSkeleton } from "../../components/loading/Skeletons";
import type { CatalogKind } from "../../lib/store";
import CatalogPage, { CATALOG_KINDS } from "./CatalogPage";
import { useInventoryStore } from "./use-inventory-store";

export default function CatalogKindScreen({ kind }: { kind: string }) {
  const { store, saveCatalogEntry, setCatalogEntryActive } =
    useInventoryStore();
  if (!CATALOG_KINDS.includes(kind as CatalogKind)) notFound();
  return (
    <Suspense fallback={<ListPageSkeleton />}>
      <CatalogPage
        kind={kind as CatalogKind}
        store={store}
        actions={{ save: saveCatalogEntry, setActive: setCatalogEntryActive }}
      />
    </Suspense>
  );
}
