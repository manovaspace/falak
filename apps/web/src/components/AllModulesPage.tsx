"use client";

import { useMemo } from "react";
import { navigationFor } from "../lib/access";
import { useModules, usePermissions, useSessionBranding } from "../lib/auth";
import { tenantDisplayName } from "../lib/branding/document";
import { useI18n } from "../lib/i18n";
import { ModuleGrid } from "./ModuleGrid";
import { buildLauncherTiles } from "./ModuleLauncher";

export function AllModulesPage() {
  const { localizeDigits, t } = useI18n();
  const permissions = usePermissions();
  const modules = useModules();
  const branding = useSessionBranding();
  const tenantName = tenantDisplayName(branding, t("appName"));
  const navigation = useMemo(
    () => navigationFor(permissions, modules),
    [permissions, modules],
  );

  const tiles = useMemo(
    () =>
      buildLauncherTiles({
        currentModule: null,
        modules: navigation.modules,
        organization: navigation.organization,
        t,
      }),
    [navigation, t],
  );

  return (
    <section className="mx-auto max-w-6xl space-y-6">
      <header className="space-y-1">
        <h1 className="text-2xl font-semibold tracking-tight">{tenantName}</h1>
        <p className="text-sm text-muted-foreground">
          {t("modulesOn").replace(
            "{n}",
            localizeDigits(String(navigation.modules.length)),
          )}
        </p>
      </header>
      <ModuleGrid tiles={tiles} />
    </section>
  );
}

export default AllModulesPage;
