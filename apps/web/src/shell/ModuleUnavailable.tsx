"use client";

import { Button } from "@manovaspace/ui";
import { GateScreen } from "../components/GateScreen";
import Icon from "../components/Icon";
import { type MessageKey, useI18n } from "../lib/i18n";

export function moduleLabelKey(
  module: string | null | undefined,
): MessageKey | null {
  if (module === "inventory") return "orgModuleInventory";
  if (module === "finance") return "orgModuleFinance";
  if (module === "sales") return "salesModuleLabel";
  if (module === "people") return "orgModulePeople";
  if (module === "assets") return "assetsModuleLabel";
  return null;
}

type ModuleUnavailableProps = {
  module?: string | null;
  onSwitchOrg?: () => void;
};

/**
 * Empty state for a route whose module the active organization has disabled.
 * It renders no data hooks, so opening the URL directly never calls the
 * module's API.
 */
export default function ModuleUnavailable({
  module,
  onSwitchOrg,
}: ModuleUnavailableProps) {
  const { t } = useI18n();
  const labelKey = moduleLabelKey(module);

  return (
    <section className="flex min-h-96 w-full flex-col justify-center">
      <GateScreen
        icon={<Icon name="box" className="size-7" />}
        title={t("orgUnavailableTitle")}
        description={
          labelKey
            ? `${t("orgUnavailableHint")} (${t(labelKey)})`
            : t("orgUnavailableHint")
        }
        actions={
          onSwitchOrg ? (
            <Button
              type="button"
              variant="secondary"
              size="touch"
              className="w-full"
              onClick={onSwitchOrg}
            >
              {t("orgSwitch")}
            </Button>
          ) : undefined
        }
      />
    </section>
  );
}
