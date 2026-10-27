"use client";

import { useRouter, useSearchParams } from "next/navigation";
import { Suspense, useEffect, useMemo, useState } from "react";
import ActivityPage from "../../../components/ActivityPage";
import {
  type ActivityQuery,
  dropUnknownItemIds,
  parseActivityQuery,
  serializeActivityQuery,
} from "../../../lib/activity-filter-url";
import { type User, useStore } from "../../../lib/store";

const FILTER_PARAM_KEYS = ["type", "cat", "items", "user", "from", "to"];

function ActivityRouteContent() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { store } = useStore();
  const paramsString = searchParams.toString();
  const { filter, dateRange } = useMemo<ActivityQuery>(() => {
    const parsed = parseActivityQuery(new URLSearchParams(paramsString));
    return {
      filter: {
        ...parsed.filter,
        itemIds: dropUnknownItemIds(parsed.filter.itemIds, store.items),
      },
      dateRange: parsed.dateRange,
    };
  }, [paramsString, store.items]);
  const [user, setUser] = useState<User | null>(null);

  useEffect(() => {
    try {
      const saved = localStorage.getItem("fryto-session");
      if (saved) {
        const found = store.users.find((u) => u.id === saved);
        if (found) setUser(found);
      }
    } catch {}
  }, [store.users]);

  const activeUser = user ?? store.users[0];
  if (!activeUser) return null;

  const currentQuery = serializeActivityQuery({ filter, dateRange });
  const itemsPickerHref = `/activity/items${currentQuery ? `?${currentQuery}` : ""}`;

  const writeQuery = (next: ActivityQuery) => {
    const params = new URLSearchParams(paramsString);
    for (const key of FILTER_PARAM_KEYS) params.delete(key);
    const merged = new URLSearchParams(serializeActivityQuery(next));
    for (const [key, value] of merged) params.set(key, value);
    const qs = params.toString();
    router.replace(`/activity${qs ? `?${qs}` : ""}`, { scroll: false });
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
      onOpenTransaction={(id) => router.push(`/activity?transaction=${id}`)}
      user={activeUser}
    />
  );
}

export default function ActivityRoute() {
  return (
    <Suspense fallback={null}>
      <ActivityRouteContent />
    </Suspense>
  );
}
