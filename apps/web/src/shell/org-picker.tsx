"use client";

import { Button } from "@manovaspace/ui";
import TenantLogo from "../components/TenantLogo";
import { useI18n } from "../lib/i18n";
import { IDLE_ORG_SWITCH, type OrgSwitchState } from "../lib/org-switch";
import type { Org } from "../lib/orgs";
import { OrgSwitchList } from "./org-switch-list";

type OrgPickerProps = {
  orgs: readonly Org[];
  activeOrgId?: string | null;
  onSelect: (orgId: string) => unknown;
  onLogout?: () => void;
  /** Switch state from the screen's organization-switch hook. */
  switchState?: OrgSwitchState;
};

/**
 * Full-screen organization picker shown after sign-in when the account
 * belongs to several organizations and none is active yet. No search: the
 * target is under eight organizations.
 */
export function OrgPicker({
  orgs,
  activeOrgId,
  onSelect,
  onLogout,
  switchState = IDLE_ORG_SWITCH,
}: OrgPickerProps) {
  const { t } = useI18n();

  // One or zero organizations never need a picker; the shell selects or falls
  // back silently.
  if (orgs.length < 2) return null;

  const pending = switchState.kind === "switching" ? switchState.orgId : null;
  const failed = switchState.kind === "failed";

  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-6 overflow-y-auto bg-background px-4 py-10 text-foreground">
      <TenantLogo className="size-12" />
      <div className="w-full max-w-md space-y-2 text-center">
        <h1 className="text-xl font-bold tracking-tight text-foreground sm:text-2xl">
          {t("orgPickerTitle")}
        </h1>
        <p className="text-sm text-muted-foreground">{t("orgPickerHint")}</p>
      </div>
      <div className="w-full max-w-md">
        <OrgSwitchList
          orgs={orgs}
          activeOrgId={activeOrgId}
          pendingOrgId={pending}
          onSelect={(orgId) => void onSelect(orgId)}
        />
      </div>
      {failed && (
        <p role="alert" className="text-sm font-medium text-destructive">
          {t("orgSwitchFailed")}
        </p>
      )}
      {onLogout && (
        <Button
          type="button"
          variant="ghost"
          className="min-h-11"
          onClick={onLogout}
        >
          {t("logout")}
        </Button>
      )}
    </main>
  );
}
