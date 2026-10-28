"use client";

import { useRouter } from "next/navigation";
import { use } from "react";
import { TransactionPage } from "../../../../components/TransactionPage";
import { Button } from "../../../../components/ui";
import { useCurrentUser } from "../../../../lib/auth";
import { useI18n } from "../../../../lib/i18n";
import { useStore } from "../../../../lib/store";

export default function TransactionRoute({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { store } = useStore();
  const activeUser = useCurrentUser();
  const { t } = useI18n();
  if (!activeUser) return null;

  const transaction = store.transactions.find((entry) => entry.id === id);
  // Staff only see their own movements in History; the API enforces this too.
  const visible =
    transaction &&
    (activeUser.role !== "staff" || transaction.userId === activeUser.id);

  if (!visible) {
    return (
      <div className="page space-y-3">
        <p role="alert" className="font-medium text-destructive">
          {t("transactionNotFound")}
        </p>
        <Button variant="secondary" onClick={() => router.replace("/activity")}>
          {t("back")}
        </Button>
      </div>
    );
  }

  return (
    <TransactionPage
      store={store}
      transaction={transaction}
      onBack={() => router.back()}
    />
  );
}
