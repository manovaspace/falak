"use client";

import CatalogPage from "../../../components/CatalogPage";
import { useStore } from "../../../lib/store";

export default function CatalogRoute() {
  const { store, update } = useStore();
  return <CatalogPage store={store} update={update} />;
}
