"use client";

import { cn } from "@manovaspace/ui";
import Link from "next/link";
import Icon, { type IconName } from "../../../components/Icon";
import { type MessageKey, useI18n } from "../../../lib/i18n";

export type ChequeSectionKey = "register" | "calendar" | "books";

const ITEMS: readonly {
  key: ChequeSectionKey;
  href: string;
  labelKey: MessageKey;
  icon: IconName;
}[] = [
  {
    key: "register",
    href: "/finance/cheques",
    labelKey: "chequesTitle",
    icon: "receipt",
  },
  {
    key: "calendar",
    href: "/finance/cheques/calendar",
    labelKey: "chequeCalendarTitle",
    icon: "chart",
  },
  {
    key: "books",
    href: "/finance/cheques/books",
    labelKey: "chequeBooksLink",
    icon: "list",
  },
];

/** Sub-navigation strip connecting the cheque register, due-date calendar, and cheque books. */
export function ChequeSectionNav({ active }: { active: ChequeSectionKey }) {
  const { t } = useI18n();
  return (
    <nav
      aria-label={t("chequesTitle")}
      className="flex w-full items-center gap-1 overflow-x-auto border-b border-border pb-2"
    >
      {ITEMS.map((item) => {
        const isActive = item.key === active;
        return (
          <Link
            key={item.key}
            href={item.href}
            aria-current={isActive ? "page" : undefined}
            className={cn(
              "inline-flex min-h-11 shrink-0 items-center gap-1.5 rounded-lg px-2.5 text-xs font-medium whitespace-nowrap transition-colors sm:px-3 sm:text-sm",
              "focus-visible:outline-2 focus-visible:outline-primary",
              isActive
                ? "bg-primary/10 font-semibold text-primary"
                : "text-muted-foreground hover:bg-muted hover:text-foreground",
            )}
          >
            <Icon name={item.icon} className="size-4 shrink-0" />
            <span>{t(item.labelKey)}</span>
          </Link>
        );
      })}
    </nav>
  );
}
