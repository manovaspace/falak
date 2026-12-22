"use client";

import type { Member } from "@falak/core/api/generated";
import { Row, RowList } from "@manovaspace/ui";
import Link from "next/link";
import Icon, { type IconName } from "../../../components/Icon";
import ResponsiveSheet from "../../../components/Sheet";
import { useI18n } from "../../../lib/i18n";
import {
  type MemberRowActions,
  type MemberTier,
  memberDisplayName,
  memberTierLabelKey,
} from "../../../lib/members";
import { useCan } from "../../../shared/capabilities";
import { memberTierText } from "./MemberListItems";

const rowLeading = "grid size-10 shrink-0 place-items-center rounded-xl";
const neutralIcon = `${rowLeading} bg-muted text-muted-foreground`;
const destructiveIcon = `${rowLeading} bg-destructive/10 text-destructive`;

function ActionIcon({
  name,
  className,
}: {
  name: IconName;
  className: string;
}) {
  return (
    <span className={className} aria-hidden="true">
      <Icon name={name} className="size-5" />
    </span>
  );
}

export type MemberAction =
  | { kind: "tier"; tier: MemberTier }
  | { kind: "suspend" }
  | { kind: "reactivate" }
  | { kind: "remove" }
  | { kind: "roles" }
  | { kind: "offboarding" };

/**
 * The actions for one member, as a bottom sheet. Only the actions the caller
 * may take are listed; managing Falak roles is always offered.
 */
export function MemberActionsSheet({
  member,
  actions,
  onAction,
  onClose,
}: {
  member: Member;
  actions: MemberRowActions;
  onAction: (action: MemberAction) => void;
  onClose: () => void;
}) {
  const { locale, t } = useI18n();
  const can = useCan();
  const label = memberDisplayName(member, locale);
  return (
    <ResponsiveSheet
      variant="bottom"
      title={label}
      subtitle={memberTierText(member.tier, t)}
      onClose={onClose}
    >
      <div className="grid gap-5">
        {actions.tierOptions.length > 0 && (
          <section aria-labelledby="member-tier-options" className="grid gap-2">
            <h3
              id="member-tier-options"
              className="m-0 text-sm font-semibold text-foreground"
            >
              {t("memberActionChangeTier")}
            </h3>
            <RowList variant="inset">
              {actions.tierOptions.map((tier) => (
                <Row
                  key={tier}
                  leading={<ActionIcon name="tag" className={neutralIcon} />}
                  onPress={() => onAction({ kind: "tier", tier })}
                >
                  <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold">
                    {t(memberTierLabelKey(tier))}
                  </span>
                </Row>
              ))}
            </RowList>
          </section>
        )}
        <RowList variant="inset">
          {actions.suspend && (
            <Row
              leading={<ActionIcon name="lock" className={neutralIcon} />}
              onPress={() => onAction({ kind: "suspend" })}
            >
              <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold">
                {t("memberActionSuspend")}
              </span>
            </Row>
          )}
          {actions.reactivate && (
            <Row
              leading={<ActionIcon name="check" className={neutralIcon} />}
              onPress={() => onAction({ kind: "reactivate" })}
            >
              <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold">
                {t("memberActionReactivate")}
              </span>
            </Row>
          )}
          {actions.remove && (
            <Row
              leading={
                <ActionIcon name="warning" className={destructiveIcon} />
              }
              onPress={() => onAction({ kind: "remove" })}
            >
              <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold text-destructive">
                {t("memberActionRemove")}
              </span>
            </Row>
          )}
          <Row
            leading={<ActionIcon name="settings" className={neutralIcon} />}
            onPress={() => onAction({ kind: "roles" })}
          >
            <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold">
              {t("memberActionRoles")}
            </span>
          </Row>
          {can("iam.review.read") && (
            <Row
              asChild
              leading={<ActionIcon name="eye" className={neutralIcon} />}
            >
              <Link
                href={`/org/access-review?mode=member&subject=${encodeURIComponent(member.subject)}`}
                onClick={onClose}
              >
                <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold">
                  {t("accessReviewInspectMember")}
                </span>
              </Link>
            </Row>
          )}
          {can("iam.members.suspend") && (
            <Row
              leading={<ActionIcon name="list" className={neutralIcon} />}
              onPress={() => onAction({ kind: "offboarding" })}
            >
              <span className="flex min-h-11 items-center py-1.5 text-sm font-semibold">
                {t("offboardingActionChecklist")}
              </span>
            </Row>
          )}
        </RowList>
      </div>
    </ResponsiveSheet>
  );
}
