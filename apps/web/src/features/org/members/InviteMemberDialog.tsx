"use client";

import type { MemberInviteInput } from "@falak/core/api/generated";
import {
  Field,
  FieldMessage,
  Input,
  Label,
  MsisdnInput,
  ProgressiveDialog,
  SegmentedControl,
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@manovaspace/ui";
import { useState } from "react";
import { StepSection } from "../../../components/wizards/StepContent";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { inviteTierHelpKey } from "../../../lib/invite-acceptance";
import {
  contactForDisplay,
  inviteLinkFor,
  isValidInviteEmail,
  type MemberTier,
  memberErrorKey,
  memberTierLabelKey,
  systemRoleLabelKey,
} from "../../../lib/members";
import { toE164IranMobile } from "../../../lib/phone";
import { useIamRoles } from "../api/iam";
import { useCreateMemberInvite } from "../api/members";
import {
  InviteLinkContent,
  type IssuedInvite,
  wizardLabels,
} from "./InviteLinkDialog";

export { InviteLinkDialog } from "./InviteLinkDialog";

/** Roles the invite form never offers: the tier and the admin roles cover them. */
const NOT_OFFERED_ROLES: ReadonlySet<string> = new Set([
  "owner",
  "admin",
  "developer",
]);

/** Values a resend or an edit starts from. The contact is what the invite was sent to. */
export type InvitePrefill = {
  channel: "phone" | "email";
  contact: string;
  tier: MemberTier;
  role: string;
};

/**
 * Invite a member by phone or email. The first step takes the contact, the tier
 * and, for a member, the Falak role (required); the second shows the link once.
 * Tiers offered are the ones the caller may grant. A member needs the caller to
 * read and assign roles, so the member tier is disabled otherwise, with the reason.
 */
export function InviteMemberDialog({
  tiers,
  onClose,
  prefill,
  partyId,
}: {
  tiers: readonly MemberTier[];
  onClose: () => void;
  prefill?: InvitePrefill;
  partyId?: string;
}) {
  const { locale, t } = useI18n();
  const create = useCreateMemberInvite();
  const [channel, setChannel] = useState<"phone" | "email">(
    prefill?.channel ?? "phone",
  );
  const [phone, setPhone] = useState(
    prefill?.channel === "phone" ? contactForDisplay(prefill.contact) : "",
  );
  const [email, setEmail] = useState(
    prefill?.channel === "email" ? prefill.contact : "",
  );
  const [tier, setTier] = useState<MemberTier>(
    prefill && tiers.includes(prefill.tier)
      ? prefill.tier
      : (tiers[0] ?? "member"),
  );
  const [role, setRole] = useState<string>(prefill?.role ?? "");
  const [formError, setFormError] = useState<string | null>(null);
  const [roleError, setRoleError] = useState(false);
  const [issued, setIssued] = useState<IssuedInvite | null>(null);
  // The access choice needs both: reading the roles and assigning them.
  const permissions = usePermissions();
  const canChooseRole =
    permissions.has("iam.roles.read") &&
    permissions.has("iam.assignments.manage");
  const roles = useIamRoles(canChooseRole);
  const assignableRoles = (roles.data ?? []).filter(
    (candidate) =>
      !NOT_OFFERED_ROLES.has(candidate.key) &&
      (candidate as { grantable?: boolean }).grantable !== false,
  );
  // A member cannot be invited without a role: the caller must be able to
  // choose one. While the roles load, the tier stays open.
  const memberBlocked =
    tiers.includes("member") &&
    (!canChooseRole ||
      (roles.isError && !roles.data) ||
      (roles.isSuccess && assignableRoles.length === 0));
  const memberOff = memberBlocked && tier === "member";
  // When the member tier is blocked, the first other tier the caller may use stands in.
  const activeTier: MemberTier = memberOff
    ? (tiers.find((candidate) => candidate !== "member") ?? tier)
    : tier;
  const showRoleChoice = activeTier === "member" && !memberBlocked;

  const submit = async () => {
    setFormError(null);
    let input: MemberInviteInput;
    let contact: string;
    if (activeTier === "member" && memberBlocked) {
      setFormError(t("inviteRoleNeedsAccess"));
      return;
    }
    if (channel === "phone") {
      const e164 = toE164IranMobile(phone);
      if (!e164) {
        setFormError(t("invitePhoneInvalid"));
        return;
      }
      contact = e164;
    } else {
      if (!isValidInviteEmail(email)) {
        setFormError(t("inviteEmailInvalid"));
        return;
      }
      contact = email.trim();
    }
    // A member's role is required; it is shown inline under the role field.
    if (activeTier === "member" && role === "") {
      setRoleError(true);
      return;
    }
    const roleFields = activeTier === "member" ? { role } : {};
    const partyFields = partyId ? { party_id: partyId } : {};
    input =
      channel === "phone"
        ? { phone: contact, tier: activeTier, ...roleFields, ...partyFields }
        : { email: contact, tier: activeTier, ...roleFields, ...partyFields };
    try {
      const created = await create.mutateAsync(input);
      setIssued({
        contact,
        link: inviteLinkFor(window.location.origin, created.invite_path),
      });
    } catch (cause) {
      setFormError(
        t(
          memberErrorKey(cause, {
            action: "invite",
            online: navigator.onLine,
          }),
        ),
      );
    }
  };

  const tierOptions = tiers.map((value) => ({
    value,
    label: t(memberTierLabelKey(value)),
    disabled: value === "member" && memberBlocked,
  }));

  return (
    <ProgressiveDialog
      open
      onClose={onClose}
      title={t("inviteMember")}
      steps={[
        { id: "contact", label: t("inviteStepContact") },
        { id: "link", label: t("inviteStepLink") },
      ]}
      stepIndex={issued ? 1 : 0}
      progress="segments"
      primaryAction={
        issued
          ? { label: t("inviteDone"), onClick: onClose }
          : {
              label: t("inviteSubmit"),
              onClick: () => void submit(),
              pending: create.isPending,
            }
      }
      error={issued ? null : formError}
      labels={wizardLabels(t)}
    >
      {issued ? (
        <StepSection title={t("inviteLinkReadyTitle")}>
          <InviteLinkContent contact={issued.contact} link={issued.link} />
        </StepSection>
      ) : (
        <StepSection title={t("inviteContactTitle")}>
          <div className="grid gap-5">
            <SegmentedControl
              aria-label={t("inviteContactPhone")}
              size="lg"
              options={[
                { value: "phone", label: t("inviteContactPhone") },
                { value: "email", label: t("inviteContactEmail") },
              ]}
              value={channel}
              onChange={(value) =>
                setChannel(value === "email" ? "email" : "phone")
              }
            />
            {channel === "phone" ? (
              <Field label={t("inviteContactPhone")} htmlFor="invite-phone">
                <MsisdnInput
                  id="invite-phone"
                  value={phone}
                  onValueChange={setPhone}
                  locale={locale}
                />
              </Field>
            ) : (
              <Field label={t("inviteContactEmail")} htmlFor="invite-email">
                <Input
                  id="invite-email"
                  type="email"
                  size="touch"
                  dir="ltr"
                  inputMode="email"
                  autoComplete="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                />
              </Field>
            )}
            <div className="grid gap-2">
              <p className="m-0 text-xs font-semibold text-muted-foreground">
                {t("inviteTierLabel")}
              </p>
              {tiers.length > 1 ? (
                <SegmentedControl
                  aria-label={t("inviteTierLabel")}
                  size="lg"
                  options={tierOptions}
                  value={activeTier}
                  onChange={(value) => {
                    const next = tiers.find((candidate) => candidate === value);
                    if (next) setTier(next);
                    setRoleError(false);
                  }}
                />
              ) : (
                <p className="m-0 text-sm text-foreground">
                  {t(memberTierLabelKey(activeTier))}
                </p>
              )}
              {memberBlocked && (
                <p className="m-0 text-xs text-muted-foreground">
                  {t("inviteRoleNeedsAccess")}
                </p>
              )}
              <p className="m-0 text-sm text-foreground">
                {t(inviteTierHelpKey(activeTier))}
              </p>
              {!tiers.includes("owner") && (
                <p className="m-0 text-xs text-muted-foreground">
                  {t("inviteOnlyMemberTier")}
                </p>
              )}
            </div>
            {showRoleChoice && (
              <div className="grid gap-1.5">
                <Label htmlFor="invite-access">{t("inviteAccessLabel")}</Label>
                <Select
                  value={role}
                  disabled={assignableRoles.length === 0}
                  onValueChange={(value: string) => {
                    setRole(value);
                    setRoleError(false);
                  }}
                >
                  <SelectTrigger
                    id="invite-access"
                    aria-invalid={roleError || undefined}
                    aria-describedby={
                      roleError ? "invite-access-error" : undefined
                    }
                    className="h-11 w-full text-sm rounded-lg border-border bg-card text-foreground"
                  >
                    <SelectValue placeholder={t("inviteRolePlaceholder")} />
                  </SelectTrigger>
                  <SelectContent>
                    {assignableRoles.map((candidate) => {
                      const labelKey = systemRoleLabelKey(candidate.key);
                      return (
                        <SelectItem key={candidate.key} value={candidate.key}>
                          {labelKey ? t(labelKey) : candidate.name}
                        </SelectItem>
                      );
                    })}
                  </SelectContent>
                </Select>
                {roleError ? (
                  <FieldMessage id="invite-access-error">
                    {t("memberErrorRoleRequired")}
                  </FieldMessage>
                ) : (
                  <p className="m-0 text-xs text-muted-foreground">
                    {t("inviteAccessHelp")}
                  </p>
                )}
              </div>
            )}
          </div>
        </StepSection>
      )}
    </ProgressiveDialog>
  );
}
