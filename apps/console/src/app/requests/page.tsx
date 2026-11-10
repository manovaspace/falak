import { RequestsInbox } from "../../components/requests/RequestsInbox";
import { ConsoleShell } from "../../components/shell/ConsoleShell";

export default function RequestsPage() {
  return (
    <ConsoleShell>
      <RequestsInbox />
    </ConsoleShell>
  );
}
