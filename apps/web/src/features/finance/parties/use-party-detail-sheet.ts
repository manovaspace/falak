import type {
  Party,
  PartyPaymentDetail,
  PartyPaymentDetailKind,
  PartyRole,
} from "@falak/core/api/generated";
import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import { useAuthState } from "../../../lib/auth";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { invitableTiers } from "../../../lib/members";
import {
  canInviteParty,
  canLinkPartyMember,
  canManagePartyPaymentDetails,
  canReadCurrentAccounts,
  canReadSensitivePartyFields,
  canWriteParties,
  formatPartySensitiveValue,
  validatePartyPaymentDetailInput,
  validatePartyRoleWindow,
} from "../../../lib/party-rules";
import { useCan } from "../../../shared/capabilities";
import { isNotFound } from "../../../shared/errors";
import { useSavedNotice } from "../../../shared/saved-notice";
import { type InvitePrefill, useMemberScan, useSelfMember } from "../../org";
import {
  useAddPartyPaymentDetail,
  useAddPartyRole,
  useDeactivatePartyPaymentDetail,
  useLinkPartyMember,
  usePartyDetail,
  usePartyPaymentDetails,
  useRemovePartyRole,
  useReplacePartyPaymentDetail,
  useUpdateParty,
} from "../api/parties";
import {
  buildInvitePrefill,
  memberPickerOptions,
} from "../model/party-detail-options";
import type { PartyDetailView } from "../party-detail-view";
import type { PartyFormValues } from "./PartyForm";

type PaymentDetailEditorState =
  | { mode: "closed" }
  | { mode: "add" }
  | { mode: "replace"; target: PartyPaymentDetail };

