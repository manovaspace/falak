"use client";

import type { Member } from "@falak/core/api/generated";
import {
  Button,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableStartEdgeCellClass,
  Row,
  TableCell,
  TableRow,
} from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { ToneBadge } from "../../../components/ui";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import {
  type MemberTier,
  memberDisplayName,
  memberStatusLabelKey,
  memberTierLabelKey,
  systemRoleLabelKey,
} from "../../../lib/members";

/** The member's name: display name, else phone, email or the unnamed label. Never the subject id. */
export function MemberName({ member }: { member: Member }) {
  const { locale } = useI18n();
  const named = member.display_name.trim() !== "";
  return (
    <span
      className={`block min-w-0 truncate text-sm ${
        named ? "font-semibold text-foreground" : "text-muted-foreground"
      }`}
    >
      {memberDisplayName(member, locale)}
    </span>
  );
}

/** The organization access level as a plain value, for the tier column. */
export function MemberTierValue({ tier }: { tier: MemberTier }) {
  const { t } = useI18n();
  return (
    <span className="text-sm text-muted-foreground">
      {t(memberTierLabelKey(tier))}
    </span>
  );
}

/** The organization access level as one line of text: its label, a colon, then the tier. */
export function memberTierText(
  tier: MemberTier,
  t: (key: MessageKey) => string,
): string {
  return `${t("memberOrgAccessLevel")}: ${t(memberTierLabelKey(tier))}`;
}

/**
 * The organization access level as a secondary line: its label, then the tier.
 * Falak roles stay the main badges; this line never reads as a role.
 */
export function MemberTierLine({ tier }: { tier: MemberTier }) {
  const { t } = useI18n();
  return (
    <span className="flex min-w-0 flex-wrap gap-x-1 text-xs text-muted-foreground">
      <span>{`${t("memberOrgAccessLevel")}:`}</span>
      <span className="text-foreground">{t(memberTierLabelKey(tier))}</span>
    </span>
  );
}

export function MemberStatusBadge({ status }: { status: string }) {
  const { t } = useI18n();
  return (
    <ToneBadge tone={status === "suspended" ? "warning" : "neutral"}>
      {t(memberStatusLabelKey(status))}
    </ToneBadge>
  );
}

/** A role chip's text: the translated label for a system role, its own name otherwise. */
function roleChipLabel(
  role: Member["roles"][number],
  t: (key: MessageKey) => string,
): string {
  const labelKey = systemRoleLabelKey(role.key);
  return labelKey ? t(labelKey) : role.name;
}

/** Falak role chips for one member; a member with no role says so. */
export function MemberRoles({ member }: { member: Member }) {
  const { t } = useI18n();
  if (member.roles.length === 0) {
    return (
      <span className="text-xs text-muted-foreground">
        {t("memberNoRoles")}
      </span>
    );
  }
  return (
    <span className="flex flex-wrap items-center gap-1.5">
      {member.roles.map((role) => (
        <ToneBadge key={`${role.key}:${role.scope?.id ?? "org"}`}>
          {roleChipLabel(role, t)}
        </ToneBadge>
      ))}
    </span>
  );
}

/** The row's more-actions button: an icon with a 44 px target, named after the member. */
function MemberActionsButton({
  member,
  onActions,
}: {
  member: Member;
  onActions: (member: Member) => void;
}) {
  const { locale, t } = useI18n();
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-touch"
      aria-label={t("memberActionsFor").replace(
        "{name}",
        memberDisplayName(member, locale),
      )}
      title={t("memberActions")}
      onClick={() => onActions(member)}
    >
      <Icon name="more" className="size-5" />
    </Button>
  );
}

/** One member as a card, below the `lg` breakpoint. */
export function MemberCard({
  member,
  onActions,
}: {
  member: Member;
  onActions: (member: Member) => void;
}) {
  return (
    <Row
      trailing={<MemberActionsButton member={member} onActions={onActions} />}
    >
      <div className="min-w-0 space-y-2">
        <div className="min-w-0 space-y-0.5">
          <MemberName member={member} />
          <MemberTierLine tier={member.tier} />
        </div>
        <div className="flex flex-wrap items-center gap-1.5">
          <MemberRoles member={member} />
          <MemberStatusBadge status={member.status} />
        </div>
      </div>
    </Row>
  );
}

/** One member as a table row, from the `lg` breakpoint. */
export function MemberTableRow({
  member,
  onActions,
}: {
  member: Member;
  onActions: (member: Member) => void;
}) {
  return (
    <TableRow>
      <TableCell className={entityTableStartEdgeCellClass}>
        <MemberName member={member} />
      </TableCell>
      <TableCell className={entityTableCellClass}>
        <MemberTierValue tier={member.tier} />
      </TableCell>
      <TableCell className={entityTableCellClass}>
        <MemberRoles member={member} />
      </TableCell>
      <TableCell className={entityTableCellClass}>
        <MemberStatusBadge status={member.status} />
      </TableCell>
      <TableCell className={entityTableEndEdgeCellClass}>
        <div className="text-end">
          <MemberActionsButton member={member} onActions={onActions} />
        </div>
      </TableCell>
    </TableRow>
  );
}
