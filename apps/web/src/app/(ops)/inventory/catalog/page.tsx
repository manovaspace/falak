import { redirect } from "next/navigation";

// "Catalog" is a menu group, not a page; send stale links to the first section.
export default function CatalogIndex() {
  redirect("/inventory/catalog/items");
}
