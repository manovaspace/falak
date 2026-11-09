"use client";

import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { useCanManagePeople } from "../../../components/people/people-provider";
import { useI18n } from "../../../lib/i18n";

const SECTIONS = [
  { href: "/people/staff", labelKey: "sectionStaff" },
  { href: "/people/payroll", labelKey: "sectionPayroll" },
  { href: "/people/kpi", labelKey: "sectionKpi" },
] as const;

export default function PeopleOverviewRoute() {
  const canManagePeople = useCanManagePeople();
  const { t } = useI18n();

  if (!canManagePeople) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }

  return (
    <ul className="mx-auto grid m-0 max-w-3xl list-none gap-3 p-0 sm:grid-cols-3">
      {SECTIONS.map((section) => (
        <li key={section.href}>
          <Button
            asChild
            variant="outline"
            className="min-h-11 w-full justify-start"
          >
            <Link href={section.href}>{t(section.labelKey)}</Link>
          </Button>
        </li>
      ))}
    </ul>
  );
}
