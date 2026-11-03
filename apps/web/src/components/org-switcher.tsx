"use client";

import {
  BuildingOffice2Icon,
  Button,
  CheckIcon,
  ChevronDownIcon,
  Spinner,
} from "@manovaspace/ui";
import { useState } from "react";
import { useI18n } from "../lib/i18n";
import type { Org } from "../lib/orgs";
import BrandMark from "./BrandMark";
import ResponsiveSheet from "./Sheet";

type OrgSwitchListProps = {
  orgs: readonly Org[];
  activeOrgId?: string | null;
  pendingOrgId?: string | null;
  onSelect: (orgId: string) => void;
  disabled?: boolean;
};

/**
 * The organization list shared by the picker, the header sheet and the
 * blocked-organization screen. Kept here so a future WorkspaceSwitcher swap is
 * one file.
 */
export function OrgSwitchList({
  orgs,
  activeOrgId,
  pendingOrgId,
  onSelect,
  disabled = false,
}: OrgSwitchListProps) {
  return (
    <ul className="space-y-2">
      {orgs.map((org) => {
        const active = activeOrgId === org.id;
        const pending = pendingOrgId === org.id;
        return (
          <li key={org.id}>
            <button
              type="button"
              onClick={() => onSelect(org.id)}
              disabled={disabled || pendingOrgId !== null}
              aria-current={active ? "true" : undefined}
              className={[
                "flex min-h-12 w-full items-center justify-between gap-3 rounded-lg border px-4 py-3 text-start transition-colors",
                "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2",
                active
                  ? "border-primary/40 bg-primary/10 text-primary"
                  : "border-border bg-card text-foreground hover:bg-muted",
                disabled || pendingOrgId !== null
                  ? "cursor-not-allowed opacity-70"
                  : "",
              ].join(" ")}
            >
              <span className="min-w-0">
                <span className="block truncate font-medium">{org.name}</span>
                {org.name !== org.id && (
                  <span className="block truncate text-xs text-muted-foreground">
                    {org.id}
                  </span>
                )}
              </span>
              {pending ? (
                <Spinner className="size-5 shrink-0" />
              ) : active ? (
                <CheckIcon className="size-5 shrink-0" aria-hidden="true" />
              ) : null}
            </button>
          </li>
        );
      })}
    </ul>
  );
}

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
      <BrandMark className="size-12" />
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

type OrgSwitcherProps = {
  org: Org | null;
  orgs: readonly Org[];
  activeOrgId?: string | null;
  onSwitch?: (
    orgId: string,
  ) => boolean | undefined | Promise<boolean | undefined>;
};

/**
 * Shell-header organization control. It shows the active name (truncated with
 * a title) and opens the list in a sheet. Desktop shows a centred dialog; below
 * md the sheet fills the screen.
 */
export default function OrgSwitcher({
  org,
  orgs,
  activeOrgId,
  onSwitch,
}: OrgSwitcherProps) {
  const { t } = useI18n();
  const [open, setOpen] = useState(false);
  const [pending, setPending] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);

  if (!org) return null;

  const canSwitch = orgs.length > 1 && Boolean(onSwitch);

  const select = async (orgId: string) => {
    if (!onSwitch) return;
    setFailed(false);
    setPending(orgId);
    try {
      const result = await onSwitch(orgId);
      if (result === false) {
        setFailed(true);
        return;
      }
      setOpen(false);
    } catch {
      setFailed(true);
    } finally {
      setPending(null);
    }
  };

  const name = (
    <>
      <BuildingOffice2Icon className="size-5 shrink-0" aria-hidden="true" />
      <span className="truncate">{org.name}</span>
    </>
  );

  return (
    <>
      {canSwitch ? (
        <button
          type="button"
          title={org.name}
          aria-label={`${t("orgActive")}: ${org.name}`}
          aria-haspopup="dialog"
          aria-expanded={open}
          onClick={() => setOpen(true)}
          className="inline-flex min-h-11 max-w-32 sm:max-w-40 items-center gap-2 rounded-lg px-2 text-sm font-medium text-foreground transition-colors hover:bg-muted focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
        >
          {name}
          {canSwitch && (
            <ChevronDownIcon
              className="size-4 shrink-0 opacity-70"
              aria-hidden="true"
            />
          )}
        </button>
      ) : (
        <div
          title={org.name}
          className="inline-flex min-h-11 max-w-32 sm:max-w-40 items-center gap-2 px-2 text-sm font-medium text-foreground"
        >
          {name}
        </div>
      )}

      {canSwitch && open && (
        <ResponsiveSheet
          title={t("orgSwitchTitle")}
          subtitle={t("orgSwitchHint")}
          onClose={() => setOpen(false)}
          variant="full"
        >
          <OrgSwitchList
            orgs={orgs}
            activeOrgId={activeOrgId ?? org.id}
            pendingOrgId={pending}
            onSelect={(orgId) => void select(orgId)}
          />
          {failed && (
            <p
              role="alert"
              className="mt-3 text-sm font-medium text-destructive"
            >
              {t("orgSwitchFailed")}
            </p>
          )}
        </ResponsiveSheet>
      )}
    </>
  );
}
