import { ConsoleShell } from "../../../components/shell/ConsoleShell";
import { TenantDetailView } from "../../../components/tenants/TenantDetailView";

interface TenantPageProps {
  params: Promise<{ id: string }>;
}

export default async function TenantDetailPage({ params }: TenantPageProps) {
  const { id } = await params;
  return (
    <ConsoleShell>
      <TenantDetailView orgID={id} />
    </ConsoleShell>
  );
}
