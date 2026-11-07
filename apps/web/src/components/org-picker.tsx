"use client";

import { Button } from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../lib/i18n";
import type { Org } from "../lib/orgs";
import { OrgSwitchList } from "./org-switch-list";
import TenantLogo from "./TenantLogo";

type OrgPickerProps = {
  orgs: readonly Org[];
  activeOrgId?: string | null;
  onSelect: (orgId: string) => unknown;
  onLogout?: () => void;
  error?: string;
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
  error,
}: OrgPickerProps) {
  const { t } = useI18n();
  const [pending, setPending] = useState<string | null>(null);

  // One or zero organizations never need a picker; the shell selects or falls
  // back silently.
  if (orgs.length < 2) return null;

  const select = async (orgId: string) => {
    setPending(orgId);
    try {
      await onSelect(orgId);
    } finally {
      setPending(null);
    }
  };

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
          onSelect={(orgId) => void select(orgId)}
        />
      </div>
      {error && (
        <p role="alert" className="text-sm font-medium text-destructive">
          {error}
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
