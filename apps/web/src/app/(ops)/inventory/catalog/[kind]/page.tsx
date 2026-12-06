"use client";

import { notFound } from "next/navigation";
import { Suspense, use } from "react";
import { ListPageSkeleton } from "../../../../../components/loading/Skeletons";
import CatalogPage, {
  CATALOG_KINDS,
} from "../../../../../features/inventory/CatalogPage";
import { useInventoryStore } from "../../../../../features/inventory/use-inventory-store";
import type { CatalogKind } from "../../../../../lib/store";

export default function CatalogKindRoute({
  params,
}: {
  params: Promise<{ kind: string }>;
}) {
  const { kind } = use(params);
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
