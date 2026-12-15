"use client";

import type {
  MemberInvite,
  MemberInviteInput,
} from "@falak/core/api/generated";
import { Button, FieldMessage, Row, RowList, Skeleton } from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { useDialog } from "../../../components/Dialog";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { type MessageKey, useI18n } from "../../../lib/i18n";
import {
  contactText,
  inviteContact,
  inviteLinkFor,
  inviteState,
  inviteTier,
  isPendingInvite,
  type MemberTier,
  memberErrorKey,
  memberTierLabelKey,
  resendNeedsRole,
  sortPendingInvites,
  systemRoleLabelKey,
} from "../../../lib/members";
import {
  useCreateMemberInvite,
  useMemberInvites,
  useRevokeMemberInvite,
} from "../api/members";
import {
  InviteLinkDialog,
  InviteMemberDialog,
  type InvitePrefill,
} from "./InviteMemberDialog";

/** A role key's label: the translated copy for a system role, the key otherwise. */
function roleLabel(role: string, t: (key: MessageKey) => string): string {
  const labelKey = systemRoleLabelKey(role);
  return labelKey ? t(labelKey) : role;
}

/**
 * Invitations still waiting, with resend (which rotates the link) and revoke.
 * Shown to owners and admins only, since the list is theirs to manage.
 */
export function PendingInvites({
  canManage,
  tiers,
}: {
  canManage: boolean;
  /** The tiers the caller may invite with; a resend that needs a role opens the form with them. */
  tiers: readonly MemberTier[];
}) {
  const { localizeDigits, t } = useI18n();
  const { confirm } = useDialog();
  const invites = useMemberInvites(canManage);
  const resend = useCreateMemberInvite();
  const revoke = useRevokeMemberInvite();
  const [notice, setNotice] = useState<string | null>(null);
  const [issued, setIssued] = useState<{
    contact: string;
    link: string | null;
  } | null>(null);
  // A member invitation with no stored role is resent through the form, so the role is chosen first.
  const [editing, setEditing] = useState<InvitePrefill | null>(null);
  const pending = useMemo(
    () => sortPendingInvites((invites.data ?? []).filter(isPendingInvite)),
    [invites.data],
  );
  const busy = resend.isPending || revoke.isPending;

  if (!canManage) return null;

  const resendInvite = async (invite: MemberInvite) => {
    setNotice(null);
    if (resendNeedsRole(invite)) {
      setEditing({
        channel: invite.phone ? "phone" : "email",
        contact: inviteContact(invite),
        tier: inviteTier(invite),
        role: "",
      });
      return;
    }
    const tier = inviteTier(invite);
    // A resend keeps the access the invitation was made with.
    const roleFields =
      tier === "member" && invite.role ? { role: invite.role } : {};
    const input: MemberInviteInput = invite.phone
      ? { phone: invite.phone, tier, ...roleFields }
      : { email: invite.email ?? "", tier, ...roleFields };
    try {
      const created = await resend.mutateAsync(input);
      setIssued({
        contact: inviteContact(invite),
        link: inviteLinkFor(window.location.origin, created.invite_path),
      });
    } catch (cause) {
      setNotice(
        t(
          memberErrorKey(cause, {
            action: "resend",
            online: navigator.onLine,
          }),
        ),
      );
    }
  };

  const revokeInvite = async (invite: MemberInvite) => {
    setNotice(null);
    const confirmed = await confirm({
      title: t("inviteRevokeTitle"),
      body: t("inviteRevokeBody").replace(
        "{contact}",
        contactText(inviteContact(invite), localizeDigits),
      ),
      confirmLabel: t("inviteRevokeConfirm"),
      tone: "danger",
    });
    if (!confirmed) return;
    try {
      await revoke.mutateAsync(invite.id);
    } catch (cause) {
      setNotice(
        t(
          memberErrorKey(cause, {
            action: "revoke",
            online: navigator.onLine,
          }),
        ),
      );
    }
  };

  return (
    <section aria-labelledby="pending-invites-title" className="grid gap-2">
      <h2
        id="pending-invites-title"
        className="m-0 text-sm font-semibold text-foreground"
      >
        {t("pendingInvitesTitle")}
      </h2>
      {invites.isPending ? (
        <RowList variant="inset" gutter="md" aria-busy="true">
          <Row>
            <div className="grid gap-1 py-1">
              <div className="flex h-4 w-36">
                <Skeleton className="w-full" />
              </div>
              <div className="flex h-3 w-20">
                <Skeleton className="w-full" />
              </div>
            </div>
          </Row>
          <Row>
            <div className="grid gap-1 py-1">
              <div className="flex h-4 w-36">
                <Skeleton className="w-full" />
              </div>
              <div className="flex h-3 w-20">
                <Skeleton className="w-full" />
              </div>
            </div>
          </Row>
        </RowList>
      ) : invites.isError ? (
        <InlineLoadError
          message={t(
            memberErrorKey(invites.error, {
              action: "list",
              online: navigator.onLine,
            }),
          )}
          onRetry={() => void invites.refetch()}
        />
      ) : pending.length === 0 ? (
        <p className="m-0 text-sm text-muted-foreground">
          {t("pendingInvitesEmpty")}
        </p>
      ) : (
        <RowList variant="inset" gutter="md">
          {pending.map((invite) => (
            <Row key={invite.id}>
              <div className="flex w-full flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <div className="grid min-w-0 gap-0.5">
                  <span
                    dir="ltr"
                    className="max-w-full justify-self-start truncate text-sm font-semibold text-foreground"
                  >
                    {contactText(inviteContact(invite), localizeDigits)}
                  </span>
                  <span className="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
                    {t(memberTierLabelKey(inviteTier(invite)))}
                    {invite.role && (
                      <ToneBadge tone="neutral">
                        {roleLabel(invite.role, t)}
                      </ToneBadge>
                    )}
                    {inviteState(invite) === "expired" && (
                      <ToneBadge tone="warning">{t("inviteExpired")}</ToneBadge>
                    )}
                  </span>
                </div>
                <div className="flex shrink-0 gap-2">
                  <Button
                    type="button"
                    variant="secondary"
                    size="touch"
                    className="px-3 text-xs"
                    disabled={busy}
                    onClick={() => void resendInvite(invite)}
                  >
                    {t("inviteResend")}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="touch"
                    className="px-3 text-xs text-destructive"
                    disabled={busy}
                    onClick={() => void revokeInvite(invite)}
                  >
                    {t("inviteRevoke")}
                  </Button>
                </div>
              </div>
            </Row>
          ))}
        </RowList>
      )}
      {notice && <FieldMessage>{notice}</FieldMessage>}
      {editing && (
        <InviteMemberDialog
          tiers={tiers}
          prefill={editing}
          onClose={() => setEditing(null)}
        />
      )}
      {issued && (
        <InviteLinkDialog
          contact={issued.contact}
          link={issued.link}
          onClose={() => setIssued(null)}
        />
      )}
    </section>
  );
}
