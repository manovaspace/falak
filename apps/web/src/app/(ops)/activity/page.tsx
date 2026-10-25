"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import ActivityPage from "../../../components/ActivityPage";
import type { DateRange } from "../../../lib/date-filter";
import {
  type ActivityFilter,
  defaultActivityFilter,
  type User,
  useStore,
} from "../../../lib/store";

export default function ActivityRoute() {
  const router = useRouter();
  const { store } = useStore();
  const [filter, setFilter] = useState<ActivityFilter>(defaultActivityFilter);
  const [dateRange, setDateRange] = useState<DateRange>({
    from: "",
    to: undefined,
  });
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

  return (
    <ActivityPage
      store={store}
      filter={filter}
      onFilterChange={setFilter}
      dateRange={dateRange}
      onDateRangeChange={setDateRange}
      onBack={() => router.back()}
      onNavigateReports={() => router.push("/reports")}
      onOpenTransaction={(id) => router.push(`/activity?transaction=${id}`)}
      user={activeUser}
    />
  );
}
