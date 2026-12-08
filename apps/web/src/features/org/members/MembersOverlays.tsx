"use client";

import type { Member, OffboardingChecklist } from "@falak/core/api/generated";
import type { ComponentProps } from "react";
import { type MemberTier, memberRowActions } from "../../../lib/members";
import { roleAssignmentFor } from "../model/accounts";
import { AccountAccessSheet } from "./AccountAccessSheet";
import { InviteMemberDialog } from "./InviteMemberDialog";
import { type MemberAction, MemberActionsSheet } from "./MemberActionsSheet";
import { type OffboardingIntent, OffboardingSheet } from "./OffboardingSheet";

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
  offboardingTarget,
  onCloseOffboarding,
  onProceedOffboarding,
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
  offboardingTarget: {
    member: Member;
    intent: OffboardingIntent;
    initialChecklist?: OffboardingChecklist;
  } | null;
  onCloseOffboarding: () => void;
  onProceedOffboarding: (member: Member, intent: "suspend" | "remove") => void;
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

      {offboardingTarget && (
        <OffboardingSheet
          key={offboardingTarget.member.subject}
          member={offboardingTarget.member}
          intent={offboardingTarget.intent}
          initialChecklist={offboardingTarget.initialChecklist}
          onProceed={(intent) =>
            onProceedOffboarding(offboardingTarget.member, intent)
          }
          onClose={onCloseOffboarding}
        />
      )}
    </>
  );
}
