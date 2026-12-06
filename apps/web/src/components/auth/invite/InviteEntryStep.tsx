"use client";

import { Button, Field, FieldMessage, Input } from "@manovaspace/ui";
import type React from "react";
import { useI18n } from "../../../lib/i18n";
import { ERROR_ID } from "../../../lib/invite-page";
import { AuthShell } from "../AuthShell";
import type { InviteActions } from "./invite-actions";
import type { InviteShell } from "./types";
import type { InviteEntry } from "./use-invite-entry";

/** No token yet: the form takes a code or a pasted link. */
export function InviteEntryStep({
  shell,
  entry,
  actions,
}: {
  shell: InviteShell;
  entry: InviteEntry;
  actions: InviteActions;
}) {
  const { t } = useI18n();
  const { code, setCode, entryError, setEntryError, codeRef } = entry;

  return (
    <AuthShell
      tenant={shell.tenant}
      title={t("inviteEntryTitle")}
      footer={shell.footer}
      notice={shell.notice}
    >
      <form
        onSubmit={actions.submitCode}
        noValidate
        className="flex w-full flex-col gap-4"
      >
        <div className="space-y-1.5">
          <Field label={t("inviteEntryLabel")} htmlFor="invite-code">
            <Input
              id="invite-code"
              ref={codeRef}
              type="text"
              size="touch"
              name="invite-code"
              autoComplete="off"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              enterKeyHint="go"
              dir="ltr"
              value={code}
              onChange={(event: React.ChangeEvent<HTMLInputElement>) => {
                setCode(event.target.value);
                setEntryError(false);
              }}
              aria-invalid={entryError || undefined}
              aria-describedby={
                entryError ? `${ERROR_ID} invite-code-help` : "invite-code-help"
              }
            />
          </Field>
          <p
            id="invite-code-help"
            className="m-0 text-sm text-muted-foreground"
          >
            {t("inviteEntryHelp")}
          </p>
          {entryError && (
            <FieldMessage id={ERROR_ID} variant="error" role="alert">
              {t("inviteEntryEmpty")}
            </FieldMessage>
          )}
        </div>
        <Button type="submit" className="h-12 w-full font-bold">
          {t("continue")}
        </Button>
      </form>
    </AuthShell>
  );
}
