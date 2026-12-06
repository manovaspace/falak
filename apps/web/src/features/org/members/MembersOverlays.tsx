"use client";

import type { Member } from "@falak/core/api/generated";
import type { ComponentProps } from "react";
import { type MemberTier, memberRowActions } from "../../../lib/members";
import { roleAssignmentFor } from "../model/accounts";
import { AccountAccessSheet } from "./AccountAccessSheet";
import { InviteMemberDialog } from "./InviteMemberDialog";
import { type MemberAction, MemberActionsSheet } from "./MemberActionsSheet";

export function MembersOverlays({
  inviteOpen,
  tiers,
  actionMember,
  callerTier,
  self,
  roleMember,
  roles,
  sites,
  locations,
  onClose,
  onChooseAction,
}: {
  inviteOpen: boolean;
  tiers: readonly MemberTier[];
  actionMember: Member | null;
  callerTier: MemberTier | null;
  self: string | null;
  roleMember: Member | null;
  roles: ComponentProps<typeof AccountAccessSheet>["roles"];
  sites: ComponentProps<typeof AccountAccessSheet>["sites"];
  locations: ComponentProps<typeof AccountAccessSheet>["locations"];
  onClose: () => void;
  onChooseAction: (member: Member, action: MemberAction) => void;
}) {
  return (
    <>
      {inviteOpen && (
        <InviteMemberDialog tiers={tiers} onClose={() => onClose()} />
      )}

      {actionMember && (
        <MemberActionsSheet
          member={actionMember}
          actions={memberRowActions({
            caller: callerTier,
            target: actionMember,
            self,
          })}
          onAction={(action) => onChooseAction(actionMember, action)}
          onClose={() => onClose()}
        />
      )}

      {roleMember && (
        <AccountAccessSheet
          key={roleMember.subject}
          account={roleAssignmentFor(roleMember)}
          roles={roles}
          sites={sites}
          locations={locations}
          onClose={() => onClose()}
        />
      )}
    </>
  );
}
