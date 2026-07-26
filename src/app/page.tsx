"use client";

import Link from "next/link";

import { useAuth } from "@/components/auth/auth-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

export default function HomePage() {
  const { state, ready } = useOps();
  const { session, canManageCatalog } = useAuth();

  const staffLinks = [
    { href: "/movements/receive", label: "Receive" },
    { href: "/movements/transfer", label: "Transfer" },
    { href: "/movements/waste", label: "Waste" },
    { href: "/balances", label: "Balances" },
    { href: "/audit", label: "Audit" },
  ] as const;

  const managerLinks = [
    { href: "/catalog", label: "Catalog" },
    { href: "/locations", label: "Locations" },
    ...staffLinks,
    { href: "/data", label: "Data" },
  ] as const;

  const links = canManageCatalog ? managerLinks : staffLinks;

  return (
    <AppShell title="Home">
      <p className="text-base" style={{ color: "var(--fryto-steel)" }}>
        Signed in as {session?.label}. Phone-first inventory ledger.
      </p>

      <section className="space-y-2" aria-live="polite">
        <h2
          className="text-lg font-semibold"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          Quick links
        </h2>
        <ul className="space-y-2">
          {links.map((l) => (
            <li key={l.href}>
              <Link
                href={l.href}
                className="underline"
                style={{ color: "var(--fryto-anabi)" }}
              >
                {l.label}
              </Link>
            </li>
          ))}
        </ul>
      </section>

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
          </ul>
        )}
      </section>

      <p className="text-xs" style={{ color: "var(--fryto-steel)" }}>
        PIN is a local demo gate only (Manager 1111 / Staff 2222) — not real
        security.
      </p>
    </AppShell>
  );
}
