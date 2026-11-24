"use client";

import { DirectionProvider } from "@manovaspace/ui";
import {
  WorkspaceSwitcher as KitWorkspaceSwitcher,
  type WorkspaceSwitcherItem,
} from "@manovaspace/ui/experimental";
import { useI18n } from "../lib/i18n";
import { useOrgSwitch } from "../lib/org-switch";
import type { Org } from "../lib/orgs";

type OrgWorkspaceSwitcherProps = {
  org: Org | null;
  orgs: readonly Org[];
  activeOrgId?: string | null;
  onSwitch?: (
    orgId: string,
  ) => boolean | undefined | Promise<boolean | undefined>;
  /** Locks the trigger without changing the active organization. */
  disabled?: boolean;
};

/**
 * Shell-header organization control backed by the kit `WorkspaceSwitcher`.
 * The organization-switch hook keeps the switch in flight, the locked state
 * and the failure feedback in the product; the kit owns the trigger, listbox
 * and keyboard behaviour.
 */
export default function OrgWorkspaceSwitcher({
  org,
  orgs,
  activeOrgId,
  onSwitch,
  disabled = false,
}: OrgWorkspaceSwitcherProps) {
  const { t, locale } = useI18n();
  const { state, switchTo } = useOrgSwitch(async (orgId) => {
    const result = await onSwitch?.(orgId);
    if (result === false) throw new Error("organization switch failed");
  });

  if (!org) return null;

  const locked = disabled || !onSwitch;
  const pending = state.kind === "switching" ? state.orgId : null;
  const failed = state.kind === "failed";
  const workspaces: WorkspaceSwitcherItem[] = orgs.map(({ id, name }) => ({
    id,
    name,
  }));

  return (
    <div className="relative">
      <DirectionProvider direction={locale === "fa" ? "rtl" : "ltr"}>
        <KitWorkspaceSwitcher
          workspaces={workspaces}
          currentId={activeOrgId ?? org.id}
          onSwitch={(orgId) => {
            if (!onSwitch) return;
            void switchTo(orgId);
          }}
          labels={{
            trigger: t("orgSwitch"),
            list: t("orgSwitchTitle"),
            empty: t("empty"),
          }}
          disabled={locked}
          pendingId={pending}
          className="w-auto max-w-32 sm:max-w-40"
        />
      </DirectionProvider>
      {failed && (
        <p
          role="alert"
          className="absolute end-0 top-full z-50 mt-1 w-56 rounded-md border border-border bg-card p-2 text-xs font-medium text-destructive shadow-md"
        >
          {t("orgSwitchFailed")}
        </p>
      )}
    </div>
  );
}
