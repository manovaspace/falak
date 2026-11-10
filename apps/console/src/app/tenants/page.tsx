import { ConsoleShell } from "../../components/shell/ConsoleShell";
import { TenantDirectory } from "../../components/tenants/TenantDirectory";

export default function TenantsPage() {
  return (
    <ConsoleShell>
      <TenantDirectory />
    </ConsoleShell>
  );
}
