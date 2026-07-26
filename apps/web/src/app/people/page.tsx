"use client";

import type { Employee } from "@fryto/ops-people";
import { createEmployeeFromDefaults, upsertEmployee } from "@fryto/ops-people";
import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { PEOPLE_DEMO_PERIOD } from "@/components/people/demo-period";
import { usePeople } from "@/components/people/people-provider";
import type { Locale } from "@/i18n";

function displayName(employee: Employee, locale: Locale): string {
  return locale === "fa" && employee.nameFa ? employee.nameFa : employee.name;
}

function displayJob(employee: Employee, locale: Locale): string {
  return locale === "fa" && employee.jobPositionFa
    ? employee.jobPositionFa
    : employee.jobPosition;
}

export default function PeoplePage() {
  const { canManagePeople } = useAuth();
  const { state, ready, setState } = usePeople();
  const { locale } = useLocale();
  const t = useT();
  const router = useRouter();
  const [showInactive, setShowInactive] = useState(false);

  const employees = useMemo(() => {
    const list = showInactive
      ? state.employees
      : state.employees.filter((e) => e.active);
    return [...list].sort((a, b) =>
      displayName(a, locale).localeCompare(displayName(b, locale), locale),
    );
  }, [state.employees, locale, showInactive]);

  if (!canManagePeople) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-charcoal)" }}>
          {t("people.staffDenied")}
        </p>
        <Link
          href="/"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          {t("common.backHome")}
        </Link>
      </AppShell>
    );
  }

  function addEmployee() {
    const employee = createEmployeeFromDefaults(state.payDefaults, {
      name: t("people.newEmployee"),
    });
    setState((prev) => upsertEmployee(prev, employee));
    router.push(`/people/${employee.id}`);
  }

  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : (
        <div className="space-y-3">
          <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
            {t("people.period", { period: PEOPLE_DEMO_PERIOD })}
          </p>

          <div className="flex flex-wrap gap-2">
            <Button type="button" onClick={addEmployee}>
              {t("people.addEmployee")}
            </Button>
            <Button type="button" variant="outline" asChild>
              <Link href="/people/config">{t("people.config")}</Link>
            </Button>
          </div>

          <label
            className="flex items-center gap-2 text-sm"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            <input
              type="checkbox"
              checked={showInactive}
              onChange={(e) => setShowInactive(e.target.checked)}
            />
            {t("people.showInactive")}
          </label>

          {employees.length === 0 ? (
            <p style={{ color: "var(--fryto-steel)" }}>{t("people.empty")}</p>
          ) : (
            <ul
              className="divide-y"
              style={{ borderColor: "var(--fryto-steel)" }}
            >
              {employees.map((employee) => (
                <li
                  key={employee.id}
                  style={{ borderColor: "var(--fryto-steel)" }}
                >
                  <Link
                    href={`/people/${employee.id}`}
                    className="block space-y-0.5 py-3"
                    style={{ color: "var(--fryto-charcoal)" }}
                  >
                    <p className="font-medium">
                      {displayName(employee, locale)}
                      {!employee.active ? (
                        <span
                          className="ms-2 text-xs font-normal"
                          style={{ color: "var(--fryto-steel)" }}
                        >
                          ({t("common.inactive")})
                        </span>
                      ) : null}
                    </p>
                    <p
                      className="text-sm"
                      style={{ color: "var(--fryto-steel)" }}
                    >
                      {displayJob(employee, locale)}
                      {" · "}
                      {t("people.level", { n: employee.jobLevel })}
                    </p>
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </AppShell>
  );
}
