"use client";

import { CheckIcon, iconProps, Row, RowList, Spinner } from "@manovaspace/ui";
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
    <RowList variant="inset">
      {orgs.map((org) => {
        const active = activeOrgId === org.id;
        const pending = pendingOrgId === org.id;
        const isDisabled = disabled || pendingOrgId !== null;
        return (
          <Row
            key={org.id}
            onPress={() => onSelect(org.id)}
            disabled={isDisabled}
            selected={active}
            trailing={
              pending ? (
                <Spinner className="size-5 shrink-0" />
              ) : active ? (
                <CheckIcon
                  {...iconProps({ size: "md", className: "shrink-0" })}
                  aria-hidden="true"
                />
              ) : null
            }
          >
            <span className="min-w-0">
              <span className="block truncate font-medium">{org.name}</span>
            </span>
          </Row>
        );
      })}
    </RowList>
  );
}
