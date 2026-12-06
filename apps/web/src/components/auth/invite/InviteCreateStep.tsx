"use client";

import { Button, Field, FieldMessage, Input, OtpInput } from "@manovaspace/ui";
import type React from "react";
import type { ReactNode } from "react";
import { useI18n } from "../../../lib/i18n";
import {
  ERROR_ID,
  type FieldName,
  fieldErrorId,
  PHONE_CODE_LENGTH,
} from "../../../lib/invite-page";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { AuthShell } from "../AuthShell";
import { PasswordField } from "../PasswordField";
import type { InviteActions } from "./invite-actions";
import type { InviteShell } from "./types";
import type { InviteForms } from "./use-invite-forms";

/** A new person creates the account; a phone invitation adds its one-time code. */
export function InviteCreateStep({
  shell,
  title,
  description,
  google,
  isPhone,
  token,
  forms,
  actions,
}: {
  shell: InviteShell;
  title: string;
  description: ReactNode;
  google: ReactNode;
  isPhone: boolean;
  token: string;
  forms: InviteForms;
  actions: InviteActions;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const {
    name,
    setName,
    password,
    setPassword,
    phoneCode,
    setPhoneCode,
    codeSent,
    sendingCode,
    resendIn,
    sendPhoneCode,
    fieldError,
    setFieldError,
    submitting,
    nameRef,
    passwordRef,
    otpRef,
  } = forms;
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
            void actions.createAccount(
              event,
              token,
              isPhone ? phoneCode : undefined,
            )
          }
          noValidate
          className="flex w-full flex-col gap-4"
        >
          <p className="m-0 text-sm text-muted-foreground">
            {t("inviteCreateHint")}
          </p>
          <div className="space-y-1.5">
            <Field label={t("inviteNameLabel")} htmlFor="invite-name">
              <Input
                id="invite-name"
                ref={nameRef}
                type="text"
                size="touch"
                name="name"
                autoComplete="name"
                enterKeyHint="next"
                value={name}
                onChange={(event: React.ChangeEvent<HTMLInputElement>) => {
                  setName(event.target.value);
                  setFieldError(null);
                }}
                aria-invalid={fieldError?.field === "name" || undefined}
                aria-describedby={errorOn("name")}
              />
            </Field>
            {fieldError?.field === "name" && (
              <FieldMessage id={ERROR_ID} variant="error" role="alert">
                {errorText}
              </FieldMessage>
            )}
          </div>
          <div className="space-y-1.5">
            <PasswordField
              id="invite-new-password"
              label={t("password")}
              inputRef={passwordRef}
              value={password}
              onValueChange={(value) => {
                setPassword(value);
                setFieldError(null);
              }}
              autoComplete="new-password"
              aria-invalid={fieldError?.field === "password" || undefined}
              aria-describedby={errorOn("password")}
            />
            {fieldError?.field === "password" && (
              <FieldMessage id={ERROR_ID} variant="error" role="alert">
                {errorText}
              </FieldMessage>
            )}
          </div>
          {isPhone && (
            <div className="flex w-full flex-col gap-3">
              {!codeSent && (
                <p className="m-0 text-sm text-muted-foreground">
                  {t("inviteCodeIntro")}
                </p>
              )}
              <Button
                type="button"
                variant="secondary"
                className="h-12 w-full font-bold"
                disabled={sendingCode || resendIn > 0}
                aria-busy={sendingCode || undefined}
                onClick={() => void sendPhoneCode(token)}
              >
                {t(codeSent ? "inviteCodeResend" : "inviteCodeSend")}
              </Button>
              {resendIn > 0 && (
                // Not a live region: it changes every second.
                <p className="m-0 text-sm text-muted-foreground">
                  {t("inviteCodeResendIn").replace(
                    "{seconds}",
                    localizeDigits(String(resendIn)),
                  )}
                </p>
              )}
              {codeSent && (
                <Field
                  label={t("inviteCodeLabel")}
                  htmlFor="invite-phone-code"
                  hint={t("inviteCodeHelp")}
                >
                  <OtpInput
                    id="invite-phone-code"
                    ref={otpRef}
                    name="one-time-code"
                    autoComplete="one-time-code"
                    value={phoneCode}
                    onValueChange={(value: string) => {
                      setPhoneCode(value);
                      setFieldError(null);
                    }}
                    maxLength={PHONE_CODE_LENGTH}
                    locale={locale}
                    aria-invalid={fieldError?.field === "code" || undefined}
                    aria-describedby={errorOn("code")}
                  />
                </Field>
              )}
              {codeSent && fieldError?.field !== "code" && (
                <p role="status" className="m-0 text-sm text-muted-foreground">
                  {t("inviteCodeSent")}
                </p>
              )}
              {fieldError?.field === "code" && (
                <FieldMessage id={ERROR_ID} variant="error" role="alert">
                  {errorText}
                </FieldMessage>
              )}
            </div>
          )}
          {fieldError?.field === "form" && (
            <FieldMessage id={ERROR_ID} variant="error" role="alert">
              {errorText}
            </FieldMessage>
          )}
          <Button
            type="submit"
            className="h-12 w-full font-bold"
            disabled={
              submitting || (isPhone && phoneCode.length !== PHONE_CODE_LENGTH)
            }
            aria-busy={submitting || undefined}
          >
            {submitting && (
              <LoadingSpinner size="sm" tone="inverse" className="me-2" />
            )}
            {t("inviteCreateSubmit")}
          </Button>
        </form>
      </div>
    </AuthShell>
  );
}
