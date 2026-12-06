import type { ReactNode } from "react";
import CatalogTabs from "../../../../features/inventory/CatalogTabs";

export default function CatalogLayout({ children }: { children: ReactNode }) {
  return <CatalogTabs>{children}</CatalogTabs>;
}
