"use client";

import {
  Button,
  Dialog,
  DialogContent,
  DialogTitle,
  Label,
} from "@manovaspace/ui";
import { useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { staffInviteTenantOwner } from "../../lib/api";
import { useI18n } from "../../lib/i18n";
import {
  staffOwnerContactError,
  staffReasonError,
  staffRequestError,
  staffWriteErrorKey,
} from "../../lib/staff-errors";
import {
  type InviteLink,
  inviteLinkFrom,
  type OwnerChannel,
  validateOwnerContact,
} from "../../lib/tenant-invites";
import { InviteLinkResult } from "./InviteLinkResult";
import { OwnerContactField } from "./OwnerContactField";

interface InviteOwnerDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  orgID: string;
}

/**
 * Invites another owner to an existing tenant. The invite link is held only in
 * `InviteOwnerForm` state; Radix unmounts that form on close, so it is gone then.
 */
export function InviteOwnerDialog({
  open,
  onOpenChange,
  orgID,
}: InviteOwnerDialogProps) {
  const { t } = useI18n();
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90dvh] overflow-y-auto p-5 sm:max-w-md">
        <DialogTitle className="text-lg font-bold text-foreground">
          {t("invite_owner_title")}
        </DialogTitle>
        {open && <InviteOwnerForm orgID={orgID} onOpenChange={onOpenChange} />}
      </DialogContent>
    </Dialog>
  );
}

type InviteResult = { channel: OwnerChannel; link: InviteLink | null };

function InviteOwnerForm({
  orgID,
  onOpenChange,
}: {
  orgID: string;
  onOpenChange: (open: boolean) => void;
}) {
  const { t } = useI18n();
  const queryClient = useQueryClient();

  const [channel, setChannel] = useState<OwnerChannel>("phone");
  const [contact, setContact] = useState("");
  const [reason, setReason] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [result, setResult] = useState<InviteResult | null>(null);

  const check = validateOwnerContact(channel, contact);
  const canSubmit = !submitting && reason.trim().length >= 3 && check.ok;

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (submitting) return;
    setError("");
    setSubmitting(true);
    try {
      const trimmedReason = reason.trim();
      if (trimmedReason.length < 3) {
        throw staffReasonError();
      }
      if (!check.ok) {
        throw staffOwnerContactError();
      }
      const res = await staffInviteTenantOwner({
        path: { id: orgID },
        body: { ...check.contact, reason: trimmedReason },
      });
      if (res.error || !res.data) {
        throw staffRequestError(res);
      }
      // The response carries the one-time invite secret. It goes to component state only.
      setResult({ channel, link: inviteLinkFrom(res.data) });
      queryClient.invalidateQueries({
        queryKey: ["staff", "tenant", orgID, "owners"],
      });
    } catch (err) {
      setError(t(staffWriteErrorKey(err)));
    } finally {
      setSubmitting(false);
    }
  };

  if (result) {
    return (
      <div className="flex flex-col gap-4 mt-2">
        <div className="flex flex-col gap-1">
          <p className="text-sm font-bold text-foreground">
            {t("owner_invited_title")}
          </p>
        </div>
        <InviteLinkResult channel={result.channel} link={result.link} />
        <div className="flex items-center justify-end gap-2 pt-2 border-t border-border">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onOpenChange(false)}
            className="min-h-11"
          >
            {t("close")}
          </Button>
        </div>
      </div>
    );
  }

  return (
    <form onSubmit={handleSubmit} className="flex flex-col gap-4 mt-2">
      <OwnerContactField
        idPrefix="invite-owner"
        channel={channel}
        onChannelChange={(next) => {
          setChannel(next);
          setContact("");
          setError("");
        }}
        value={contact}
        onValueChange={(next) => {
          setContact(next);
          setError("");
        }}
        check={check}
        showError={contact.trim().length > 0}
      />

      {/* Reason */}
      <div className="flex flex-col gap-1.5">
        <Label htmlFor="invite-owner-reason" className="text-xs font-semibold">
          {t("reason_label")} <span className="text-destructive">*</span>
        </Label>
        <textarea
          id="invite-owner-reason"
          rows={3}
          value={reason}
          onChange={(e) => {
            setReason(e.target.value);
            setError("");
          }}
          placeholder={t("reason_placeholder")}
          className="w-full rounded-md border border-input bg-background p-2.5 text-xs text-foreground focus:outline-none focus:ring-1 focus:ring-ring"
        />
        {error && <span className="text-xs text-destructive">{error}</span>}
      </div>

      <div className="flex items-center justify-end gap-2 pt-2 border-t border-border">
        <Button
          type="button"
          variant="outline"
          size="sm"
          onClick={() => onOpenChange(false)}
          className="min-h-11"
        >
          {t("cancel")}
        </Button>
        <Button
          type="submit"
          size="sm"
          disabled={!canSubmit}
          className="min-h-11"
        >
          {submitting ? t("creating_ellipsis") : t("invite_owner_submit")}
        </Button>
      </div>
    </form>
  );
}
