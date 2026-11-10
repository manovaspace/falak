"use client";

import type { Member } from "@falak/core/api/generated";
import { useI18n } from "../../lib/i18n";
import {
  type MemberRowActions,
  type MemberTier,
  memberTierLabelKey,
} from "../../lib/members";
import ResponsiveSheet from "../Sheet";
import { memberLabel } from "./MemberListItems";

export type MemberAction =
  | { kind: "tier"; tier: MemberTier }
  | { kind: "suspend" }
  | { kind: "remove" }
  | { kind: "roles" };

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
  const { locale, localizeDigits, t } = useI18n();
  const label = memberLabel(member, locale, localizeDigits);
  return (
    <ResponsiveSheet
      variant="bottom"
      title={label}
      subtitle={member.subject}
      onClose={onClose}
    >
      <div className="sheet-list">
        {actions.tierOptions.length > 0 && (
          <section aria-labelledby="member-tier-options" className="grid gap-2">
            <h3
              id="member-tier-options"
              className="m-0 text-xs font-semibold text-muted-foreground"
            >
              {t("memberActionChangeTier")}
            </h3>
            {actions.tierOptions.map((tier) => (
              <button
                key={tier}
                type="button"
                className="sheet-option touch-target justify-between font-semibold"
                onClick={() => onAction({ kind: "tier", tier })}
              >
                {t(memberTierLabelKey(tier))}
              </button>
            ))}
          </section>
        )}
        {actions.suspend && (
          <button
            type="button"
            className="sheet-option touch-target font-semibold"
            onClick={() => onAction({ kind: "suspend" })}
          >
            {t("memberActionSuspend")}
          </button>
        )}
        {actions.remove && (
          <button
            type="button"
            className="sheet-option touch-target font-semibold text-destructive"
            onClick={() => onAction({ kind: "remove" })}
          >
            {t("memberActionRemove")}
          </button>
        )}
        <button
          type="button"
          className="sheet-option touch-target font-semibold"
          onClick={() => onAction({ kind: "roles" })}
        >
          {t("memberActionRoles")}
        </button>
      </div>
    </ResponsiveSheet>
  );
}
