"use client";

import { useOps } from "@/components/ops/ops-provider";

export default function HomePage() {
  const { state, ready } = useOps();

  return (
    <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col px-4 py-8">
      <header className="space-y-2">
        <p
          className="text-sm font-semibold tracking-wide uppercase"
          style={{ color: "var(--fryto-anabi)" }}
        >
          Fryto
        </p>
        <h1
          className="text-3xl font-bold tracking-tight"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          Fryto Ops
        </h1>
        <p className="text-base" style={{ color: "var(--fryto-steel)" }}>
          Phone-first inventory ledger.
        </p>
      </header>

      <section className="mt-8 space-y-2" aria-live="polite">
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
    </main>
  );
}
