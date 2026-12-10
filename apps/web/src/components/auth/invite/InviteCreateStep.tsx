"use client";

import { Button } from "@manovaspace/ui";
import type { FormEvent, ReactNode } from "react";
import { useWatch } from "react-hook-form";
import { useI18n } from "../../../lib/i18n";
import { ERROR_ID, PHONE_CODE_LENGTH } from "../../../lib/invite-page";
import {
  FormOtpField,
  FormPasswordField,
  FormRootError,
  FormTextField,
} from "../../forms";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { AuthShell } from "../AuthShell";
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
    create,
    codeSent,
    sendingCode,
    resendIn,
    sendPhoneCode,
    submitting,
    otpRef,
  } = forms;
  const phoneCode =
    useWatch({ control: create.form.control, name: "phoneCode" }) ?? "";
  const handleSubmit = create.submit(async (values) => {
    await actions.createAccount(values, token, isPhone);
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
            {t("inviteCreateHint")}
          </p>
          <FormTextField
            control={create.form.control}
            name="name"
            id="invite-name"
            label={t("inviteNameLabel")}
            type="text"
            size="touch"
            autoComplete="name"
            enterKeyHint="next"
          />
          <FormPasswordField
            control={create.form.control}
            name="password"
            id="invite-new-password"
            label={t("password")}
            autoComplete="new-password"
            className="block gap-0 space-y-1.5"
          />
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
                size="touch"
                className="w-full"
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
              <FormOtpField
                control={create.form.control}
                name="phoneCode"
                id="invite-phone-code"
                label={t("inviteCodeLabel")}
                hint={t("inviteCodeHelp")}
                showInput={codeSent}
                inputRef={otpRef}
                autoComplete="one-time-code"
                maxLength={PHONE_CODE_LENGTH}
                locale={locale}
                status={
                  <p
                    role="status"
                    className="m-0 text-sm text-muted-foreground"
                  >
                    {t("inviteCodeSent")}
                  </p>
                }
              />
            </div>
          )}
          <FormRootError control={create.form.control} id={ERROR_ID} />
          <Button
            type="submit"
            size="touch"
            className="w-full"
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
