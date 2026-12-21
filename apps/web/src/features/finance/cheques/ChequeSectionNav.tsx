"use client";

import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { type MessageKey, useI18n } from "../../../lib/i18n";

export type ChequeSectionKey = "register" | "calendar" | "books";

const ITEMS: readonly {
  key: ChequeSectionKey;
  href: string;
  labelKey: MessageKey;
}[] = [
  { key: "register", href: "/finance/cheques", labelKey: "chequesTitle" },
  {
    key: "calendar",
    href: "/finance/cheques/calendar",
    labelKey: "chequeCalendarTitle",
  },
  { key: "books", href: "/finance/cheques/books", labelKey: "chequeBooksLink" },
];

/** Sub-navigation strip connecting the cheque register, due-date calendar, and cheque books. */
export function ChequeSectionNav({ active }: { active: ChequeSectionKey }) {
  const { t } = useI18n();
  return (
    <nav
      aria-label={t("chequesTitle")}
      className="flex flex-wrap items-center gap-2"
    >
      {ITEMS.map((item) => {
        const isActive = item.key === active;
        return (
          <Button
            key={item.key}
            asChild
            variant={isActive ? "secondary" : "outline"}
            size="touch"
          >
            <Link href={item.href} aria-current={isActive ? "page" : undefined}>
              {t(item.labelKey)}
            </Link>
          </Button>
        );
      })}
    </nav>
  );
}
