"use client";

import { MovementForm } from "@/components/movements/movement-form";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

export default function TransferPage() {
  const { ready } = useOps();
  return (
    <AppShell title="Transfer">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      ) : (
        <MovementForm type="transfer" />
      )}
    </AppShell>
  );
}
