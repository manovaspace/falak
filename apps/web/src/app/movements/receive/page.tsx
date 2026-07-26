"use client";

import { MovementForm } from "@/components/movements/movement-form";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

export default function ReceivePage() {
  const { ready } = useOps();
  return (
    <AppShell title="Receive">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      ) : (
        <MovementForm type="receive" />
      )}
    </AppShell>
  );
}
