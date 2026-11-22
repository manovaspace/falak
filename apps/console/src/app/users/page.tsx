import { ConsoleShell } from "../../components/shell/ConsoleShell";
import { UserDirectory } from "../../components/users/UserDirectory";

export default function UsersPage() {
  return (
    <ConsoleShell>
      <UserDirectory />
    </ConsoleShell>
  );
}
