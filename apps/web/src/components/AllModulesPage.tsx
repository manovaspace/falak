"use client";

import { useMemo } from "react";
import { navigationFor } from "../lib/access";
import { useModules, usePermissions } from "../lib/auth";
import { useI18n } from "../lib/i18n";
import { ModuleGrid } from "./ModuleGrid";
import { buildLauncherTiles } from "./ModuleLauncher";

export function AllModulesPage() {
  const { localizeDigits, t } = useI18n();
  const permissions = usePermissions();
  const modules = useModules();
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
      {/* The shell header names the organization and the page; only the count stays here. */}
      <p className="text-sm text-muted-foreground">
        {t("modulesOn").replace(
          "{n}",
          localizeDigits(String(navigation.modules.length)),
        )}
      </p>
      <ModuleGrid tiles={tiles} />
    </section>
  );
}

export default AllModulesPage;
