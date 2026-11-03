"use client";

import { DirectionProvider } from "@manovaspace/ui";
import {
  WorkspaceSwitcher as KitWorkspaceSwitcher,
  type WorkspaceSwitcherItem,
} from "@manovaspace/ui/experimental";
import { useRef, useState } from "react";
import { useI18n } from "../lib/i18n";
import type { Org } from "../lib/orgs";

type WorkspaceSwitcherProps = {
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
 * It keeps the switch in flight, the locked state and the failure feedback in
 * the product; the kit owns the trigger, listbox and keyboard behaviour.
 */
export default function WorkspaceSwitcher({
  org,
  orgs,
  activeOrgId,
  onSwitch,
  disabled = false,
}: WorkspaceSwitcherProps) {
  const { t, locale } = useI18n();
  const [pending, setPending] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const inFlight = useRef(false);

  if (!org) return null;

  const locked = disabled || !onSwitch;
  const workspaces: WorkspaceSwitcherItem[] = orgs.map(({ id, name }) => ({
    id,
    name,
  }));

  const select = async (orgId: string) => {
    if (inFlight.current || !onSwitch) return;
    inFlight.current = true;
    setFailed(false);
    setPending(orgId);
    try {
      const result = await onSwitch(orgId);
      if (result === false) {
        setFailed(true);
        return;
      }
      setFailed(false);
    } catch {
      setFailed(true);
    } finally {
      inFlight.current = false;
      setPending(null);
    }
  };

  return (
    <div className="relative">
      <DirectionProvider direction={locale === "fa" ? "rtl" : "ltr"}>
        <KitWorkspaceSwitcher
          workspaces={workspaces}
          currentId={activeOrgId ?? org.id}
          onSwitch={(orgId) => void select(orgId)}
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
