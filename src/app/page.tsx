"use client";

import Link from "next/link";

import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

export default function HomePage() {
  const { state, ready } = useOps();

  return (
    <AppShell title="Home">
      <p className="text-base" style={{ color: "var(--fryto-steel)" }}>
        Phone-first inventory ledger.
      </p>

      <section className="space-y-2" aria-live="polite">
        <h2
          className="text-lg font-semibold"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          Seed status
        </h2>
        {!ready ? (
          <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
        ) : (
          <ul
            className="space-y-1 text-base"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            <li>Items: {state.items.length}</li>
            <li>Locations: {state.locations.length}</li>
            <li>Movements: {state.movements.length}</li>
            {state.meta.seededAt ? (
              <li className="text-sm" style={{ color: "var(--fryto-steel)" }}>
                Seeded at {new Date(state.meta.seededAt).toLocaleString()}
              </li>
            ) : null}
          </ul>
        )}
      </section>

      <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
        <Link
          href="/catalog"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          Open catalog
        </Link>
      </p>
    </AppShell>
  );
}
