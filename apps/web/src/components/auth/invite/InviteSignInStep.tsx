"use client";

import { Button } from "@manovaspace/ui";
import type { FormEvent, ReactNode } from "react";
import { useI18n } from "../../../lib/i18n";
import { ERROR_ID } from "../../../lib/invite-page";
import {
  FormMsisdnField,
  FormPasswordField,
  FormRootError,
  FormTextField,
} from "../../forms";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { AuthShell } from "../AuthShell";
import type { InviteActions } from "./invite-actions";
import type { InviteShell } from "./types";
import type { InviteForms } from "./use-invite-forms";

/** An existing account signs in to accept the invitation. */
export function InviteSignInStep({
  shell,
  title,
  description,
  google,
  channel,
  token,
  forms,
  actions,
}: {
  shell: InviteShell;
  title: string;
  description: ReactNode;
  google: ReactNode;
  channel: "phone" | "email";
  token: string;
  forms: InviteForms;
  actions: InviteActions;
}) {
  const { t, locale } = useI18n();
  const { signIn, submitting } = forms;
  const isPhone = channel === "phone";
  const handleSubmit = signIn.submit(async (values) => {
    await actions.signInAsExisting(values, channel, token);
  });

  return (
    <AuthShell
      tenant={shell.tenant}
      title={title}
      description={description}
      footer={shell.footer}
      notice={shell.notice}
    >
      <div className="flex w-full flex-col gap-4">
        {google}
        <form
          onSubmit={(event: FormEvent<HTMLFormElement>) => {
            event.preventDefault();
            if (submitting) return;
            void handleSubmit(event);
          }}
          noValidate
          className="flex w-full flex-col gap-4"
        >
          <p className="m-0 text-sm text-muted-foreground">
            {t("inviteSignInHint")}
          </p>
          {isPhone ? (
            <FormMsisdnField
              control={signIn.form.control}
              name="identifier"
              id="invite-identifier"
              label={t("phone")}
              autoComplete="username"
              enterKeyHint="next"
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              className="block gap-0 space-y-1.5"
            />
          ) : (
            <FormTextField
              control={signIn.form.control}
              name="identifier"
              id="invite-identifier"
              label={t("inviteEmailLabel")}
              type="email"
              size="touch"
              autoComplete="username"
              autoCapitalize="none"
              autoCorrect="off"
              spellCheck={false}
              enterKeyHint="next"
              dir="ltr"
            />
          )}
          <FormPasswordField
            control={signIn.form.control}
            name="password"
            id="invite-password"
            label={t("password")}
            autoComplete="current-password"
            className="block gap-0 space-y-1.5"
          />
          <FormRootError control={signIn.form.control} id={ERROR_ID} />
          <Button
            type="submit"
            size="touch"
            className="w-full"
            disabled={submitting}
            aria-busy={submitting || undefined}
          >
            {submitting && (
              <LoadingSpinner size="sm" tone="inverse" className="me-2" />
            )}
            {t("inviteSignInSubmit")}
          </Button>
        </form>
      </div>
    </AuthShell>
  );
}
