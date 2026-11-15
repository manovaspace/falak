"use client";

import { BuildingOffice2Icon, Button, LockIcon } from "@manovaspace/ui";
import type { AccessBlock } from "../lib/access-block";
import { useI18n } from "../lib/i18n";
import { IDLE_ORG_SWITCH, type OrgSwitchState } from "../lib/org-switch";
import type { Org } from "../lib/orgs";
import { moduleLabelKey } from "./ModuleUnavailable";
import { OrgSwitchList } from "./org-switch-list";

type AccessBlockedProps = {
  block: AccessBlock;
  orgs: readonly Org[];
  activeOrgId?: string | null;
  onSwitch: (
    orgId: string,
  ) => boolean | undefined | Promise<boolean | undefined>;
  onRetry?: () => void;
  onLogout?: () => void;
  /** Switch state from the screen's organization-switch hook. */
  switchState?: OrgSwitchState;
};

/**
 * Full-page state for a module or organization rejection. The account stays
 * signed in, so switching organization is the primary recovery action.
 */
export default function AccessBlocked({
  block,
  orgs,
  activeOrgId,
  onSwitch,
  onRetry,
  onLogout,
  switchState = IDLE_ORG_SWITCH,
}: AccessBlockedProps) {
  const { t } = useI18n();
  const pending = switchState.kind === "switching" ? switchState.orgId : null;
  const failed = switchState.kind === "failed";
  const moduleKey =
    block.kind === "module" ? moduleLabelKey(block.module) : null;
  const orgBlocked = block.kind === "org";

  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-6 overflow-y-auto bg-background px-4 py-10 text-center text-foreground">
      <span className="flex size-14 items-center justify-center rounded-full bg-muted text-muted-foreground">
        {orgBlocked ? (
          <BuildingOffice2Icon className="size-7" aria-hidden="true" />
        ) : (
          <LockIcon className="size-7" aria-hidden="true" />
        )}
      </span>

      <div className="w-full max-w-md space-y-2">
        <h1 className="text-xl font-bold tracking-tight text-foreground sm:text-2xl">
          {orgBlocked ? t("orgNotProvisionedTitle") : t("orgUnavailableTitle")}
        </h1>
        <p className="text-sm text-muted-foreground">
          {orgBlocked ? t("orgNotProvisionedHint") : t("orgUnavailableHint")}
        </p>
        {moduleKey && (
          <p className="text-sm font-medium text-foreground">{t(moduleKey)}</p>
        )}
      </div>

      {failed && (
        <p role="alert" className="text-sm font-medium text-destructive">
          {t("orgSwitchFailed")}
        </p>
      )}

      {orgs.length > 0 ? (
        <div className="w-full max-w-md text-start">
          <p className="mb-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
            {t("orgSwitchTitle")}
          </p>
          <OrgSwitchList
            orgs={orgs}
            activeOrgId={activeOrgId}
            pendingOrgId={pending}
            onSelect={(orgId) => void onSwitch(orgId)}
          />
        </div>
      ) : (
        onRetry && (
          <Button
            type="button"
            variant="secondary"
            className="min-h-11"
            onClick={onRetry}
          >
            {t("retry")}
          </Button>
        )
      )}

      {onLogout && (
        <Button
          type="button"
          variant="ghost"
          className="min-h-11 text-destructive hover:bg-destructive/10 hover:text-destructive"
          onClick={onLogout}
        >
          {t("logout")}
        </Button>
      )}
    </main>
  );
}
