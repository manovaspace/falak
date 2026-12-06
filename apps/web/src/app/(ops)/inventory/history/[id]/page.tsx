import TransactionRouteScreen from "../../../../../features/inventory/TransactionRouteScreen";

export default async function TransactionRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <TransactionRouteScreen id={id} />;
}
