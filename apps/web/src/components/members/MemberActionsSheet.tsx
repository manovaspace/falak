"use client";

import type { Member } from "@falak/core/api/generated";
import { Row, RowList } from "@manovaspace/ui";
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
      <div className="sheet-list space-y-3">
        {actions.tierOptions.length > 0 && (
          <section aria-labelledby="member-tier-options" className="grid gap-2">
            <h3
              id="member-tier-options"
              className="m-0 text-xs font-semibold text-muted-foreground"
            >
              {t("memberActionChangeTier")}
            </h3>
            <RowList variant="inset">
              {actions.tierOptions.map((tier) => (
                <Row
                  key={tier}
                  role="button"
                  tabIndex={0}
                  className="touch-target font-semibold cursor-pointer"
                  onClick={() => onAction({ kind: "tier", tier })}
                  onKeyDown={(event) => {
                    if (event.key === "Enter" || event.key === " ") {
                      event.preventDefault();
                      onAction({ kind: "tier", tier });
                    }
                  }}
                >
                  <span className="text-sm">{t(memberTierLabelKey(tier))}</span>
                </Row>
              ))}
            </RowList>
          </section>
        )}
        <RowList variant="inset">
          {actions.suspend && (
            <Row
              role="button"
              tabIndex={0}
              className="touch-target font-semibold cursor-pointer"
              onClick={() => onAction({ kind: "suspend" })}
              onKeyDown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  onAction({ kind: "suspend" });
                }
              }}
            >
              <span className="text-sm">{t("memberActionSuspend")}</span>
            </Row>
          )}
          {actions.remove && (
            <Row
              role="button"
              tabIndex={0}
              className="touch-target font-semibold text-destructive cursor-pointer"
              onClick={() => onAction({ kind: "remove" })}
              onKeyDown={(event) => {
                if (event.key === "Enter" || event.key === " ") {
                  event.preventDefault();
                  onAction({ kind: "remove" });
                }
              }}
            >
              <span className="text-sm">{t("memberActionRemove")}</span>
            </Row>
          )}
          <Row
            role="button"
            tabIndex={0}
            className="touch-target font-semibold cursor-pointer"
            onClick={() => onAction({ kind: "roles" })}
            onKeyDown={(event) => {
              if (event.key === "Enter" || event.key === " ") {
                event.preventDefault();
                onAction({ kind: "roles" });
              }
            }}
          >
            <span className="text-sm">{t("memberActionRoles")}</span>
          </Row>
        </RowList>
      </div>
    </ResponsiveSheet>
  );
}
