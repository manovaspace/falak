"use client";

import { OpsApiError } from "@falak/core";
import type {
  Party,
  PartyPaymentDetail,
  PartyPaymentDetailKind,
  PartyRole,
} from "@falak/core/api/generated";
import {
  Badge,
  Button,
  Checkbox,
  ConfirmDialog,
  EmptyState,
  Field,
  FieldMessage,
  Input,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../../components/loading/min-skeleton";
import { OptionalWheelDatePicker } from "../../../components/OptionalWheelDatePicker";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton } from "../../../components/ui";
import { EntityPickerSheet } from "../../../components/wizards/EntityPicker";
import { useAuthState, usePermissions } from "../../../lib/auth";
import { useMemberScan, useSelfMember } from "../../../lib/data/members";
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
} from "../../../lib/data/parties";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { invitableTiers, memberDisplayName } from "../../../lib/members";
import {
  canInviteParty,
  canLinkPartyMember,
  canManagePartyPaymentDetails,
  canReadCurrentAccounts,
  canReadSensitivePartyFields,
  canWriteParties,
  formatPartySensitiveValue,
  PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS,
  PARTY_PAYMENT_DETAIL_KINDS,
  PARTY_ROLE_LABEL_KEYS,
  PARTY_ROLES,
  validatePartyPaymentDetailInput,
  validatePartyRoleWindow,
} from "../../../lib/party-rules";
import { formatDateTime } from "../../../shared/format-date";
import { useSavedNotice } from "../../../shared/saved-notice";
import { InviteMemberDialog, type InvitePrefill } from "../../org";
import { PartyFormFooter } from "../expenses/ExpensePartyForms";
import { PartyFact } from "../PartyFact";
import { PartyFactsSkeleton } from "../PartyFactsSkeleton";
import { PartyStatusToggle } from "../PartyStatusToggle";
import { type PartyDetailView, showsPartyEditPen } from "../party-detail-view";
import { PartyForm, type PartyFormValues } from "./PartyForm";

const EDIT_FORM_ID = "party-edit-form";

