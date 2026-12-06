"use client";

import {
  Button,
  Field,
  FieldMessage,
  Input,
  ProgressiveDialog,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import { StepSection } from "../../../components/wizards/StepContent";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import { contactText } from "../../../lib/members";

export type IssuedInvite = { contact: string; link: string | null };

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
    contactText(contact, localizeDigits),
  );

  return (
    <div className="grid gap-4">
      <p className="m-0 text-sm text-foreground">{sendTo}</p>
      <Field label={t("inviteLinkField")} htmlFor="invite-link-field">
        <Input
          id="invite-link-field"
          ref={fieldRef}
          size="touch"
          dir="ltr"
          readOnly
          value={link}
          onFocus={(event) => event.currentTarget.select()}
        />
      </Field>
      <div className="flex flex-wrap gap-2">
        <Button type="button" size="touch" onClick={() => void copy()}>
          {t("inviteLinkCopy")}
        </Button>
        {canShare && (
          <Button
            type="button"
            variant="secondary"
            size="touch"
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

export function wizardLabels(t: (key: MessageKey) => string) {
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
