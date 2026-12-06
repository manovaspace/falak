"use client";

import {
  Button,
  Field,
  FieldMessage,
  Input,
  MsisdnInput,
} from "@manovaspace/ui";
import type React from "react";
import type { ReactNode } from "react";
import { useI18n } from "../../../lib/i18n";
import {
  ERROR_ID,
  type FieldName,
  fieldErrorId,
} from "../../../lib/invite-page";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { AuthShell } from "../AuthShell";
import { PasswordField } from "../PasswordField";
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
  const {
    identifier,
    setIdentifier,
    password,
    setPassword,
    fieldError,
    setFieldError,
    submitting,
    identifierRef,
    passwordRef,
  } = forms;
  const isPhone = channel === "phone";
  const errorText = fieldError ? t(fieldError.key) : null;
  const errorOn = (field: FieldName) => fieldErrorId(fieldError, field);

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
          onSubmit={(event) =>
            void actions.signInAsExisting(event, channel, token)
          }
          noValidate
          className="flex w-full flex-col gap-4"
        >
          <p className="m-0 text-sm text-muted-foreground">
            {t("inviteSignInHint")}
          </p>
          <div className="space-y-1.5">
            <Field
              label={t(isPhone ? "phone" : "inviteEmailLabel")}
              htmlFor="invite-identifier"
            >
              {isPhone ? (
                <MsisdnInput
                  id="invite-identifier"
                  ref={identifierRef}
                  name="username"
                  autoComplete="username"
                  enterKeyHint="next"
                  value={identifier}
                  onValueChange={(value: string) => {
                    setIdentifier(value);
                    setFieldError(null);
                  }}
                  locale={locale === "fa" ? "fa-IR" : "en-US"}
                  aria-invalid={fieldError?.field === "identifier" || undefined}
                  aria-describedby={errorOn("identifier")}
                />
              ) : (
                <Input
                  id="invite-identifier"
                  ref={identifierRef}
                  type="email"
                  size="touch"
                  name="username"
                  autoComplete="username"
                  autoCapitalize="none"
                  autoCorrect="off"
                  spellCheck={false}
                  enterKeyHint="next"
                  dir="ltr"
                  value={identifier}
                  onChange={(event: React.ChangeEvent<HTMLInputElement>) => {
                    setIdentifier(event.target.value);
                    setFieldError(null);
                  }}
                  aria-invalid={fieldError?.field === "identifier" || undefined}
                  aria-describedby={errorOn("identifier")}
                />
              )}
            </Field>
            {fieldError?.field === "identifier" && (
              <FieldMessage id={ERROR_ID} variant="error" role="alert">
                {errorText}
              </FieldMessage>
            )}
          </div>
          <div className="space-y-1.5">
            <PasswordField
              id="invite-password"
              label={t("password")}
              inputRef={passwordRef}
              value={password}
              onValueChange={(value) => {
                setPassword(value);
                setFieldError(null);
              }}
              autoComplete="current-password"
              aria-invalid={fieldError?.field === "password" || undefined}
              aria-describedby={errorOn("password")}
            />
            {fieldError?.field === "password" && (
              <FieldMessage id={ERROR_ID} variant="error" role="alert">
                {errorText}
              </FieldMessage>
            )}
          </div>
          {fieldError?.field === "form" && (
            <FieldMessage id={ERROR_ID} variant="error" role="alert">
              {errorText}
            </FieldMessage>
          )}
          <Button
            type="submit"
            className="h-12 w-full font-bold"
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
