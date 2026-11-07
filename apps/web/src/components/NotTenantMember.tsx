"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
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
  return (
    <main className="login-page">
      <div className="login-panel">
        <Card className="w-full border-border bg-card shadow-sm">
          <CardHeader className="space-y-1">
            <CardTitle className="text-xl font-bold tracking-tight">
              {t("tenantNotMemberTitle")}
            </CardTitle>
            <CardDescription className="text-sm text-muted-foreground">
              {t("tenantNotMemberBody")}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            <p className="text-sm text-muted-foreground">
              {t("tenantNotMemberOrg")}
              <span className="ms-2 font-bold text-foreground">
                {tenantName}
              </span>
            </p>
            {ownOrgHref ? (
              <Button asChild variant="secondary" className="w-full font-bold">
                <a href={ownOrgHref}>{t("tenantOpenOwnOrg")}</a>
              </Button>
            ) : null}
            <Button
              type="button"
              className="w-full font-bold"
              onClick={onLogout}
            >
              {t("logout")}
            </Button>
          </CardContent>
        </Card>
      </div>
    </main>
  );
}

export default NotTenantMember;
