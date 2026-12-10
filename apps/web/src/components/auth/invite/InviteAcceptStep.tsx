"use client";

import { Button } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { useI18n } from "../../../lib/i18n";
import { ERROR_ID } from "../../../lib/invite-page";
import { FormRootError } from "../../forms";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { AuthShell } from "../AuthShell";
import type { InviteActions } from "./invite-actions";
import type { InviteShell } from "./types";
import type { InviteForms } from "./use-invite-forms";

/** A signed-in person accepts the invitation as the account they are on. */
export function InviteAcceptStep({
  shell,
  title,
  description,
  displayName,
  forms,
  actions,
}: {
  shell: InviteShell;
  title: string;
  description: ReactNode;
  displayName: string;
  forms: InviteForms;
  actions: InviteActions;
}) {
  const { t } = useI18n();
  const { accept, submitting } = forms;

  return (
    <AuthShell
      tenant={shell.tenant}
      title={title}
      description={description}
      footer={shell.footer}
      notice={shell.notice}
    >
      <div className="flex w-full flex-col gap-3">
        <FormRootError control={accept.form.control} id={ERROR_ID} />
        <Button
          type="button"
          size="touch"
          className="w-full"
          disabled={submitting}
          aria-busy={submitting || undefined}
          onClick={() => void actions.acceptAsSignedIn()}
        >
          {submitting && (
            <LoadingSpinner size="sm" tone="inverse" className="me-2" />
          )}
          {displayName
            ? t("inviteAcceptAs").replace("{name}", displayName)
            : t("inviteAccept")}
        </Button>
        <Button
          type="button"
          variant="outline"
          size="touch"
          className="w-full"
          disabled={submitting}
          onClick={() => void actions.switchAccount()}
        >
          {t("inviteUseAnother")}
        </Button>
      </div>
    </AuthShell>
  );
}
