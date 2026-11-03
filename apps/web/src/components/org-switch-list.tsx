"use client";

import { CheckIcon, Spinner } from "@manovaspace/ui";
import type { Org } from "../lib/orgs";

type OrgSwitchListProps = {
  orgs: readonly Org[];
  activeOrgId?: string | null;
  pendingOrgId?: string | null;
  onSelect: (orgId: string) => void;
  disabled?: boolean;
};

/**
 * The organization list shared by the picker and the blocked-organization
 * screen. Kept separate from the header switch so the kit control and this
 * pending-aware list can evolve independently.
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
