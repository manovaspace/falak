"use client";

import { Button, EmptyState } from "@manovaspace/ui";
import { type MessageKey, useI18n } from "../lib/i18n";

export function moduleLabelKey(
  module: string | null | undefined,
): MessageKey | null {
  if (module === "inventory") return "orgModuleInventory";
  if (module === "finance") return "orgModuleFinance";
  if (module === "people") return "orgModulePeople";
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
    <section className="mx-auto flex min-h-[52vh] w-full max-w-md flex-col justify-center">
      <EmptyState
        title={t("orgUnavailableTitle")}
        description={
          labelKey
            ? `${t("orgUnavailableHint")} (${t(labelKey)})`
            : t("orgUnavailableHint")
        }
        action={
          onSwitchOrg ? (
            <Button
              type="button"
              variant="secondary"
              className="min-h-11"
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
