"use client";

import ReceiptsPage from "../../../components/ReceiptsPage";
import { useCurrentUser } from "../../../lib/auth";
import { useOperations } from "../../../lib/operations-context";
import { useStore } from "../../../lib/store";

export default function ReceiptsRoute() {
  const { store, update } = useStore();
  const { openAction } = useOperations();
  const activeUser = useCurrentUser();
  if (!activeUser) return null;

  return (
    <ReceiptsPage
      store={store}
      update={update}
      onOpenReceiptWizard={() => openAction("receipt")}
      user={activeUser}
    />
  );
}
