import CatalogKindScreen from "../../../../../features/inventory/CatalogKindScreen";

export default async function CatalogKindRoute({
  params,
}: {
  params: Promise<{ kind: string }>;
}) {
  const { kind } = await params;
  return <CatalogKindScreen kind={kind} />;
}
