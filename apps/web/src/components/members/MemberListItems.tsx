"use client";

import type { Member } from "@falak/core/api/generated";
import { Button, Row, TableCell, TableRow } from "@manovaspace/ui";
import {
  displayName,
  hasDisplayName,
  UNNAMED_USER,
} from "../../lib/display-name";
import { type MessageKey, useI18n } from "../../lib/i18n";
import {
  type MemberTier,
  memberStatusLabelKey,
  memberTierLabelKey,
  shortSubjectId,
  systemRoleLabelKey,
} from "../../lib/members";
import Icon from "../Icon";
import { ToneBadge } from "../ui";

/** The member's name, or the unnamed label with the short subject id. */
export function MemberName({ member }: { member: Member }) {
  const { locale, localizeDigits } = useI18n();
  const named = displayName(member.display_name);
  const shortId = (
    <span
      dir="ltr"
      className="block min-w-0 truncate text-start text-xs text-muted-foreground"
    >
      {localizeDigits(shortSubjectId(member.subject))}
    </span>
  );
  if (hasDisplayName(named)) {
    return (
      <span className="grid min-w-0 gap-0.5">
        <strong className="block min-w-0 truncate text-sm">
          {named[locale]}
        </strong>
        {shortId}
      </span>
    );
  }
  return (
    <span className="grid min-w-0 gap-0.5">
      <span className="truncate text-sm text-muted-foreground">
        {UNNAMED_USER[locale]}
      </span>
      {shortId}
    </span>
  );
}

/** Plain-text label for a member, for dialogs and button names. */
export function memberLabel(
  member: Member,
  locale: "fa" | "en",
  localizeDigits: (value: string) => string,
): string {
  const named = displayName(member.display_name);
  if (hasDisplayName(named)) return named[locale];
  return `${UNNAMED_USER[locale]} · ${localizeDigits(shortSubjectId(member.subject))}`;
}

export function MemberTierBadge({ tier }: { tier: MemberTier }) {
  const { t } = useI18n();
  return (
    <ToneBadge tone={tier === "owner" ? "default" : "neutral"}>
      {t(memberTierLabelKey(tier))}
    </ToneBadge>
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
  const { locale, localizeDigits, t } = useI18n();
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon"
      className="touch-target"
      aria-label={t("memberActionsFor").replace(
        "{name}",
        memberLabel(member, locale, localizeDigits),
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
        <div className="flex min-w-0 flex-wrap items-start gap-x-2 gap-y-1">
          <MemberName member={member} />
          <MemberTierBadge tier={member.tier} />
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
    <TableRow className="border-b border-border last:border-b-0">
      <TableCell className="px-4 py-3">
        <MemberName member={member} />
      </TableCell>
      <TableCell className="px-4 py-3">
        <MemberTierBadge tier={member.tier} />
      </TableCell>
      <TableCell className="px-4 py-3">
        <MemberRoles member={member} />
      </TableCell>
      <TableCell className="px-4 py-3">
        <MemberStatusBadge status={member.status} />
      </TableCell>
      <TableCell className="px-4 py-3 text-end">
        <MemberActionsButton member={member} onActions={onActions} />
      </TableCell>
    </TableRow>
  );
}
