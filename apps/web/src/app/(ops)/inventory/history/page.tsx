"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useMemo } from "react";
import ActivityPage from "../../../../components/ActivityPage";
import { ListPageSkeleton } from "../../../../components/loading/Skeletons";
import {
  ACTIVITY_QUERY_KEYS,
  type ActivityQuery,
  parseActivityQuery,
  serializeActivityQuery,
} from "../../../../lib/activity-filter-url";
import { useCurrentUser } from "../../../../lib/auth";
import { transactionHref } from "../../../../lib/operations";
import { useStore } from "../../../../lib/store";

function ActivityRouteContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { store } = useStore();
  const paramsString = searchParams.toString();
  // Item ids are checked by the server (the filter chip shows a dash for one
  // that does not resolve), so the URL is parsed as written.
  const { filter, dateRange } = useMemo<ActivityQuery>(
    () => parseActivityQuery(new URLSearchParams(paramsString)),
    [paramsString],
  );
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  const currentQuery = serializeActivityQuery({ filter, dateRange });
  const itemsPickerHref = `/inventory/history/items${currentQuery ? `?${currentQuery}` : ""}`;

  const writeQuery = (next: ActivityQuery) => {
    const params = new URLSearchParams(paramsString);
    for (const key of ACTIVITY_QUERY_KEYS) params.delete(key);
    const merged = new URLSearchParams(serializeActivityQuery(next));
    for (const [key, value] of merged) params.set(key, value);
    const qs = params.toString();
    router.replace(`/inventory/history${qs ? `?${qs}` : ""}`, {
      scroll: false,
    });
  };

  return (
    <ActivityPage
      store={store}
      filter={filter}
      onFilterChange={(next) => writeQuery({ filter: next, dateRange })}
      dateRange={dateRange}
      onDateRangeChange={(next) => writeQuery({ filter, dateRange: next })}
      itemsPickerHref={itemsPickerHref}
      onBack={() => router.back()}
      onOpenTransaction={(id) => router.push(transactionHref(id))}
      user={activeUser}
    />
  );
}

export default function ActivityRoute() {
  return (
    <Suspense fallback={<ListPageSkeleton rows={8} />}>
      <ActivityRouteContent />
    </Suspense>
  );
}
