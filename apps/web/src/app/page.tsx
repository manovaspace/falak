"use client";

import { computeStockAlerts, summarizeAlerts } from "@fryto/ops-core";
import Link from "next/link";
import { useMemo } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

export default function HomePage() {
  const { state, ready } = useOps();
  const { session } = useAuth();
  const t = useT();

  const summary = useMemo(() => {
    if (!ready) return { critical: 0, approaching: 0 };
    return summarizeAlerts(computeStockAlerts(state));
  }, [ready, state]);

  const hasAlerts = summary.critical > 0 || summary.approaching > 0;

  return (
    <AppShell>
      <p className="text-base" style={{ color: "var(--fryto-steel)" }}>
        {t("home.signedIn", { label: session?.label ?? "" })}
      </p>

      <section className="space-y-2" aria-live="polite">
        <h2
          className="text-lg font-semibold"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          {t("home.alerts")}
        </h2>
        {!ready ? (
          <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
        ) : hasAlerts ? (
          <Link
            href="/alerts"
            className="block space-y-1 rounded-md border px-3 py-3"
            style={{
              borderColor: "var(--fryto-steel)",
              color: "var(--fryto-charcoal)",
            }}
          >
            <p
              className="font-semibold"
              style={{
                color:
                  summary.critical > 0
                    ? "var(--fryto-anabi)"
                    : "var(--fryto-charcoal)",
              }}
            >
              {t("home.alertCounts", {
                critical: summary.critical,
                approaching: summary.approaching,
              })}
            </p>
            <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
              {t("home.alertCta")}
            </p>
          </Link>
        ) : (
          <p style={{ color: "var(--fryto-steel)" }}>
            {t("home.alertsClear")}{" "}
            <Link
              href="/alerts"
              className="underline"
              style={{ color: "var(--fryto-anabi)" }}
            >
              {t("home.viewAlerts")}
            </Link>
          </p>
        )}
      </section>

      <section className="space-y-2" aria-live="polite">
        <h2
          className="text-lg font-semibold"
          style={{ color: "var(--fryto-charcoal)" }}
        >
          {t("home.seedStatus")}
        </h2>
        {!ready ? (
          <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
        ) : (
          <ul
            className="space-y-1 text-base"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            <li>
              {t("home.seedProfile", {
                profile:
                  state.meta.seedProfile === "qa"
                    ? t("home.profileQa")
                    : state.meta.seedProfile === "story"
                      ? t("home.profileStory")
                      : t("home.profileUnknown"),
              })}
            </li>
            <li>{t("home.items", { n: state.items.length })}</li>
            <li>{t("home.locations", { n: state.locations.length })}</li>
            <li>{t("home.movements", { n: state.movements.length })}</li>
          </ul>
        )}
      </section>

      <p className="text-xs" style={{ color: "var(--fryto-steel)" }}>
        {t("home.pinNote")}
      </p>
    </AppShell>
  );
}
