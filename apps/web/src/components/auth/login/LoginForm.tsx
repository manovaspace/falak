import { Button, MsisdnInput } from "@manovaspace/ui";
import { useI18n } from "../../../lib/i18n";
import {
  FormControlField,
  FormPasswordField,
  FormRootError,
  FormTextField,
} from "../../forms";
import Icon from "../../Icon";
import { LoadingSpinner } from "../../loading/LoadingSpinner";
import { ERROR_ID, IDENTIFIER_ID, PASSWORD_ID } from "./constants";
import { LOGIN_FORM_FIELDS } from "./login-form";
import type { LoginPageController } from "./useLoginPage";

/** The identifier and password form for the chosen sign-in method. */
export function LoginForm({ login }: { login: LoginPageController }) {
  const { locale, t } = useI18n();
  const {
    view,
    form,
    identifierRefused,
    passwordRefused,
    submitting,
    submit,
    leaveForm,
  } = login;
  const isMobile = view === "mobile";

  const otherWays = (
    <Button
      type="button"
      variant="ghost"
      size="touch"
      className="w-full"
      onClick={leaveForm}
    >
      <span className="inline-flex shrink-0 rtl:-scale-x-100">
        <Icon name="back" />
      </span>
      {t("otherSignInWays")}
    </Button>
  );
  return (
    <form onSubmit={submit} noValidate className="flex w-full flex-col gap-4">
      {isMobile ? (
        <FormControlField
          control={form.control}
          name={LOGIN_FORM_FIELDS.identifier}
          label={t("phone")}
          htmlFor={IDENTIFIER_ID}
        >
          {(field) => (
            <MsisdnInput
              id={IDENTIFIER_ID}
              ref={field.ref}
              name="username"
              autoComplete="username"
              enterKeyHint="next"
              required
              value={field.value ?? ""}
              onValueChange={field.onChange}
              onBlur={field.onBlur}
              locale={locale === "fa" ? "fa-IR" : "en-US"}
              aria-invalid={identifierRefused || undefined}
              aria-describedby={identifierRefused ? ERROR_ID : undefined}
            />
          )}
        </FormControlField>
      ) : (
        <FormTextField
          control={form.control}
          name={LOGIN_FORM_FIELDS.identifier}
          id={IDENTIFIER_ID}
          label={t("accountIdentifierLabel")}
          type="text"
          size="touch"
          autoComplete="username"
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          enterKeyHint="next"
          required
          dir="ltr"
          showError={false}
          aria-describedby={identifierRefused ? ERROR_ID : undefined}
        />
      )}

      <FormPasswordField
        control={form.control}
        name={LOGIN_FORM_FIELDS.password}
        id={PASSWORD_ID}
        label={t("password")}
        autoComplete="current-password"
        showError={false}
        aria-describedby={passwordRefused ? ERROR_ID : undefined}
        className="block gap-0 space-y-1.5"
      >
        <FormRootError control={form.control} id={ERROR_ID} />
      </FormPasswordField>

      <Button
        type="submit"
        variant="default"
        size="touch"
        className="w-full"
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