/** State, queries and handlers of the party detail sheet. */
export function usePartyDetailSheet({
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
  const { t, locale, localizeDigits } = useI18n();
  const router = useRouter();
  const auth = useAuthState();
  const can = useCan();

  const canWrite = canWriteParties(can);
  const canManagePaymentDetails = canManagePartyPaymentDetails(can);
  const canReadSensitive = canReadSensitivePartyFields(can);
  const canLink = canLinkPartyMember(can);
  const canInvite = canInviteParty(can);
  const canViewCurrentAccount = canReadCurrentAccounts(can);

  const detail = usePartyDetail(partyId ?? "", partyId !== null);
  const paymentDetailsQuery = usePartyPaymentDetails(
    partyId ?? "",
    true,
    partyId !== null,
  );
  const selfMember = useSelfMember(
    canInvite ? (auth.session?.subject ?? null) : null,
  );
  const tiers = invitableTiers(selfMember.data?.tier ?? null);

  const updateParty = useUpdateParty();
  const linkMember = useLinkPartyMember();
  const addRole = useAddPartyRole();
  const removeRole = useRemovePartyRole();
  const addPaymentDetail = useAddPartyPaymentDetail();
  const replacePaymentDetail = useReplacePartyPaymentDetail();
  const deactivatePaymentDetail = useDeactivatePartyPaymentDetail();
  const saved = useSavedNotice();

  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [editCanSave, setEditCanSave] = useState(false);
  const [statusSheetOpen, setStatusSheetOpen] = useState(false);

  const [linkPickerOpen, setLinkPickerOpen] = useState(false);
  const [linkQuery, setLinkQuery] = useState("");
  const memberScan = useMemberScan(
    linkPickerOpen && canLink ? linkQuery.trim() : null,
  );
  const [inviteOpen, setInviteOpen] = useState(false);

  const [addingRole, setAddingRole] = useState(false);
  const [roleValue, setRoleValue] = useState<PartyRole>("staff");
  const [roleSince, setRoleSince] = useState("");
  const [roleUntil, setRoleUntil] = useState("");
  const [roleErrorKey, setRoleErrorKey] = useState<MessageKey | null>(null);
  const [confirmRemoveRole, setConfirmRemoveRole] = useState<PartyRole | null>(
    null,
  );

  const [detailEditor, setDetailEditor] = useState<PaymentDetailEditorState>({
    mode: "closed",
  });
  const [detailKind, setDetailKind] = useState<PartyPaymentDetailKind>("card");
  const [detailVal, setDetailVal] = useState("");
  const [detailBankCode, setDetailBankCode] = useState("");
  const [detailHolderName, setDetailHolderName] = useState("");
  const [detailIsDefault, setDetailIsDefault] = useState(false);
  const [detailErrorKey, setDetailErrorKey] = useState<MessageKey | null>(null);
  const [confirmDeactivateDetail, setConfirmDeactivateDetail] =
    useState<PartyPaymentDetail | null>(null);

  const party: Party | undefined = detail.data ?? row;
  // The server names the actions it allows on this party; the permission check is the fallback for a row that does not.
  const canEditParty =
    party?.allowed_actions !== undefined
      ? party.allowed_actions.includes("edit")
      : canWrite;
  const paymentDetails =
    paymentDetailsQuery.data ?? party?.payment_details ?? [];
  const factsPending =
    party === undefined && partyId !== null && detail.isPending;
  const showFactsSkeleton = useDelayedLoading(factsPending, SKELETON_DELAY_MS);

  useEffect(() => {
    if (isNotFound(detail.error)) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  const handleClose = () => {
    setView({ kind: "detail" });
    setStatusSheetOpen(false);
    setAddingRole(false);
    setDetailEditor({ mode: "closed" });
    setLinkPickerOpen(false);
    setInviteOpen(false);
    onClose();
  };

  const saveEdit = async (input: PartyFormValues) => {
    if (!party) return;
    await updateParty.mutateAsync({
      id: party.id,
      input: {
        expected_version: party.version,
        ...input,
      },
    });
    setView({ kind: "detail" });
    saved.show(t("transactionSavedNotice"));
  };

  const saveStatus = async (isActive: boolean) => {
    if (!party) return;
    await updateParty.mutateAsync({
      id: party.id,
      input: {
        expected_version: party.version,
        is_active: isActive,
      },
    });
    setStatusSheetOpen(false);
    saved.show(
      t(
        isActive
          ? "partyStatusActivatedNotice"
          : "partyStatusDeactivatedNotice",
      ),
    );
  };

  const submitRole = async () => {
    if (!party || addRole.isPending) return;
    const err = validatePartyRoleWindow({
      role: roleValue,
      since: roleSince,
      until: roleUntil,
    });
    if (err.until) {
      setRoleErrorKey(err.until);
      return;
    }
    setRoleErrorKey(null);
    try {
      await addRole.mutateAsync({
        id: party.id,
        input: {
          role: roleValue,
          ...(roleSince ? { since: roleSince } : {}),
          ...(roleUntil ? { until: roleUntil } : {}),
        },
      });
      setAddingRole(false);
      setRoleSince("");
      setRoleUntil("");
      saved.show(t("transactionSavedNotice"));
    } catch {
      setRoleErrorKey("partySaveFailed");
    }
  };

  const openAddDetail = () => {
    setDetailKind("card");
    setDetailVal("");
    setDetailBankCode("");
    setDetailHolderName(party?.display_name ?? "");
    setDetailIsDefault(paymentDetails.length === 0);
    setDetailErrorKey(null);
    setDetailEditor({ mode: "add" });
  };

  const openReplaceDetail = (target: PartyPaymentDetail) => {
    setDetailKind(target.kind);
    setDetailVal("");
    setDetailBankCode(target.bank_code ?? "");
    setDetailHolderName(target.holder_name ?? party?.display_name ?? "");
    setDetailIsDefault(target.is_default);
    setDetailErrorKey(null);
    setDetailEditor({ mode: "replace", target });
  };

  const submitPaymentDetail = async () => {
    if (!party || detailEditor.mode === "closed") return;
    const err = validatePartyPaymentDetailInput({
      kind: detailKind,
      value: detailVal,
    });
    if (err.value) {
      setDetailErrorKey(err.value);
      return;
    }
    setDetailErrorKey(null);
    const payload = {
      kind: detailKind,
      value: detailVal.trim(),
      ...(detailBankCode.trim() ? { bank_code: detailBankCode.trim() } : {}),
      ...(detailHolderName.trim()
        ? { holder_name: detailHolderName.trim() }
        : {}),
      is_default: detailIsDefault,
    };
    try {
      if (detailEditor.mode === "replace") {
        await replacePaymentDetail.mutateAsync({
          partyId: party.id,
          detailId: detailEditor.target.id,
          input: payload,
        });
      } else {
        await addPaymentDetail.mutateAsync({
          id: party.id,
          input: payload,
        });
      }
      setDetailEditor({ mode: "closed" });
      saved.show(t("transactionSavedNotice"));
    } catch {
      setDetailErrorKey("partySaveFailed");
    }
  };

  const invitePrefill: InvitePrefill | undefined = useMemo(
    () => buildInvitePrefill(party, tiers),
    [party, tiers],
  );

  const memberOptions = useMemo(
    () => memberPickerOptions(memberScan.data ?? [], locale),
    [memberScan.data, locale],
  );

  const maskedNationalCode = formatPartySensitiveValue(
    party?.national_code,
    canReadSensitive,
  );
  const existingRoles = new Set((party?.roles ?? []).map((r) => r.role));
  const detailPending =
    addPaymentDetail.isPending || replacePaymentDetail.isPending;

  return {
    t,
    locale,
    localizeDigits,
    router,
    canWrite,
    canEditParty,
    canManagePaymentDetails,
    canReadSensitive,
    canLink,
    canInvite,
    canViewCurrentAccount,
    tiers,
    updateParty,
    linkMember,
    addRole,
    removeRole,
    deactivatePaymentDetail,
    replacePaymentDetail,
    addPaymentDetail,
    saved,
    view,
    setView,
    editCanSave,
    setEditCanSave,
    statusSheetOpen,
    setStatusSheetOpen,
    linkPickerOpen,
    setLinkPickerOpen,
    linkQuery,
    setLinkQuery,
    memberScan,
    inviteOpen,
    setInviteOpen,
    addingRole,
    setAddingRole,
    roleValue,
    setRoleValue,
    roleSince,
    setRoleSince,
    roleUntil,
    setRoleUntil,
    roleErrorKey,
    setRoleErrorKey,
    confirmRemoveRole,
    setConfirmRemoveRole,
    detailEditor,
    setDetailEditor,
    detailKind,
    setDetailKind,
    detailVal,
    setDetailVal,
    detailBankCode,
    setDetailBankCode,
    detailHolderName,
    setDetailHolderName,
    detailIsDefault,
    setDetailIsDefault,
    detailErrorKey,
    setDetailErrorKey,
    confirmDeactivateDetail,
    setConfirmDeactivateDetail,
    detail,
    party,
    paymentDetails,
    showFactsSkeleton,
    handleClose,
    saveEdit,
    saveStatus,
    submitRole,
    openAddDetail,
    openReplaceDetail,
    submitPaymentDetail,
    invitePrefill,
    memberOptions,
    maskedNationalCode,
    existingRoles,
    detailPending,
  };
}

export type PartyDetailSheetState = ReturnType<typeof usePartyDetailSheet>;
