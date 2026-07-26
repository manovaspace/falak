"use client";

import Link from "next/link";

import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import type { MessageKey } from "@/i18n";

const MOVEMENTS: {
  href: string;
  typeKey: MessageKey;
  helpKey: MessageKey;
}[] = [
  {
    href: "/movements/receive",
    typeKey: "movement.receive",
    helpKey: "movement.receiveHelp",
  },
  {
    href: "/movements/transfer",
    typeKey: "movement.transfer",
    helpKey: "movement.transferHelp",
  },
  {
    href: "/movements/waste",
    typeKey: "movement.waste",
    helpKey: "movement.wasteHelp",
  },
  {
    href: "/movements/adjust",
    typeKey: "movement.adjust",
    helpKey: "movement.adjustHelp",
  },
  {
    href: "/movements/issue",
    typeKey: "movement.issue",
    helpKey: "movement.issueHelp",
  },
];

export default function MovementsHubPage() {
  const t = useT();

  return (
    <AppShell>
      <p className="text-base text-muted-foreground">{t("move.intro")}</p>
      <ul className="space-y-2">
        {MOVEMENTS.map((m) => (
          <li key={m.href}>
            <Link
              href={m.href}
              className="block rounded-md border border-border px-4 py-3 text-foreground hover:bg-accent-hover"
            >
              <span className="block text-base font-medium">
                {t(m.typeKey)}
              </span>
              <span className="mt-1 block text-sm font-normal text-muted-foreground">
                {t(m.helpKey)}
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </AppShell>
  );
}
