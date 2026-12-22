import type { Party } from "@falak/core/api/generated";
import { ConfirmDialog } from "@manovaspace/ui";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { InviteMemberDialog } from "../../org";
import type { PartyDetailSheetState } from "./use-party-detail-sheet";

/** The link-member picker, the invite dialog and the two confirm dialogs of the party sheet. */
export function PartyDetailDialogs({
  sheet,
  party,
}: {
  sheet: PartyDetailSheetState;
  party: Party | undefined;
}) {
  const {
    t,
    linkPickerOpen,
    setLinkPickerOpen,
    linkQuery,
    setLinkQuery,
    memberOptions,
    memberScan,
    linkMember,
    saved,
    inviteOpen,
    setInviteOpen,
    tiers,
    invitePrefill,
    confirmRemoveRole,
    setConfirmRemoveRole,
    removeRole,
    confirmDeactivateDetail,
    setConfirmDeactivateDetail,
    deactivatePaymentDetail,
  } = sheet;
  return (
    <>
      <EntityPickerSheet
        open={linkPickerOpen}
        onClose={() => setLinkPickerOpen(false)}
        title={t("partyLinkMemberTitle")}
        searchPlaceholder={t("partyLinkMemberPlaceholder")}
        query={linkQuery}
        onQueryChange={setLinkQuery}
        options={memberOptions}
        isLoading={memberScan.isPending}
        isError={memberScan.isError}
        errorMessage={t("partyLinkMemberEmpty")}
        onRetry={() => void memberScan.refetch()}
        onSelect={(subject) => {
          if (!party || !subject) return;
          void linkMember
            .mutateAsync({ id: party.id, subject })
            .then(() => {
              setLinkPickerOpen(false);
              saved.show(t("transactionSavedNotice"));
            })
            .catch(() => {
              setLinkPickerOpen(false);
            });
        }}
      />

      {inviteOpen && party && tiers.length > 0 && (
        <InviteMemberDialog
          tiers={tiers}
          partyId={party.id}
          prefill={invitePrefill}
          onClose={() => setInviteOpen(false)}
        />
      )}

      {confirmRemoveRole && party && (
        <ConfirmDialog
          open
          onOpenChange={(nextOpen) => {
            if (!nextOpen) setConfirmRemoveRole(null);
          }}
          title={t("partyRemoveRoleQuestion")}
          description={t("partyRemoveRoleBody")}
          confirmLabel={t("partyRemoveRole")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={() => {
            const target = confirmRemoveRole;
            setConfirmRemoveRole(null);
            void removeRole.mutateAsync({ id: party.id, role: target });
          }}
        />
      )}

      {confirmDeactivateDetail && party && (
        <ConfirmDialog
          open
          onOpenChange={(nextOpen) => {
            if (!nextOpen) setConfirmDeactivateDetail(null);
          }}
          title={t("partyDeactivatePaymentDetailQuestion")}
          description={t("partyDeactivatePaymentDetailBody")}
          confirmLabel={t("deactivateConfirm")}
          cancelLabel={t("cancel")}
          variant="destructive"
          onConfirm={() => {
            const target = confirmDeactivateDetail;
            setConfirmDeactivateDetail(null);
            void deactivatePaymentDetail.mutateAsync({
              partyId: party.id,
              detailId: target.id,
            });
          }}
        />
      )}
    </>
  );
}
