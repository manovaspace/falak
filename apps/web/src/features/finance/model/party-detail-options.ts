import type { Member } from "@falak/core/api/generated";
import type { Locale } from "../../../lib/i18n";
import { type MemberTier, memberDisplayName } from "../../../lib/members";
import type { InvitePrefill } from "../../org";

/** The invite form opens with the party's phone, else its email, and the default tier. */
export function buildInvitePrefill(
  party: { mobile?: string | null; email?: string | null } | undefined,
  tiers: MemberTier[],
): InvitePrefill | undefined {
  if (!party || tiers.length === 0) return undefined;
  const defaultTier = tiers.includes("member") ? "member" : tiers[0]!;
  if (party.mobile) {
    return {
      channel: "phone",
      contact: party.mobile,
      tier: defaultTier,
      role: "",
    };
  }
  if (party.email) {
    return {
      channel: "email",
      contact: party.email,
      tier: defaultTier,
      role: "",
    };
  }
  return undefined;
}

/** Active workspace members as link-picker options. The detail line is the first of phone, email or subject. */
export function memberPickerOptions(members: Member[], locale: Locale) {
  return members
    .filter((m) => m.status === "active")
    .map((member) => ({
      id: member.subject,
      label: memberDisplayName(member, locale),
      detail: member.phone ?? member.email ?? member.subject,
    }));
}
