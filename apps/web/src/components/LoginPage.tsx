"use client";

import {
  Badge,
  Button,
  DevicePhoneMobileIcon,
  FieldMessage,
  Input,
  Label,
  MailIcon,
  MsisdnInput,
  Skeleton,
  UserIcon,
} from "@manovaspace/ui";
import Link from "next/link";
import type React from "react";
import {
  type FormEvent,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import type { MessageKey } from "../lib/i18n";
import { useI18n } from "../lib/i18n";
import {
  type LoginMethod,
  readLastLoginMethod,
  writeLastLoginMethod,
} from "../lib/login-method";
import { AuthShell } from "./auth/AuthShell";
import { GoogleMark } from "./auth/GoogleMark";
import { PasswordField } from "./auth/PasswordField";
import Icon from "./Icon";
import { LoadingSpinner } from "./loading/LoadingSpinner";

export type LoginResult =
  | "ok"
  | "invalid"
  | "invalid-phone"
  | "invalid-identifier"
  | "no-org"
  | "unavailable";

type Failure = Exclude<LoginResult, "ok">;
type View = "methods" | LoginMethod;

export interface LoginPageProps {
  onLogin: (
    method: LoginMethod,
    identifier: string,
    password: string,
  ) => Promise<LoginResult>;
  /**
   * The tenant of the host the page was opened on, for a branded sign-in. Absent
   * on a host that names no tenant, which keeps the platform brand.
   */
  tenant?: { name: string; logoUrl: string | null } | null;
  /**
   * Starts a Google sign-in. Resolves to the copy key of a refusal, or null when
   * the browser is leaving for Google. Null or absent hides the button.
   */
  onGoogle?: (() => Promise<MessageKey | null>) | null;
  /** True while the Google availability is still read; holds the button's place. */
  googlePending?: boolean;
  /** A sign-in error the page was opened with, read once from the address bar. */
  notice?: MessageKey | null;
  /** Where the "I have an invitation" link goes. */
  inviteHref?: string;
  /**
   * Demo roles the API offers for a quick sign-in, one button each. Empty or
   * absent hides the block.
   */
  demoRoles?: string[];
  /**
   * Signs in as a demo role. The block shows only when this is given with
   * demoRoles.
   */
  onDemoLogin?: ((role: string) => Promise<LoginResult>) | null;
}

const METHOD_BUTTON =
  "h-12 w-full justify-start gap-3 border-border bg-card px-4 text-start text-base font-medium";

const DEMO_BUTTON =
  "min-h-11 grow basis-36 justify-center border-border bg-card px-3 text-sm font-medium";

const DEMO_ROLE_KEYS = new Map<string, MessageKey>([
  ["owner", "demoRoleOwner"],
  ["admin", "demoRoleAdmin"],
  ["supervisor", "demoRoleSupervisor"],
  ["staff", "demoRoleStaff"],
]);

const NO_DEMO_ROLES: string[] = [];

const ERROR_ID = "login-error";
const NOTICE_ID = "login-notice";

function failureText(failure: Failure, t: (key: MessageKey) => string) {
  if (failure === "invalid-phone") return t("invalidPhone");
  if (failure === "invalid-identifier") return t("invalidIdentifier");
  if (failure === "no-org") return t("loginNoOrganization");
  if (failure === "unavailable") return t("loginUnavailable");
  return t("invalidLogin");
}

export function LoginPage({
  onLogin,
  tenant = null,
  onGoogle = null,
  googlePending = false,
  notice = null,
  inviteHref = "/invite",
  demoRoles = NO_DEMO_ROLES,
  onDemoLogin = null,
}: LoginPageProps) {
  const { locale, setLocale, t } = useI18n();
  // The method used last on this device opens its form directly; the method
  // list is one tap away.
  const [view, setView] = useState<View>(
    () => readLastLoginMethod() ?? "methods",
  );
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [failure, setFailure] = useState<Failure | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [googleBusy, setGoogleBusy] = useState(false);
  const [googleError, setGoogleError] = useState<MessageKey | null>(null);
  const [demoBusy, setDemoBusy] = useState<string | null>(null);
  const noticeRef = useRef<HTMLParagraphElement>(null);
  const identifierRef = useRef<HTMLInputElement>(null);
  const passwordRef = useRef<HTMLInputElement>(null);
  const methodButtonRefs = useRef<
    Partial<Record<LoginMethod, HTMLButtonElement | null>>
  >({});
  const returnFocusRef = useRef<LoginMethod | null>(null);

  // Signing in unmounts this form while the password field still holds the
  // secret. Browsers read that as a successful sign-in and offer to save it on
  // the next form submit, such as an expense. Empty the field as the form leaves.
  useLayoutEffect(() => {
    return () => {
      if (passwordRef.current) passwordRef.current.value = "";
    };
  }, []);

  // Entering a form focuses its identifier on fine pointers only, so a phone
  // keyboard does not open by itself. Returning to the list focuses the button
  // of the method just left.
  useEffect(() => {
    if (view === "methods") {
      const method = returnFocusRef.current;
      returnFocusRef.current = null;
      if (method) methodButtonRefs.current[method]?.focus();
      return;
    }
    if (window.matchMedia("(pointer: fine)").matches) {
      identifierRef.current?.focus();
    }
  }, [view]);

  // The shown alert is the Google refusal of this click, or the one the page was
  // opened with. Focus moves to it so a screen reader announces the refusal.
  const shownNotice = googleError ?? notice;
  useEffect(() => {
    if (shownNotice) noticeRef.current?.focus();
  }, [shownNotice]);

  // Google leaves the app: the button stays busy until the browser navigates
  // away, and a refusal comes back as copy under the notice slot.
  const startGoogle = async () => {
    if (!onGoogle || googleBusy) return;
    setGoogleBusy(true);
    setGoogleError(null);
    const refusal = await onGoogle();
    if (refusal === null) return;
    setGoogleBusy(false);
    setGoogleError(refusal);
  };

  const choose = (method: LoginMethod) => {
    setIdentifier("");
    setPassword("");
    setFailure(null);
    setView(method);
  };

  const leaveForm = () => {
    if (view === "methods") return;
    returnFocusRef.current = view;
    setIdentifier("");
    setPassword("");
    setFailure(null);
    setView("methods");
  };

  const submit = async (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    if (submitting || view === "methods") return;
    const method = view;
    setSubmitting(true);
    setFailure(null);
    const result = await onLogin(method, identifier, password);
    if (result === "ok") {
      // Stay busy: the route leaves this page once the session is in place.
      writeLastLoginMethod(method);
      return;
    }
    setSubmitting(false);
    setFailure(result);
    if (result === "invalid-phone" || result === "invalid-identifier") {
      identifierRef.current?.focus();
    } else if (result === "invalid") {
      passwordRef.current?.focus();
    }
  };

  // A quick sign-in stays busy on success: the route leaves this page once the
  // session is in place. Its failure shows in the same slot as the form's.
  const startDemo = async (role: string) => {
    if (demoBusy !== null || !onDemoLogin) return;
    setDemoBusy(role);
    setFailure(null);
    const result = await onDemoLogin(role);
    if (result === "ok") return;
    setDemoBusy(null);
    setFailure(result);
  };

  const errorText = failure ? failureText(failure, t) : "";
  const identifierRefused =
    failure === "invalid" ||
    failure === "invalid-phone" ||
    failure === "invalid-identifier";
  const passwordRefused = failure === "invalid";
  const isMobile = view === "mobile";

  const title = tenant
    ? t("loginTitleTenant").replace("{name}", tenant.name)
    : t("loginTitle");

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

  const footer = (
    <div className="flex w-full items-center justify-between gap-2">
      <Button
        type="button"
        variant="ghost"
        className="-ms-3 min-h-11 gap-2 px-3 text-muted-foreground shadow-none"
        onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
      >
        <Icon name="language" />
        {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
      </Button>
      <Link
        href="/privacy"
        className="inline-flex min-h-11 items-center px-3 text-xs text-muted-foreground underline underline-offset-2 hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
      >
        {t("privacyPolicy")}
      </Link>
    </div>
  );

  return (
    <AuthShell
      tenant={tenant}
      title={title}
      footer={footer}
      notice={
        shownNotice ? (
          <FieldMessage
            ref={noticeRef}
            id={NOTICE_ID}
            variant="error"
            role="alert"
            tabIndex={-1}
          >
            {t(shownNotice)}
          </FieldMessage>
        ) : null
      }
    >
      {view === "methods" ? (
        <div className="flex w-full flex-col gap-3">
          {googlePending && !onGoogle && (
            <Skeleton className="h-12 w-full" aria-hidden="true" />
          )}
          {onGoogle && (
            <Button
              type="button"
              variant="outline"
              className={METHOD_BUTTON}
              disabled={googleBusy}
              aria-busy={googleBusy || undefined}
              onClick={() => void startGoogle()}
            >
              {googleBusy ? (
                <LoadingSpinner size="sm" className="size-5 shrink-0" />
              ) : (
                <GoogleMark className="size-5 shrink-0" />
              )}
              <span>{t("signInWithGoogle")}</span>
            </Button>
          )}
          <Button
            type="button"
            variant="outline"
            className={METHOD_BUTTON}
            ref={(element: HTMLButtonElement | null) => {
              methodButtonRefs.current.mobile = element;
            }}
            onClick={() => choose("mobile")}
          >
            <DevicePhoneMobileIcon
              aria-hidden="true"
              className="size-5 shrink-0"
            />
            <span>{t("signInWithMobile")}</span>
          </Button>
          <Button
            type="button"
            variant="outline"
            className={METHOD_BUTTON}
            ref={(element: HTMLButtonElement | null) => {
              methodButtonRefs.current.account = element;
            }}
            onClick={() => choose("account")}
          >
            <UserIcon aria-hidden="true" className="size-5 shrink-0" />
            <span>{t("signInWithAccount")}</span>
          </Button>
          <Button asChild variant="outline" className={METHOD_BUTTON}>
            <Link href={inviteHref}>
              <MailIcon aria-hidden="true" className="size-5 shrink-0" />
              <span>{t("haveInvitation")}</span>
            </Link>
          </Button>

          {onDemoLogin && demoRoles.length > 0 && (
            <section
              aria-labelledby="demo-login-heading"
              className="mt-2 flex w-full flex-col gap-2 border-t border-border pt-4"
            >
              <div className="flex items-center justify-between gap-2">
                <h2
                  id="demo-login-heading"
                  className="text-sm font-medium text-muted-foreground"
                >
                  {t("demoFastLogin")}
                </h2>
                <Badge variant="secondary">{t("demoBadge")}</Badge>
              </div>
              <div className="flex flex-wrap gap-2">
                {demoRoles.map((role) => {
                  const key = DEMO_ROLE_KEYS.get(role);
                  return (
                    <Button
                      key={role}
                      type="button"
                      variant="outline"
                      className={DEMO_BUTTON}
                      disabled={demoBusy !== null}
                      aria-busy={demoBusy === role || undefined}
                      onClick={() => void startDemo(role)}
                    >
                      {demoBusy === role && (
                        <LoadingSpinner size="sm" className="me-2" />
                      )}
                      {key ? t(key) : role}
                    </Button>
                  );
                })}
              </div>
              {failure && (
                <FieldMessage id={ERROR_ID} variant="error" role="alert">
                  {errorText}
                </FieldMessage>
              )}
            </section>
          )}
        </div>
      ) : (
        <form onSubmit={submit} className="flex w-full flex-col gap-4">
          <div className="space-y-1.5">
            <Label htmlFor="login-identifier">
              {t(isMobile ? "phone" : "accountIdentifierLabel")}
            </Label>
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
          </div>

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
      )}
    </AuthShell>
  );
}

export default LoginPage;
