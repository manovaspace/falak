import {
  Button,
  Field,
  FieldMessage,
  Input,
  MsisdnInput,
} from "@manovaspace/ui";
import type React from "react";
import { useI18n } from "../../../lib/i18n";
import { failureText } from "../../../lib/login-failure";
import Icon from "../../Icon";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { PasswordField } from "../PasswordField";
import { ERROR_ID } from "./constants";
import type { LoginPageController } from "./useLoginPage";

/** The identifier and password form for the chosen sign-in method. */
export function LoginForm({ login }: { login: LoginPageController }) {
  const { locale, t } = useI18n();
  const {
    view,
    identifier,
    setIdentifier,
    password,
    setPassword,
    failure,
    setFailure,
    submitting,
    identifierRef,
    passwordRef,
    submit,
    leaveForm,
  } = login;
  const errorText = failure ? failureText(failure, t) : "";
  const identifierRefused =
    failure === "invalid" ||
    failure === "invalid-phone" ||
    failure === "invalid-identifier";
  const passwordRefused = failure === "invalid";
  const isMobile = view === "mobile";

  const otherWays = (
    <Button
      type="button"
      variant="ghost"
      className="h-11 w-full gap-2 shadow-none"
      onClick={leaveForm}
    >
      <span className="inline-flex shrink-0 rtl:-scale-x-100">
        <Icon name="back" />
      </span>
      {t("otherSignInWays")}
    </Button>
  );
  return (
    <form onSubmit={submit} className="flex w-full flex-col gap-4">
      <Field
        label={t(isMobile ? "phone" : "accountIdentifierLabel")}
        htmlFor="login-identifier"
      >
        {isMobile ? (
          <MsisdnInput
            id="login-identifier"
            ref={identifierRef}
            name="username"
            autoComplete="username"
            enterKeyHint="next"
            required
            value={identifier}
            onValueChange={(value: string) => {
              setIdentifier(value);
              setFailure(null);
            }}
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            aria-invalid={identifierRefused || undefined}
            aria-describedby={identifierRefused ? ERROR_ID : undefined}
          />
        ) : (
          <Input
            id="login-identifier"
            ref={identifierRef}
            type="text"
            size="touch"
            name="username"
            autoComplete="username"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            enterKeyHint="next"
            required
            dir="ltr"
            value={identifier}
            onChange={(event: React.ChangeEvent<HTMLInputElement>) => {
              setIdentifier(event.target.value);
              setFailure(null);
            }}
            aria-invalid={identifierRefused || undefined}
            aria-describedby={identifierRefused ? ERROR_ID : undefined}
          />
        )}
      </Field>

      <div className="space-y-1.5">
        <PasswordField
          id="login-password"
          label={t("password")}
          inputRef={passwordRef}
          value={password}
          onValueChange={(value: string) => {
            setPassword(value);
            setFailure(null);
          }}
          autoComplete="current-password"
          aria-invalid={passwordRefused || undefined}
          aria-describedby={passwordRefused ? ERROR_ID : undefined}
        />
        {failure && (
          <FieldMessage id={ERROR_ID} variant="error" role="alert">
            {errorText}
          </FieldMessage>
        )}
      </div>

      <Button
        type="submit"
        variant="default"
        className="h-12 w-full font-bold"
        disabled={submitting}
        aria-busy={submitting || undefined}
      >
        {submitting && (
          <LoadingSpinner size="sm" tone="inverse" className="me-2" />
        )}
        {t("signIn")}
      </Button>

      {otherWays}
    </form>
  );
}