type PaymentDetailEditorState =
  | { mode: "closed" }
  | { mode: "add" }
  | { mode: "replace"; target: PartyPaymentDetail };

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
  const { t, locale, localizeDigits } = useI18n();
  const router = useRouter();
  const auth = useAuthState();
  const permissions = usePermissions();

  const canWrite = canWriteParties(permissions);
  const canManagePaymentDetails = canManagePartyPaymentDetails(permissions);
  const canReadSensitive = canReadSensitivePartyFields(permissions);
  const canLink = canLinkPartyMember(permissions);
  const canInvite = canInviteParty(permissions);
  const canViewCurrentAccount = canReadCurrentAccounts(permissions);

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
  const [toggleFailed, setToggleFailed] = useState(false);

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
  const paymentDetails =
    paymentDetailsQuery.data ?? party?.payment_details ?? [];
  const factsPending =
    party === undefined && partyId !== null && detail.isPending;
  const showFactsSkeleton = useMinimumVisible(factsPending, MIN_SKELETON_MS);

  useEffect(() => {
    if (detail.error instanceof OpsApiError && detail.error.status === 404) {
      onMissing();
    }
  }, [detail.error, onMissing]);

  const handleClose = () => {
    setView({ kind: "detail" });
    setToggleFailed(false);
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
    saved.show(t("expenseSavedNotice"));
  };

  const toggleActive = (isActive: boolean) => {
    if (!party) return;
    setToggleFailed(false);
    updateParty
      .mutateAsync({
        id: party.id,
        input: {
          expected_version: party.version,
          is_active: isActive,
        },
      })
      .catch(() => setToggleFailed(true));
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
      saved.show(t("expenseSavedNotice"));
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
      saved.show(t("expenseSavedNotice"));
    } catch {
      setDetailErrorKey("partySaveFailed");
    }
  };

  const invitePrefill: InvitePrefill | undefined = useMemo(() => {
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
  }, [party, tiers]);

  const memberOptions = useMemo(
    () =>
      (memberScan.data ?? [])
        .filter((m) => m.status === "active")
        .map((member) => ({
          id: member.subject,
          label: memberDisplayName(member, locale),
          detail: member.phone ?? member.email ?? member.subject,
        })),
    [memberScan.data, locale],
  );

  const maskedNationalCode = formatPartySensitiveValue(
    party?.national_code,
    canReadSensitive,
  );
  const existingRoles = new Set((party?.roles ?? []).map((r) => r.role));
  const detailPending =
    addPaymentDetail.isPending || replacePaymentDetail.isPending;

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
          showsPartyEditPen(view, canWrite) ? (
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
                <div className="grid grid-cols-2 gap-3 text-xs">
                  <PartyFact label={t("partyKindLabel")}>
                    {party.kind === "organization"
                      ? t("partyKindOrganization")
                      : t("partyKindPerson")}
                  </PartyFact>
                  <PartyFact label={t("status")}>
                    {party.is_active ? t("active") : t("inactive")}
                  </PartyFact>
                  {(party.first_name || party.last_name) && (
                    <PartyFact
                      label={`${t("partyFirstName")} / ${t("partyLastName")}`}
                      className="col-span-2"
                    >
                      {[party.first_name, party.last_name]
                        .filter(Boolean)
                        .join(" ")}
                    </PartyFact>
                  )}
                  {party.mobile && (
                    <PartyFact label={t("partyMobile")} ltr>
                      {localizeDigits(party.mobile)}
                    </PartyFact>
                  )}
                  {party.email && (
                    <PartyFact label={t("partyEmail")} ltr>
                      {party.email}
                    </PartyFact>
                  )}
                  {maskedNationalCode && (
                    <PartyFact
                      label={t("partyNationalCode")}
                      ltr
                      className="col-span-2"
                    >
                      {localizeDigits(maskedNationalCode)}
                    </PartyFact>
                  )}
                  {party.legal_name && (
                    <PartyFact
                      label={t("partyLegalName")}
                      className="col-span-2"
                    >
                      {party.legal_name}
                    </PartyFact>
                  )}
                  {party.national_id && (
                    <PartyFact label={t("partyNationalId")} ltr>
                      {localizeDigits(party.national_id)}
                    </PartyFact>
                  )}
                  {party.economic_code && (
                    <PartyFact label={t("partyEconomicCode")} ltr>
                      {localizeDigits(party.economic_code)}
                    </PartyFact>
                  )}
                  {party.description && (
                    <PartyFact
                      label={t("partyDescription")}
                      className="col-span-2"
                    >
                      {party.description}
                    </PartyFact>
                  )}
                </div>

                {!canReadSensitive &&
                  (party.national_code || paymentDetails.length > 0) && (
                    <p className="m-0 text-xs text-muted-foreground">
                      {t("partySensitiveMaskedHint")}
                    </p>
                  )}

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

                <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
                  <h3 className="m-0 text-sm font-semibold text-foreground">
                    {t("partyMemberLinkTitle")}
                  </h3>
                  {party.user_subject ? (
                    <div className="flex flex-col gap-2">
                      <div>
                        <Badge variant="secondary">
                          {t("partyMemberLinked")}
                        </Badge>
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

                <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
                  <div className="flex items-center justify-between gap-2">
                    <h3 className="m-0 text-sm font-semibold text-foreground">
                      {t("partyRolesTitle")}
                    </h3>
                    {canWrite && !addingRole && (
                      <Button
                        type="button"
                        variant="outline"
                        size="touch"
                        onClick={() => {
                          const nextAvailable =
                            PARTY_ROLES.find((r) => !existingRoles.has(r)) ??
                            "staff";
                          setRoleValue(nextAvailable);
                          setRoleErrorKey(null);
                          setAddingRole(true);
                        }}
                      >
                        {t("partyAddRole")}
                      </Button>
                    )}
                  </div>

                  {(party.roles ?? []).length === 0 ? (
                    <p className="m-0 text-xs text-muted-foreground">
                      {t("partyRolesEmpty")}
                    </p>
                  ) : (
                    <div className="flex flex-col gap-2">
                      {(party.roles ?? []).map((item) => (
                        <div
                          key={item.id}
                          className="flex min-w-0 items-center justify-between gap-2 rounded-lg bg-muted/40 p-2.5"
                        >
                          <div className="flex min-w-0 flex-col gap-0.5">
                            <span className="text-sm font-medium text-foreground">
                              {t(PARTY_ROLE_LABEL_KEYS[item.role])}
                            </span>
                            {(item.since || item.until) && (
                              <span className="text-xs text-muted-foreground">
                                {[
                                  item.since
                                    ? formatDateTime(item.since, locale, {
                                        time: false,
                                        short: true,
                                      })
                                    : "",
                                  item.until
                                    ? formatDateTime(item.until, locale, {
                                        time: false,
                                        short: true,
                                      })
                                    : "",
                                ]
                                  .filter(Boolean)
                                  .join(" — ")}
                              </span>
                            )}
                          </div>
                          {canWrite && (
                            <Button
                              type="button"
                              variant="ghost"
                              size="touch"
                              disabled={removeRole.isPending}
                              onClick={() => setConfirmRemoveRole(item.role)}
                            >
                              {t("partyRemoveRole")}
                            </Button>
                          )}
                        </div>
                      ))}
                    </div>
                  )}

                  {canWrite && addingRole && (
                    <div className="flex flex-col gap-3 rounded-lg border border-border p-3">
                      <Field
                        label={t("partyRolesTitle")}
                        htmlFor="party-role-select"
                      >
                        <Select
                          value={roleValue}
                          onValueChange={(value) =>
                            setRoleValue(value as PartyRole)
                          }
                        >
                          <SelectTrigger
                            id="party-role-select"
                            size="touch"
                            className="w-full"
                          >
                            <SelectValue />
                          </SelectTrigger>
                          <SelectContent>
                            {PARTY_ROLES.map((r) => (
                              <SelectItem key={r} value={r}>
                                {t(PARTY_ROLE_LABEL_KEYS[r])}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                      </Field>
                      <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                        <Field label={t("partyRoleSince")}>
                          <OptionalWheelDatePicker
                            value={roleSince}
                            onChange={setRoleSince}
                            placeholder={t("partyRoleSince")}
                            className="touch-target-field"
                          />
                        </Field>
                        <Field label={t("partyRoleUntil")}>
                          <OptionalWheelDatePicker
                            value={roleUntil}
                            onChange={setRoleUntil}
                            placeholder={t("partyRoleUntil")}
                            className="touch-target-field"
                          />
                        </Field>
                      </div>
                      {roleErrorKey && (
                        <FieldMessage variant="error" role="alert">
                          {t(roleErrorKey)}
                        </FieldMessage>
                      )}
                      <div className="flex flex-wrap gap-2">
                        <Button
                          type="button"
                          variant="secondary"
                          size="touch"
                          onClick={() => {
                            setAddingRole(false);
                            setRoleErrorKey(null);
                          }}
                        >
                          {t("cancel")}
                        </Button>
                        <Button
                          type="button"
                          size="touch"
                          disabled={addRole.isPending}
                          onClick={() => void submitRole()}
                        >
                          {t("save")}
                        </Button>
                      </div>
                    </div>
                  )}
                </section>

                <section className="flex flex-col gap-3 rounded-xl border border-border p-3">
                  <div className="flex items-center justify-between gap-2">
                    <h3 className="m-0 text-sm font-semibold text-foreground">
                      {t("partyPaymentDetailsTitle")}
                    </h3>
                    {canManagePaymentDetails &&
                      detailEditor.mode === "closed" && (
                        <Button
                          type="button"
                          variant="outline"
                          size="touch"
                          onClick={openAddDetail}
                        >
                          {t("partyAddPaymentDetail")}
                        </Button>
                      )}
                  </div>

                  <p className="m-0 text-xs text-muted-foreground">
                    {t("partyPaymentDetailsReadOnlyHint")}
                  </p>

                  {paymentDetails.length === 0 ? (
                    <EmptyState title={t("partyPaymentDetailsEmpty")} />
                  ) : (
                    <div className="flex flex-col gap-2">
                      {paymentDetails.map((item) => (
                        <div
                          key={item.id}
                          className="flex flex-col gap-2 rounded-lg bg-muted/40 p-2.5"
                        >
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <div className="flex flex-wrap items-center gap-1.5">
                              <span className="text-xs font-medium text-muted-foreground">
                                {t(
                                  PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS[
                                    item.kind
                                  ],
                                )}
                              </span>
                              {item.is_default && (
                                <Badge variant="secondary">
                                  {t("partyDetailDefaultBadge")}
                                </Badge>
                              )}
                              {!item.is_active && (
                                <Badge variant="secondary">
                                  {t("inactive")}
                                </Badge>
                              )}
                            </div>
                            {canManagePaymentDetails && item.is_active && (
                              <div className="flex flex-wrap gap-1.5">
                                <Button
                                  type="button"
                                  variant="outline"
                                  size="touch"
                                  onClick={() => openReplaceDetail(item)}
                                >
                                  {t("partyReplacePaymentDetail")}
                                </Button>
                                <Button
                                  type="button"
                                  variant="ghost"
                                  size="touch"
                                  disabled={deactivatePaymentDetail.isPending}
                                  onClick={() =>
                                    setConfirmDeactivateDetail(item)
                                  }
                                >
                                  {t("partyDeactivatePaymentDetail")}
                                </Button>
                              </div>
                            )}
                          </div>
                          <span
                            dir="ltr"
                            className="break-all text-sm font-semibold text-foreground tabular-nums"
                          >
                            {localizeDigits(
                              formatPartySensitiveValue(
                                item.value,
                                canReadSensitive,
                              ),
                            )}
                          </span>
                          {(item.holder_name || item.bank_code) && (
                            <span className="text-xs text-muted-foreground">
                              {[item.holder_name, item.bank_code]
                                .filter(Boolean)
                                .join(" · ")}
                            </span>
                          )}
                        </div>
                      ))}
                    </div>
                  )}

                  {canManagePaymentDetails &&
                    detailEditor.mode !== "closed" && (
                      <div className="flex flex-col gap-3 rounded-lg border border-border p-3">
                        <Field
                          label={t("partyDetailKindLabel")}
                          htmlFor="party-detail-kind"
                        >
                          <Select
                            value={detailKind}
                            onValueChange={(value) =>
                              setDetailKind(value as PartyPaymentDetailKind)
                            }
                          >
                            <SelectTrigger
                              id="party-detail-kind"
                              size="touch"
                              className="w-full"
                            >
                              <SelectValue />
                            </SelectTrigger>
                            <SelectContent>
                              {PARTY_PAYMENT_DETAIL_KINDS.map((k) => (
                                <SelectItem key={k} value={k}>
                                  {t(PARTY_PAYMENT_DETAIL_KIND_LABEL_KEYS[k])}
                                </SelectItem>
                              ))}
                            </SelectContent>
                          </Select>
                        </Field>

                        <Field
                          label={t("partyDetailValueLabel")}
                          htmlFor="party-detail-value"
                          required
                        >
                          <Input
                            id="party-detail-value"
                            type="text"
                            size="touch"
                            dir="ltr"
                            value={detailVal}
                            onChange={(event) =>
                              setDetailVal(event.target.value)
                            }
                            required
                          />
                        </Field>

                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
                          <Field
                            label={t("partyDetailHolderNameLabel")}
                            htmlFor="party-detail-holder"
                          >
                            <Input
                              id="party-detail-holder"
                              type="text"
                              size="touch"
                              value={detailHolderName}
                              onChange={(event) =>
                                setDetailHolderName(event.target.value)
                              }
                            />
                          </Field>
                          <Field
                            label={t("partyDetailBankCodeLabel")}
                            htmlFor="party-detail-bank-code"
                          >
                            <Input
                              id="party-detail-bank-code"
                              type="text"
                              size="touch"
                              dir="ltr"
                              value={detailBankCode}
                              onChange={(event) =>
                                setDetailBankCode(event.target.value)
                              }
                            />
                          </Field>
                        </div>

                        <div className="flex items-center gap-3">
                          <Checkbox
                            id="party-detail-default"
                            checked={detailIsDefault}
                            onCheckedChange={(checked) =>
                              setDetailIsDefault(checked === true)
                            }
                          />
                          <label
                            htmlFor="party-detail-default"
                            className="cursor-pointer text-sm text-foreground"
                          >
                            {t("partyDetailIsDefaultLabel")}
                          </label>
                        </div>

                        {detailErrorKey && (
                          <FieldMessage variant="error" role="alert">
                            {t(detailErrorKey)}
                          </FieldMessage>
                        )}

                        <div className="flex flex-wrap gap-2">
                          <Button
                            type="button"
                            variant="secondary"
                            size="touch"
                            onClick={() => {
                              setDetailEditor({ mode: "closed" });
                              setDetailErrorKey(null);
                            }}
                          >
                            {t("cancel")}
                          </Button>
                          <Button
                            type="button"
                            size="touch"
                            disabled={detailPending}
                            onClick={() => void submitPaymentDetail()}
                          >
                            {t("save")}
                          </Button>
                        </div>
                      </div>
                    )}
                </section>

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
              saved.show(t("expenseSavedNotice"));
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
