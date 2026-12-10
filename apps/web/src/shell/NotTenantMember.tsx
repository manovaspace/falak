"use client";

import { BuildingOffice2Icon, Button, iconProps } from "@manovaspace/ui";
import { GateScreen } from "../components/GateScreen";
import { useDocumentPageTitle } from "../lib/branding/use-tenant-document";
import { useI18n } from "../lib/i18n";

export interface NotTenantMemberProps {
  /** Display name of the organization the address belongs to. */
  tenantName: string;
  /** Host of the account's own organization, when it has exactly one. */
  ownOrgHref?: string | null;
  onLogout: () => void;
}

/**
 * Shown when an account is signed in on a tenant host of an organization it is
 * not a member of. The host only selects and brands; nothing from that
 * organization loads, and the account can leave or go to its own organization.
 */
export function NotTenantMember({
  tenantName,
  ownOrgHref,
  onLogout,
}: NotTenantMemberProps) {
  const { t } = useI18n();
  useDocumentPageTitle(t("tenantNotMemberTitle"));
  const logout = (
    <Button
      type="button"
      variant={ownOrgHref ? "ghost" : "default"}
      size="touch"
      className="w-full font-bold"
      onClick={onLogout}
    >
      {t("logout")}
    </Button>
  );
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-4 py-10 text-foreground">
      <GateScreen
        icon={
          <BuildingOffice2Icon
            {...iconProps({ size: "xl" })}
            aria-hidden="true"
          />
        }
        title={t("tenantNotMemberTitle")}
        description={t("tenantNotMemberBody")}
        actions={
          ownOrgHref ? (
            <>
              <Button asChild size="touch" className="w-full">
                <a href={ownOrgHref}>{t("tenantOpenOwnOrg")}</a>
              </Button>
              {logout}
            </>
          ) : (
            logout
          )
        }
      >
        <p className="text-sm text-muted-foreground">
          {t("tenantNotMemberOrg")}
          <span className="ms-2 font-bold text-foreground">{tenantName}</span>
        </p>
      </GateScreen>
    </main>
  );
}

export default NotTenantMember;
