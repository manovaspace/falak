"use client";

import {
  BuildingOffice2Icon,
  Button,
  iconProps,
  LockIcon,
} from "@manovaspace/ui";
import { GateScreen } from "../components/GateScreen";
import type { AccessBlock } from "../lib/access-block";
import { useDocumentPageTitle } from "../lib/branding/use-tenant-document";
import { type MessageKey, useI18n } from "../lib/i18n";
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
  const buildingBlock =
    block.kind === "org" || block.kind === "membership-removed";
  const titleKey: MessageKey =
    block.kind === "org-suspended"
      ? "orgSuspendedTitle"
      : block.kind === "membership-suspended"
        ? "membershipSuspendedTitle"
        : block.kind === "membership-removed"
          ? "tenantNotMemberTitle"
          : block.kind === "org"
            ? "orgNotProvisionedTitle"
            : "orgUnavailableTitle";
  const hintKey: MessageKey =
    block.kind === "org-suspended"
      ? "orgSuspendedHint"
      : block.kind === "membership-suspended"
        ? "membershipSuspendedHint"
        : block.kind === "membership-removed"
          ? "tenantNotMemberBody"
          : block.kind === "org"
            ? "orgNotProvisionedHint"
            : "orgUnavailableHint";
  const title = t(titleKey);
  useDocumentPageTitle(title);

  return (
    <main className="flex min-h-dvh flex-col items-center justify-center overflow-y-auto bg-background px-4 py-10 text-foreground">
      <GateScreen
        icon={
          buildingBlock ? (
            <BuildingOffice2Icon
              {...iconProps({ size: "xl" })}
              aria-hidden="true"
            />
          ) : (
            <LockIcon {...iconProps({ size: "xl" })} aria-hidden="true" />
          )
        }
        title={title}
        description={t(hintKey)}
        actions={
          <>
            {orgs.length === 0 && onRetry && (
              <Button
                type="button"
                variant="secondary"
                size="touch"
                className="w-full"
                onClick={onRetry}
              >
                {t("retry")}
              </Button>
            )}
            {onLogout && (
              <Button
                type="button"
                variant="ghost"
                size="touch"
                className="w-full text-destructive hover:bg-destructive/10 hover:text-destructive"
                onClick={onLogout}
              >
                {t("logout")}
              </Button>
            )}
          </>
        }
      >
        {moduleKey && (
          <p className="text-sm font-medium text-foreground">{t(moduleKey)}</p>
        )}

        {failed && (
          <p role="alert" className="text-sm font-medium text-destructive">
            {t("orgSwitchFailed")}
          </p>
        )}

        {orgs.length > 0 && (
          <div className="w-full text-start">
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
        )}
      </GateScreen>
    </main>
  );
}
