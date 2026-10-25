"use client";

import { useState } from "react";
import InventoryPage from "../../../components/InventoryPage";
import { type InventoryFilter, useStore } from "../../../lib/store";

export default function InventoryRoute() {
  const { store, update } = useStore();
  const [filter, setFilter] = useState<InventoryFilter>("all");

  return (
    <InventoryPage
      store={store}
      update={update}
      filter={filter}
      onFilterChange={setFilter}
    />
  );
}
