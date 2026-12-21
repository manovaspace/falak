import { FinanceAccountSheetRoute } from "../../../../../../features/finance/FinanceAccountSheetRoute";

export default async function FinanceAccountSheetInterceptRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = await params;
  return <FinanceAccountSheetRoute id={id} mode="sheet" />;
}
