"use client";

import {
  ArrowDownTrayIcon,
  ArrowsRightLeftIcon,
  ArrowUpTrayIcon,
  Card,
  CardDescription,
  CardHeader,
  CardTitle,
  ScaleIcon,
  TrashIcon,
} from "@manovaspace/ui";
import Link from "next/link";
import type { ComponentType, SVGProps } from "react";

import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import type { MessageKey } from "@/i18n";

type MovementNav = {
  href: string;
  typeKey: MessageKey;
  helpKey: MessageKey;
  icon: ComponentType<SVGProps<SVGSVGElement>>;
};

const MOVEMENTS: MovementNav[] = [
  {
    href: "/movements/receive",
    typeKey: "movement.receive",
    helpKey: "movement.receiveHelp",
    icon: ArrowDownTrayIcon,
  },
  {
    href: "/movements/transfer",
    typeKey: "movement.transfer",
    helpKey: "movement.transferHelp",
    icon: ArrowsRightLeftIcon,
  },
  {
    href: "/movements/waste",
    typeKey: "movement.waste",
    helpKey: "movement.wasteHelp",
    icon: TrashIcon,
  },
  {
    href: "/movements/adjust",
    typeKey: "movement.adjust",
    helpKey: "movement.adjustHelp",
    icon: ScaleIcon,
  },
  {
    href: "/movements/issue",
    typeKey: "movement.issue",
    helpKey: "movement.issueHelp",
    icon: ArrowUpTrayIcon,
  },
];

export default function MovementsHubPage() {
  const t = useT();

  return (
    <AppShell>
      <div className="max-w-4xl mx-auto space-y-6">
        <p className="text-base text-muted-foreground">{t("move.intro")}</p>
        <div className="grid gap-4 sm:grid-cols-2">
          {MOVEMENTS.map((m) => {
            const Icon = m.icon;
            return (
              <Link
                key={m.href}
                href={m.href}
                className="group block focus-visible:outline-none"
              >
                <Card className="h-full hover:border-primary/50 transition-colors">
                  <CardHeader className="flex flex-row items-start gap-4">
                    <div className="flex size-10 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary group-hover:bg-primary/20 transition-colors">
                      <Icon className="size-5" />
                    </div>
                    <div className="space-y-1">
                      <CardTitle className="text-base font-semibold group-hover:text-primary transition-colors">
                        {t(m.typeKey)}
                      </CardTitle>
                      <CardDescription>{t(m.helpKey)}</CardDescription>
                    </div>
                  </CardHeader>
                </Card>
              </Link>
            );
          })}
        </div>
      </div>
    </AppShell>
  );
}
