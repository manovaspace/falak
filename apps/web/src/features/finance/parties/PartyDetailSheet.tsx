"use client";

import type { Party } from "@falak/core/api/generated";
import { Button } from "@manovaspace/ui";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton } from "../../../components/ui";
import { CounterpartyChequeLinks } from "../CounterpartyChequeLinks";
import { PartyFormFooter } from "../expenses/ExpensePartyForms";
import { PartyFactsSkeleton } from "../PartyFactsSkeleton";
import { PartyStatusToggle } from "../PartyStatusToggle";
import { showsPartyEditPen } from "../party-detail-view";
import { PartyDetailDialogs } from "./PartyDetailDialogs";
import { PartyDetailFacts } from "./PartyDetailFacts";
import { PartyForm } from "./PartyForm";
import { PartyMemberLinkSection } from "./PartyMemberLinkSection";
import { PartyPaymentDetailsSection } from "./PartyPaymentDetailsSection";
import { PartyRolesSection } from "./PartyRolesSection";
import { usePartyDetailSheet } from "./use-party-detail-sheet";

const EDIT_FORM_ID = "party-edit-form";

/**
 * Full detail sheet for a party directory entry: profile & sensitive field
 * masking, explicit workspace-member link or invite link, role assignments,
 * immutable payment details (add / replace / deactivate), and activate/deactivate.
 */
export function PartyDetailSheet({
  partyId,
  row,
  onClose,
  onMissing,
}: {
  partyId: string | null;
  row: Party | undefined;
  onClose: () => void;
  onMissing: () => void;
}) {
  const sheet = usePartyDetailSheet({ partyId, row, onClose, onMissing });
  const {
    t,
    router,
    canWrite,
    canEditParty,
    canReadSensitive,
    canViewCurrentAccount,
    updateParty,
    saved,
    view,
    setView,
    editCanSave,
    toggleFailed,
    party,
    showFactsSkeleton,
    handleClose,
    saveEdit,
    toggleActive,
    setEditCanSave,
    detail,
  } = sheet;

  return (
    <>
      <ResponsiveSheet
        variant="full"
        title={party?.display_name ?? t("partiesTitle")}
        open={partyId !== null}
        onClose={handleClose}
        onBack={
          view.kind === "edit" ? () => setView({ kind: "detail" }) : undefined
        }
        actions={
          showsPartyEditPen(view, canEditParty) ? (
            <IconButton
              type="button"
              icon="edit"
              label={t("editParty")}
              disabled={!party}
              className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
              onClick={() => setView({ kind: "edit" })}
            />
          ) : undefined
        }
        footer={
          view.kind === "edit" ? (
            <PartyFormFooter
              formId={EDIT_FORM_ID}
              submitLabel={t("save")}
              disabled={!editCanSave || updateParty.isPending}
              onCancel={() => setView({ kind: "detail" })}
            />
          ) : undefined
        }
        focusKey={`${view.kind}-${partyId ?? "closed"}`}
      >
        {view.kind === "edit" && party ? (
          <PartyForm
            formId={EDIT_FORM_ID}
            idPrefix="party-edit"
            initial={party}
            canReadSensitive={canReadSensitive}
            pending={updateParty.isPending}
            onCanSaveChange={setEditCanSave}
            onSubmit={saveEdit}
          />
        ) : (
          <div className="flex flex-col gap-5">
            {saved.notice && (
              <p
                role="status"
                aria-live="polite"
                className="m-0 text-xs font-medium text-success-ink"
              >
                <span className="inline-flex items-center gap-1.5">
                  <Icon name="check" className="size-4" />
                  {saved.notice.message}
                </span>
              </p>
            )}

            {showFactsSkeleton ? (
              <PartyFactsSkeleton
                cells={["half", "half", "half", "half", "full"]}
              />
            ) : party ? (
              <>
                <PartyDetailFacts sheet={sheet} party={party} />

                {canViewCurrentAccount && (
                  <div>
                    <Button
                      type="button"
                      variant="outline"
                      size="touch"
                      className="w-full"
                      onClick={() => {
                        handleClose();
                        router.push(
                          `/finance/current-accounts?open=${encodeURIComponent(party.id)}`,
                        );
                      }}
                    >
                      {t("partyViewCurrentAccount")}
                    </Button>
                  </div>
                )}

                <CounterpartyChequeLinks
                  partyId={party.id}
                  partyName={party.display_name}
                  onNavigate={handleClose}
                />

                <PartyMemberLinkSection sheet={sheet} party={party} />

                <PartyRolesSection sheet={sheet} party={party} />

                <PartyPaymentDetailsSection sheet={sheet} />

                {canWrite && (
                  <>
                    <PartyStatusToggle
                      isActive={party.is_active}
                      pending={updateParty.isPending}
                      deactivateLabel={t("deactivateParty")}
                      activateLabel={t("activateParty")}
                      deactivateBody={t("deactivatePartyBody")}
                      onChange={toggleActive}
                    />
                    {toggleFailed && (
                      <p role="alert" className="m-0 text-xs text-destructive">
                        {t("partySaveFailed")}
                      </p>
                    )}
                  </>
                )}
              </>
            ) : (
              detail.isError && (
                <InlineLoadError
                  message={t("partyLoadFailed")}
                  onRetry={() => void detail.refetch()}
                />
              )
            )}
          </div>
        )}
      </ResponsiveSheet>

      <PartyDetailDialogs sheet={sheet} party={party} />
    </>
  );
}
