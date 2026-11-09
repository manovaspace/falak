"use client";

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
import Link from "next/link";
import Icon from "../../components/Icon";
import { moduleEnabled, visibleSections } from "../../lib/access";
import { useModules, usePermissions, useSessionBranding } from "../../lib/auth";
import { tenantDisplayName } from "../../lib/branding/document";
import { useI18n } from "../../lib/i18n";
import { MODULE_REGISTRY } from "../registry";
import type { ModuleManifest } from "../types";

function ModuleCard({
  manifest,
  enabled,
  openPath,
}: {
  manifest: ModuleManifest;
  enabled: boolean;
  /** First page the account may open in the module; null when it may open none. */
  openPath: string | null;
}) {
  const { t } = useI18n();
  const header = (
    <CardHeader>
      <div className="flex items-start gap-3">
        <span className="flex size-11 shrink-0 items-center justify-center rounded-xl bg-muted text-foreground">
          <Icon name={manifest.icon} className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <CardTitle className="text-base">{t(manifest.labelKey)}</CardTitle>
          <CardDescription>{t(manifest.descriptionKey)}</CardDescription>
        </div>
        {enabled && openPath && (
          <Icon
            name="chevron"
            className="mt-3 size-4 shrink-0 text-muted-foreground rtl:-scale-x-100"
          />
        )}
      </div>
    </CardHeader>
  );

  if (!enabled) {
    return (
      <Card className="border-dashed shadow-none">
        {header}
        <CardContent>
          <p className="text-sm text-muted-foreground">
            {t("moduleNotInPlanOrOff")}
          </p>
        </CardContent>
      </Card>
    );
  }
  if (!openPath) {
    return (
      <Card>
        {header}
        <CardContent>
          <p className="text-sm text-muted-foreground">{t("noAccess")}</p>
        </CardContent>
      </Card>
    );
  }
  return (
    <Card>
      <Link
        href={openPath}
        className="block rounded-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
      >
        {header}
      </Link>
    </Card>
  );
}

/** The signed-in account's home: one card per module in catalog order. */
export default function WorkspacePage() {
  const { localizeDigits, t } = useI18n();
  const permissions = usePermissions();
  const modules = useModules();
  const tenantName = tenantDisplayName(useSessionBranding(), t("appName"));
  const enabledCount = MODULE_REGISTRY.filter(
    (manifest) =>
      manifest.entitlement !== null && moduleEnabled(manifest, modules),
  ).length;

  return (
    <section className="mx-auto max-w-6xl space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">
          {t("workspaceTitle").replace("{tenant}", tenantName)}
        </h1>
        <p className="text-sm text-muted-foreground">
          {t("modulesOn").replace("{n}", localizeDigits(String(enabledCount)))}
        </p>
      </header>
      <ul className="m-0 grid list-none grid-cols-1 gap-4 p-0 md:grid-cols-2 xl:grid-cols-4">
        {MODULE_REGISTRY.map((manifest) => (
          <li key={manifest.key}>
            <ModuleCard
              manifest={manifest}
              enabled={moduleEnabled(manifest, modules)}
              openPath={visibleSections(manifest, permissions)[0]?.path ?? null}
            />
          </li>
        ))}
      </ul>
    </section>
  );
}
