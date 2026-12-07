"use client";

import AttentionStrip from "../../components/AttentionStrip";
import ModuleHomeGrid, { ModuleHome } from "../../components/ModuleHomeGrid";
import { peopleAttention } from "../../lib/attention";
import { usePermissions } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";
import people from "../../modules/people/manifest";
import { useMemberInvites } from "../org";
import { useCanManagePeople } from "./people-provider";

export function PeopleHomePage() {
  const canManagePeople = useCanManagePeople();
  const permissions = usePermissions();
  const canManageMembers =
    permissions.has("iam.members.invite") ||
    permissions.has("iam.roles.read") ||
    permissions.has("iam.assignments.manage");
  const invites = useMemberInvites(canManageMembers);
  const { t } = useI18n();

  if (!canManagePeople) {
    return (
      <p className="mx-auto max-w-3xl rounded-lg border border-border bg-card p-4 text-sm text-muted-foreground">
        {t("peopleStaffDenied")}
      </p>
    );
  }

  return (
    <ModuleHome>
      <ModuleHomeGrid manifest={people} />
      <AttentionStrip
        entries={peopleAttention({
          permitted: canManageMembers,
          invites: invites.data,
        })}
      />
    </ModuleHome>
  );
}
