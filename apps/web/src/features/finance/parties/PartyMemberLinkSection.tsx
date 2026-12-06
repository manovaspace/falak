import type { Party } from "@falak/core/api/generated";
import { Badge, Button } from "@manovaspace/ui";
import { PartyFact } from "../PartyFact";
import type { PartyDetailSheetState } from "./use-party-detail-sheet";

/** Whether the party is linked to a workspace member, with the link and invite actions. */
export function PartyMemberLinkSection({
  sheet,
  party,
}: {
  sheet: PartyDetailSheetState;
  party: Party;
}) {
  const { t, canLink, canInvite, tiers, setLinkPickerOpen, setInviteOpen } =
    sheet;
  return (
    <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
      <h3 className="m-0 text-sm font-semibold text-foreground">
        {t("partyMemberLinkTitle")}
      </h3>
      {party.user_subject ? (
        <div className="flex flex-col gap-2">
          <div>
            <Badge variant="secondary">{t("partyMemberLinked")}</Badge>
          </div>
          <PartyFact label={t("partyMemberSubjectLabel")} ltr>
            {party.user_subject}
          </PartyFact>
        </div>
      ) : (
        <div className="flex flex-col gap-3">
          <p className="m-0 text-xs text-muted-foreground">
            {t("partyMemberNotLinked")}
          </p>
          {(canLink || (canInvite && tiers.length > 0)) && (
            <div className="flex flex-wrap gap-2">
              {canLink && (
                <Button
                  type="button"
                  variant="outline"
                  size="touch"
                  onClick={() => setLinkPickerOpen(true)}
                >
                  {t("partyLinkMemberAction")}
                </Button>
              )}
              {canInvite && tiers.length > 0 && (
                <Button
                  type="button"
                  size="touch"
                  onClick={() => setInviteOpen(true)}
                >
                  {t("partyInviteAction")}
                </Button>
              )}
            </div>
          )}
        </div>
      )}
    </section>
  );
}
