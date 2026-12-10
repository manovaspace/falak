"use client";

import { Button, FieldMessage, Skeleton } from "@manovaspace/ui";
import { useI18n } from "../../../lib/i18n";
import type { InviteState } from "../../../lib/invite-page";
import { ERROR_ID, previewFailureKey } from "../../../lib/invite-page";
import { AuthShell } from "../AuthShell";
import type { InviteActions } from "./invite-actions";
import type { InviteShell } from "./types";
import type { InviteEntry } from "./use-invite-entry";

/** The preview is on its way: the skeleton with the checking line. */
export function InviteChecking({ shell }: { shell: InviteShell }) {
  const { t } = useI18n();
  return (
    <AuthShell
      tenant={shell.tenant}
      title={t("inviteEntryTitle")}
      description={<span role="status">{t("inviteChecking")}</span>}
      footer={shell.footer}
      notice={shell.notice}
    >
      <div className="grid w-full gap-3" aria-hidden="true">
        <Skeleton className="h-12 w-full" />
        <Skeleton className="h-4 w-3/4" />
        <Skeleton className="h-12 w-full" />
      </div>
    </AuthShell>
  );
}

/** The preview failed: the reason, a retry where it can help, and another code. */
export function InviteFailed({
  shell,
  invite,
  entry,
  actions,
}: {
  shell: InviteShell;
  invite: Extract<InviteState, { kind: "failed" }>;
  entry: InviteEntry;
  actions: InviteActions;
}) {
  const { t } = useI18n();
  const retryable = invite.reason !== "invalid";
  return (
    <AuthShell
      tenant={shell.tenant}
      title={t("inviteEntryTitle")}
      footer={shell.footer}
      notice={shell.notice}
    >
      <div className="flex w-full flex-col gap-4">
        <FieldMessage id={ERROR_ID} variant="error" role="alert">
          {t(previewFailureKey(invite.reason))}
        </FieldMessage>
        {retryable && (
          <Button
            type="button"
            variant="secondary"
            size="touch"
            className="w-full"
            onClick={() => entry.runPreview(invite.token)}
          >
            {t("inviteRetry")}
          </Button>
        )}
        <Button
          type="button"
          variant="ghost"
          size="touch"
          className="w-full"
          onClick={actions.chooseAnotherCode}
        >
          {t("inviteUseAnotherCode")}
        </Button>
      </div>
    </AuthShell>
  );
}
