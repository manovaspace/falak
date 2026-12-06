"use client";

import { notFound } from "next/navigation";
import { Suspense, use } from "react";
import { ListPageSkeleton } from "../../../../../components/loading/Skeletons";
import CatalogPage, {
  CATALOG_KINDS,
} from "../../../../../features/inventory/CatalogPage";
import { type CatalogKind, useStore } from "../../../../../lib/store";

export default function CatalogKindRoute({
  params,
}: {
  params: Promise<{ kind: string }>;
}) {
  const { kind } = use(params);
  const { store, saveCatalogEntry, setCatalogEntryActive } = useStore();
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
