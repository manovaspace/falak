import { AuditTimeline } from "../../components/audit/AuditTimeline";
import { ConsoleShell } from "../../components/shell/ConsoleShell";

export default function AuditPage() {
  return (
    <ConsoleShell>
      <AuditTimeline />
    </ConsoleShell>
  );
}
