import { ConsoleShell } from "../../../components/shell/ConsoleShell";
import { UserDetail } from "../../../components/users/UserDetail";

interface UserPageProps {
  params: Promise<{ id: string }>;
}

export default async function UserDetailPage({ params }: UserPageProps) {
  const { id } = await params;
  return (
    <ConsoleShell>
      <UserDetail userID={id} />
    </ConsoleShell>
  );
}
