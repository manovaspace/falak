"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import type { ReactNode } from "react";

const NAV = [
  { href: "/", label: "Home" },
  { href: "/catalog", label: "Catalog" },
  { href: "/locations", label: "Locations" },
  { href: "/movements/receive", label: "Receive" },
  { href: "/movements/transfer", label: "Transfer" },
  { href: "/movements/waste", label: "Waste" },
  { href: "/movements/adjust", label: "Adjust" },
  { href: "/movements/issue", label: "Issue" },
  { href: "/balances", label: "Balances" },
  { href: "/audit", label: "Audit" },
] as const;

export function AppShell({
  title,
  children,
}: {
  title: string;
  children: ReactNode;
}) {
  const pathname = usePathname();

  return (
    <div className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col px-4 pb-10 pt-6">
      <header
        className="space-y-3 border-b pb-4"
        style={{ borderColor: "var(--fryto-steel)" }}
      >
        <p
          className="text-xs font-semibold tracking-wide uppercase"
          style={{ color: "var(--fryto-anabi)" }}
        >
          Fryto Ops
        </p>
        <h1
          className="text-2xl font-bold tracking-tight"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          {title}
        </h1>
        <nav className="flex flex-wrap gap-2" aria-label="Primary">
          {NAV.map((item) => {
            const active =
              item.href === "/"
                ? pathname === "/"
                : pathname === item.href ||
                  pathname.startsWith(`${item.href}/`);
            return (
              <Link
                key={item.href}
                href={item.href}
                className="rounded-md px-3 py-1.5 text-sm font-medium"
                style={{
                  background: active ? "var(--fryto-anabi)" : "transparent",
                  color: active
                    ? "var(--fryto-white)"
                    : "var(--fryto-charcoal)",
                  border: `1px solid ${active ? "var(--fryto-anabi)" : "var(--fryto-steel)"}`,
                }}
              >
                {item.label}
              </Link>
            );
          })}
        </nav>
      </header>
      <div className="mt-6 flex flex-1 flex-col gap-4">{children}</div>
    </div>
  );
}
