"use client";

import type { MemberInviteInput } from "@falak/core/api/generated";
import {
  Button,
  FieldMessage,
  Input,
  Label,
  MsisdnInput,
  ProgressiveDialog,
  SegmentedControl,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import { useCreateMemberInvite } from "../../lib/data/members";
import { type MessageKey, useI18n } from "../../lib/i18n";
import {
  contactForDisplay,
  inviteLinkFor,
  isValidInviteEmail,
  type MemberTier,
  memberErrorKey,
  memberTierLabelKey,
} from "../../lib/members";
import { toE164IranMobile } from "../../lib/phone";
import { StepSection } from "../wizards/StepContent";

type IssuedInvite = { contact: string; link: string | null };

/**
 * The link, shown once, with copy and (where the device has it) share. The
 * token lives only in this component's state; it is never stored or logged.
 */
export function InviteLinkContent({
  contact,
  link,
}: {
  contact: string;
  link: string | null;
}) {
  const { localizeDigits, t } = useI18n();
  const fieldRef = useRef<HTMLInputElement>(null);
  const [copyState, setCopyState] = useState<"idle" | "copied" | "selected">(
    "idle",
  );

  if (!link) return <FieldMessage>{t("inviteLinkUnavailable")}</FieldMessage>;

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(link);
      setCopyState("copied");
    } catch {
      // Clipboard access is blocked here: select the text so it can be copied by hand.
      fieldRef.current?.focus();
      fieldRef.current?.select();
      setCopyState("selected");
    }
  };

  const share = async () => {
    try {
      await navigator.share({ url: link, title: t("inviteMember") });
    } catch {
      // A dismissed share sheet rejects; there is nothing to report.
    }
  };

  const canShare =
    typeof navigator !== "undefined" && typeof navigator.share === "function";
  const sendTo = t("inviteLinkSendTo").replace(
    "{contact}",
    localizeDigits(contactForDisplay(contact)),
  );

  return (
    <div className="grid gap-4">
      <p className="m-0 text-sm text-foreground">{sendTo}</p>
      <div className="grid gap-1.5">
        <Label htmlFor="invite-link-field">{t("inviteLinkField")}</Label>
        <Input
          id="invite-link-field"
          ref={fieldRef}
          dir="ltr"
          readOnly
          value={link}
          className="h-11 text-sm"
          onFocus={(event) => event.currentTarget.select()}
        />
      </div>
      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          className="touch-target"
          onClick={() => void copy()}
        >
          {t("inviteLinkCopy")}
        </Button>
        {canShare && (
          <Button
            type="button"
            variant="secondary"
            className="touch-target"
            onClick={() => void share()}
          >
            {t("inviteLinkShare")}
          </Button>
        )}
      </div>
      <p role="status" className="m-0 text-xs text-foreground">
        {copyState === "copied"
          ? t("inviteLinkCopied")
          : copyState === "selected"
            ? t("inviteLinkSelected")
            : ""}
      </p>
      <p className="m-0 text-xs text-muted-foreground">
        {t("inviteLinkValidity")}
      </p>
      <p className="m-0 text-xs text-muted-foreground">
        {t("inviteLinkShownOnce")}
      </p>
    </div>
  );
}

function wizardLabels(t: (key: MessageKey) => string) {
  return { close: t("close"), back: t("back"), steps: t("wizardSteps") };
}

/** Shows an invite link that was just created again, for resend. */
export function InviteLinkDialog({
  contact,
  link,
  onClose,
}: {
  contact: string;
  link: string | null;
  onClose: () => void;
}) {
  const { t } = useI18n();
  return (
    <ProgressiveDialog
      open
      onClose={onClose}
      title={t("inviteMember")}
      steps={[{ id: "link", label: t("inviteStepLink") }]}
      stepIndex={0}
      primaryAction={{ label: t("inviteDone"), onClick: onClose }}
      labels={wizardLabels(t)}
    >
      <StepSection title={t("inviteLinkReadyTitle")}>
        <InviteLinkContent contact={contact} link={link} />
      </StepSection>
    </ProgressiveDialog>
  );
}

/**
 * Invite a member by phone or email. The first step takes the contact and the
 * tier; the second shows the link once. Tiers offered are the ones the caller
 * may grant.
 */
export function InviteMemberDialog({
  tiers,
  onClose,
}: {
  tiers: readonly MemberTier[];
  onClose: () => void;
}) {
  const { locale, t } = useI18n();
  const create = useCreateMemberInvite();
  const [channel, setChannel] = useState<"phone" | "email">("phone");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [tier, setTier] = useState<MemberTier>(tiers[0] ?? "member");
  const [formError, setFormError] = useState<string | null>(null);
  const [issued, setIssued] = useState<IssuedInvite | null>(null);

  const submit = async () => {
    setFormError(null);
    let input: MemberInviteInput;
    let contact: string;
    if (channel === "phone") {
      const e164 = toE164IranMobile(phone);
      if (!e164) {
        setFormError(t("invitePhoneInvalid"));
        return;
      }
      input = { phone: e164, tier };
      contact = e164;
    } else {
      if (!isValidInviteEmail(email)) {
        setFormError(t("inviteEmailInvalid"));
        return;
      }
      const address = email.trim();
      input = { email: address, tier };
      contact = address;
    }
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
              <div className="grid gap-1.5">
                <Label htmlFor="invite-phone">{t("inviteContactPhone")}</Label>
                <MsisdnInput
                  id="invite-phone"
                  value={phone}
                  onValueChange={setPhone}
                  locale={locale}
                />
              </div>
            ) : (
              <div className="grid gap-1.5">
                <Label htmlFor="invite-email">{t("inviteContactEmail")}</Label>
                <Input
                  id="invite-email"
                  type="email"
                  dir="ltr"
                  inputMode="email"
                  autoComplete="email"
                  value={email}
                  onChange={(event) => setEmail(event.target.value)}
                />
              </div>
            )}
            <div className="grid gap-2">
              <p className="m-0 text-xs font-semibold text-muted-foreground">
                {t("inviteTierLabel")}
              </p>
              {tiers.length > 1 ? (
                <SegmentedControl
                  aria-label={t("inviteTierLabel")}
                  options={tierOptions}
                  value={tier}
                  onChange={(value) => {
                    const next = tiers.find((candidate) => candidate === value);
                    if (next) setTier(next);
                  }}
                />
              ) : (
                <p className="m-0 text-sm text-foreground">
                  {t(memberTierLabelKey(tier))}
                </p>
              )}
              {!tiers.includes("owner") && (
                <p className="m-0 text-xs text-muted-foreground">
                  {t("inviteOnlyMemberTier")}
                </p>
              )}
            </div>
          </div>
        </StepSection>
      )}
    </ProgressiveDialog>
  );
}
