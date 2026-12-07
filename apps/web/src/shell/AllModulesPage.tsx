"use client";

import { useMemo } from "react";
import { ModuleHome } from "../components/ModuleHomeGrid";
import { navigationFor } from "../lib/access";
import { useModules } from "../lib/auth";
import { useI18n } from "../lib/i18n";
import { useCan } from "../shared/capabilities";
import { ModuleGrid } from "./ModuleGrid";
import { buildLauncherTiles } from "./ModuleLauncher";

export function AllModulesPage() {
  const { localizeDigits, t } = useI18n();
  const can = useCan();
  const modules = useModules();
  const navigation = useMemo(() => navigationFor(can, modules), [can, modules]);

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
    // The shell header names the organization and the page; only the count stays here.
    <ModuleHome>
      <p className="text-sm text-muted-foreground">
        {t("modulesOn").replace(
          "{n}",
          localizeDigits(String(navigation.modules.length)),
        )}
      </p>
      <ModuleGrid tiles={tiles} />
    </ModuleHome>
  );
}

export default AllModulesPage;
