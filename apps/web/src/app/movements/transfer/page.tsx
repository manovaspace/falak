"use client";

import { useT } from "@/components/i18n/locale-provider";
import { MovementForm } from "@/components/movements/movement-form";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

export default function TransferPage() {
  const { ready } = useOps();
  const t = useT();
  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : (
        <MovementForm type="transfer" />
      )}
    </AppShell>
  );
}
