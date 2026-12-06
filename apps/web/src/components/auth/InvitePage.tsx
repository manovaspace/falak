"use client";

import type { InvitePreview } from "@falak/core/api/generated";
import {
  Button,
  Field,
  FieldMessage,
  Input,
  MsisdnInput,
  OtpInput,
  Skeleton,
} from "@manovaspace/ui";
import Link from "next/link";
import { useRouter } from "next/navigation";
import type React from "react";
import {
  type FormEvent,
  useCallback,
  useEffect,
  useRef,
  useState,
} from "react";
import { useAuthState } from "../../lib/auth";
import {
  acceptInviteAs,
  authenticatedRequest,
  signIn,
  signOut,
  switchOrg,
} from "../../lib/auth-client";
import { useAuthOptions } from "../../lib/auth-options";
import {
  useTenantBrandingTheme,
  useTenantDocumentIdentity,
} from "../../lib/branding/use-tenant-document";
import { cleanAddress } from "../../lib/clean-address";
import {
  startGoogleSignIn,
  takeGoogleReturnError,
} from "../../lib/google-sign-in";
import { I18nProvider, type MessageKey, useI18n } from "../../lib/i18n";
import {
  acceptInviteSignedIn,
  acceptInviteWithSignup,
  accountPath,
  checkDisplayName,
  checkNewPassword,
  formatInviteExpiry,
  inviteTierHelpKey,
  otherHostInviteUrl,
  type PhoneCodeFailure,
  type PreviewFailure,
  previewInvite,
  requestInvitePhoneCode,
  signInIdentifierKind,
  tokenFromFragment,
  tokenFromInput,
} from "../../lib/invite-acceptance";
import { normalizeAccountIdentifier } from "../../lib/login-method";
import { toE164IranMobile } from "../../lib/phone";
import { useHostTenant } from "../../lib/tenant/use-host-tenant";
import { KitLocaleBridge } from "../../shared/kit-locale";
import Icon from "../Icon";
import { BootScreen } from "../loading/BootScreen";
import { LoadingSpinner } from "../loading/LoadingSpinner";
import { ServerUnavailable } from "../loading/ServerUnavailable";
import { AuthShell } from "./AuthShell";
import { GoogleMark } from "./GoogleMark";
import { PasswordField } from "./PasswordField";

const ERROR_ID = "invite-error";

type InviteState =
  | { kind: "idle" }
  | { kind: "loading"; token: string }
  | { kind: "failed"; token: string; reason: PreviewFailure }
  | {
      kind: "ready";
      token: string;
      preview: InvitePreview;
      /** Set when the page is on another organization's tenant host. */
      otherHost: string | null;
    };

type FieldName = "identifier" | "password" | "name" | "code" | "form";
type FieldError = { field: FieldName; key: MessageKey };

/** Seconds a person waits before a new phone code may be requested. */
const PHONE_CODE_RESEND_SECONDS = 60;
/** Digits in a phone invitation's one-time code. */
const PHONE_CODE_LENGTH = 6;

function previewFailureKey(reason: PreviewFailure): MessageKey {
  if (reason === "rate-limited") return "inviteRateLimited";
  if (reason === "invalid") return "inviteInvalid";
  return "inviteUnavailable";
}

function phoneCodeFailureKey(reason: PhoneCodeFailure): MessageKey {
  if (reason === "rate-limited") return "inviteCodeRateLimited";
  if (reason === "invalid") return "inviteInvalid";
  return "inviteCodeUnavailable";
}

/**
 * The Google action of an email invitation, with its divider. It starts the
 * sign-in on the invitation's own tenant host; the invitation token goes in the
 * request body only.
 */
function InviteGoogleAction({
  slug,
  inviteToken,
}: {
  slug: string;
  inviteToken: string;
}) {
  const { t } = useI18n();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);
  const errorRef = useRef<HTMLParagraphElement>(null);

  useEffect(() => {
    if (error) errorRef.current?.focus();
  }, [error]);

  const start = async () => {
    if (busy) return;
    setBusy(true);
    setError(null);
    const refusal = await startGoogleSignIn({ slug, inviteToken });
    if (refusal === null) return;
    setBusy(false);
    setError(refusal);
  };

  return (
    <div className="flex w-full flex-col gap-3">
      <Button
        type="button"
        variant="outline"
        className="h-12 w-full gap-3 font-medium"
        disabled={busy}
        aria-busy={busy || undefined}
        onClick={() => void start()}
      >
        {busy ? (
          <LoadingSpinner size="sm" className="size-5 shrink-0" />
        ) : (
          <GoogleMark className="size-5 shrink-0" />
        )}
        <span>{t("signInWithGoogle")}</span>
      </Button>
      <p className="m-0 text-sm text-muted-foreground">
        {t("inviteGoogleHint")}
      </p>
      {error && (
        <FieldMessage ref={errorRef} tabIndex={-1} variant="error" role="alert">
          {t(error)}
        </FieldMessage>
      )}
      <div className="flex items-center gap-3 text-sm text-muted-foreground">
        <span aria-hidden="true" className="h-px flex-1 bg-border" />
        <span>{t("orDivider")}</span>
        <span aria-hidden="true" className="h-px flex-1 bg-border" />
      </div>
    </div>
  );
}

function InviteContent() {
  const router = useRouter();
  const { locale, setLocale, t, localizeDigits } = useI18n();
  const auth = useAuthState();
  const { tenant, ready: tenantReady } = useHostTenant();
  const authOptions = useAuthOptions();
  // A refused Google sign-in returns to this page as ?error=. It is read once
  // and the address bar is cleaned; the copy is shown in the shell.
  const [notice, setNotice] = useState<MessageKey | null>(null);
  const noticeRef = useRef<HTMLParagraphElement>(null);
  useEffect(() => {
    const key = takeGoogleReturnError();
    if (key) setNotice(key);
  }, []);
  useEffect(() => {
    if (notice) noticeRef.current?.focus();
  }, [notice]);
  const noticeNode = notice ? (
    <FieldMessage ref={noticeRef} tabIndex={-1} variant="error" role="alert">
      {t(notice)}
    </FieldMessage>
  ) : null;

  // Tenant branding applies before sign-in, as on the sign-in page.
  useTenantBrandingTheme(
    tenant?.branding ?? null,
    tenant?.orgId ?? null,
    tenantReady,
  );
  useTenantDocumentIdentity(
    tenant?.name ?? t("appName"),
    t("inviteEntryTitle"),
    tenant?.branding.icon_url ?? null,
  );

  // The token is read from the fragment once, then the fragment is removed
  // from the address bar. It lives in state only.
  const [token, setToken] = useState<string | null>(null);
  const [invite, setInvite] = useState<InviteState>({ kind: "idle" });
  const [code, setCode] = useState("");
  const [entryError, setEntryError] = useState(false);

  useEffect(() => {
    const take = () => {
      const hash = window.location.hash;
      if (!hash) return;
      const next = tokenFromFragment(hash);
      cleanAddress(`${window.location.pathname}${window.location.search}`);
      if (next) {
        setToken(next);
        setEntryError(false);
      }
    };
    take();
    window.addEventListener("hashchange", take);
    return () => window.removeEventListener("hashchange", take);
  }, []);

  // Each preview request takes a generation; an answer for an older one is dropped.
  const previewGeneration = useRef(0);
  const runPreview = useCallback((value: string) => {
    previewGeneration.current += 1;
    const generation = previewGeneration.current;
    setInvite({ kind: "loading", token: value });
    previewInvite(value).then((result) => {
      if (generation !== previewGeneration.current) return;
      if (!result.ok) {
        setInvite({ kind: "failed", token: value, reason: result.reason });
        return;
      }
      setInvite({
        kind: "ready",
        token: value,
        preview: result.preview,
        otherHost: otherHostInviteUrl({
          protocol: window.location.protocol,
          host: window.location.host,
          pathname: window.location.pathname,
          orgSlug: result.preview.org_slug,
          token: value,
        }),
      });
    });
  }, []);

  useEffect(() => {
    if (token) runPreview(token);
  }, [token, runPreview]);

  // Sign-in or sign-up form state for a signed-out person.
  const [identifier, setIdentifier] = useState("");
  const [password, setPassword] = useState("");
  const [name, setName] = useState("");
  const [forceSignIn, setForceSignIn] = useState(false);
  const [fieldError, setFieldError] = useState<FieldError | null>(null);
  const [submitting, setSubmitting] = useState(false);
  // Set once an accepted invite hands off to the app, so the page does not
  // flash its own content while the router leaves.
  const [leaving, setLeaving] = useState(false);
  const [readyNotice, setReadyNotice] = useState(false);
  // Phone invitations: the one-time code, whether it was sent, and the seconds
  // left before another may be requested.
  const [phoneCode, setPhoneCode] = useState("");
  const [codeSent, setCodeSent] = useState(false);
  const [sendingCode, setSendingCode] = useState(false);
  const [resendIn, setResendIn] = useState(0);
  const codeRef = useRef<HTMLInputElement>(null);
  const otpRef = useRef<HTMLInputElement>(null);
  const identifierRef = useRef<HTMLInputElement>(null);
  const nameRef = useRef<HTMLInputElement>(null);
  const passwordRef = useRef<HTMLInputElement>(null);

  // A session change (signed out) returns the person to the forms with the
  // token still held.
  const resetForms = () => {
    setIdentifier("");
    setPassword("");
    setName("");
    setFieldError(null);
    setReadyNotice(false);
    setForceSignIn(false);
    setPhoneCode("");
    setCodeSent(false);
    setResendIn(0);
  };

  // Counts the resend wait down one second at a time.
  useEffect(() => {
    if (resendIn <= 0) return;
    const timer = window.setTimeout(() => setResendIn((n) => n - 1), 1000);
    return () => window.clearTimeout(timer);
  }, [resendIn]);

  const sendPhoneCode = async (inviteToken: string) => {
    if (sendingCode || resendIn > 0) return;
    setSendingCode(true);
    setFieldError(null);
    const result = await requestInvitePhoneCode(inviteToken);
    setSendingCode(false);
    if (!result.ok) {
      setFieldError({
        field: "code",
        key: phoneCodeFailureKey(result.failure),
      });
      return;
    }
    setCodeSent(true);
    setPhoneCode("");
    setResendIn(PHONE_CODE_RESEND_SECONDS);
  };

  // The code field mounts once the code is sent; focus it then.
  useEffect(() => {
    if (codeSent) otpRef.current?.focus();
  }, [codeSent]);

  const submitCode = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const next = tokenFromInput(code);
    if (!next) {
      setEntryError(true);
      codeRef.current?.focus();
      return;
    }
    setEntryError(false);
    // The typed value is cleared: the code now lives in state only.
    setCode("");
    resetForms();
    setToken(next);
  };

  const chooseAnotherCode = () => {
    // An answer still in flight for the old code must not land after the reset.
    previewGeneration.current += 1;
    setToken(null);
    setInvite({ kind: "idle" });
    resetForms();
  };

  const acceptAsSignedIn = async () => {
    if (submitting || invite.kind !== "ready") return;
    setSubmitting(true);
    setFieldError(null);
    const result = await acceptInviteSignedIn(
      invite.token,
      authenticatedRequest,
    );
    if (!result.ok) {
      setSubmitting(false);
      const key: MessageKey =
        result.reason === "not-for-account"
          ? "inviteWrongAccount"
          : result.reason === "workspace-full"
            ? "inviteWorkspaceFull"
            : "inviteAcceptFailed";
      setFieldError({ field: "form", key });
      return;
    }
    setLeaving(true);
    // The membership exists now. If the organization switch fails, the app
    // reconciles the account's organizations on arrival.
    await switchOrg(result.orgId);
    router.replace("/");
  };

  const switchAccount = async () => {
    if (submitting) return;
    await signOut();
    resetForms();
  };

  const signInAsExisting = async (
    event: FormEvent<HTMLFormElement>,
    kind: "phone" | "email",
    inviteToken: string,
  ) => {
    event.preventDefault();
    if (submitting) return;
    const typed = identifier;
    const normalized =
      kind === "phone"
        ? toE164IranMobile(typed)
        : normalizeAccountIdentifier(typed);
    if (!normalized) {
      setFieldError({
        field: "identifier",
        key: kind === "phone" ? "invalidPhone" : "invalidIdentifier",
      });
      identifierRef.current?.focus();
      return;
    }
    if (password.length === 0) {
      setFieldError({ field: "password", key: "invitePasswordRequired" });
      passwordRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setFieldError(null);
    const result = await acceptInviteAs(normalized, password, inviteToken);
    if (result === "ok") {
      setLeaving(true);
      router.replace("/");
      return;
    }
    setSubmitting(false);
    if (result === "invalid") {
      setFieldError({ field: "password", key: "invalidLogin" });
      passwordRef.current?.focus();
      return;
    }
    if (result === "joined") {
      // The membership exists; only the second sign-in failed.
      setPassword("");
      setReadyNotice(true);
      return;
    }
    if (result === "no-org") {
      setFieldError({ field: "form", key: "loginNoOrganization" });
    } else if (result === "not-for-account") {
      setFieldError({ field: "form", key: "inviteWrongAccount" });
    } else {
      setFieldError({ field: "form", key: "loginUnavailable" });
    }
  };

  const createAccount = async (
    event: FormEvent<HTMLFormElement>,
    inviteToken: string,
    // The one-time code of a phone invitation; undefined for an email one.
    code: string | undefined,
  ) => {
    event.preventDefault();
    if (submitting) return;
    if (code !== undefined && code.length !== PHONE_CODE_LENGTH) {
      setFieldError({ field: "code", key: "inviteCodeRequired" });
      otpRef.current?.focus();
      return;
    }
    const nameProblem = checkDisplayName(name);
    if (nameProblem) {
      setFieldError({
        field: "name",
        key:
          nameProblem === "required"
            ? "inviteNameRequired"
            : "inviteNameTooLong",
      });
      nameRef.current?.focus();
      return;
    }
    const passwordProblem = checkNewPassword(password);
    if (passwordProblem) {
      setFieldError({
        field: "password",
        key:
          passwordProblem === "required"
            ? "invitePasswordRequired"
            : "invitePasswordShort",
      });
      passwordRef.current?.focus();
      return;
    }
    setSubmitting(true);
    setFieldError(null);
    const created = await acceptInviteWithSignup({
      token: inviteToken,
      displayName: name,
      password,
      phoneCode: code,
    });
    if (!created.ok) {
      setSubmitting(false);
      if (created.reason === "account-exists") {
        // An account already uses the invited contact: sign in instead.
        setForceSignIn(true);
        setPassword("");
        return;
      }
      if (
        created.reason === "code-required" ||
        created.reason === "code-invalid"
      ) {
        setFieldError({
          field: "code",
          key:
            created.reason === "code-required"
              ? "inviteCodeRequired"
              : "inviteCodeInvalid",
        });
        setPhoneCode("");
        otpRef.current?.focus();
        return;
      }
      const key: MessageKey =
        created.reason === "sign-up-disabled"
          ? "inviteSignUpDisabled"
          : created.reason === "workspace-full"
            ? "inviteWorkspaceFull"
            : created.reason === "rate-limited"
              ? "inviteRateLimited"
              : created.reason === "invalid"
                ? "inviteInvalid"
                : "inviteAcceptFailed";
      setFieldError({ field: "form", key });
      return;
    }
    if (!created.identifier) {
      // An older server does not name the sign-in identifier.
      setLeaving(true);
      router.replace("/login");
      return;
    }
    try {
      await signIn(created.identifier, password, created.orgId);
    } catch {
      // The account and the membership exist; only the sign-in failed.
      setSubmitting(false);
      setPassword("");
      setReadyNotice(true);
      return;
    }
    setLeaving(true);
    router.replace("/");
  };

  const errorText = fieldError ? t(fieldError.key) : null;
  const errorOn = (field: FieldName) =>
    fieldError?.field === field ? ERROR_ID : undefined;

  const footer = (
    <Button
      type="button"
      variant="ghost"
      className="-ms-3 min-h-11 gap-2 px-3 text-muted-foreground shadow-none"
      onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
    >
      <Icon name="language" />
      {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
    </Button>
  );

  const shellTenant = tenant
    ? { name: tenant.name, logoUrl: tenant.branding.logo_url ?? null }
    : null;

  if (auth.status === "unavailable") {
    return <ServerUnavailable reason={auth.reason} />;
  }
  // A blocked session (not a member of this organization, for example) is not
  // sent away: an invitation is how that person gets in, so the page shows the
  // signed-out forms.
  if (leaving || auth.status === "loading") {
    return <BootScreen />;
  }

  // No token yet: the form takes a code or a pasted link.
  if (!token) {
    return (
      <AuthShell
        tenant={shellTenant}
        title={t("inviteEntryTitle")}
        footer={footer}
        notice={noticeNode}
      >
        <form
          onSubmit={submitCode}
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
                  entryError
                    ? `${ERROR_ID} invite-code-help`
                    : "invite-code-help"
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

  if (invite.kind === "idle" || invite.kind === "loading") {
    return (
      <AuthShell
        tenant={shellTenant}
        title={t("inviteEntryTitle")}
        description={<span role="status">{t("inviteChecking")}</span>}
        footer={footer}
        notice={noticeNode}
      >
        <div className="grid w-full gap-3" aria-hidden="true">
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-4 w-3/4" />
          <Skeleton className="h-12 w-full" />
        </div>
      </AuthShell>
    );
  }

  if (invite.kind === "failed") {
    const retryable = invite.reason !== "invalid";
    return (
      <AuthShell
        tenant={shellTenant}
        title={t("inviteEntryTitle")}
        footer={footer}
        notice={noticeNode}
      >
        <div className="flex w-full flex-col gap-4">
          <FieldMessage id={ERROR_ID} variant="error" role="alert">
            {t(previewFailureKey(invite.reason))}
          </FieldMessage>
          {retryable && (
            <Button
              type="button"
              variant="secondary"
              className="h-12 w-full font-bold"
              onClick={() => runPreview(invite.token)}
            >
              {t("inviteRetry")}
            </Button>
          )}
          <Button
            type="button"
            variant="ghost"
            className="h-11 w-full shadow-none"
            onClick={chooseAnotherCode}
          >
            {t("inviteUseAnotherCode")}
          </Button>
        </div>
      </AuthShell>
    );
  }

  // Ready: the invitation is known.
  const { preview } = invite;
  // Google is offered for an email invitation on its own tenant host only; a
  // phone invitation and a non-tenant host keep the password form alone.
  const googleOffered =
    tenant !== null && invite.otherHost === null && preview.channel === "email";
  const googleBlock = googleOffered ? (
    authOptions.google ? (
      <InviteGoogleAction slug={preview.org_slug} inviteToken={invite.token} />
    ) : !authOptions.ready ? (
      <Skeleton className="h-12 w-full" aria-hidden="true" />
    ) : null
  ) : null;
  const tierLine = t(inviteTierHelpKey(preview.role));
  const expiry = formatInviteExpiry(preview.expires_at, locale);
  const description = (
    <div className="grid gap-1">
      <p className="m-0">{tierLine}</p>
      {expiry && (
        <p className="m-0 text-sm">
          {t("inviteExpiry").replace("{date}", expiry)}
        </p>
      )}
    </div>
  );
  const title = t("inviteTitle").replace("{org}", preview.org_name);

  if (invite.otherHost) {
    return (
      <AuthShell tenant={shellTenant} title={title} footer={footer}>
        <div className="flex w-full flex-col gap-4">
          <p className="m-0 text-sm text-foreground">
            {t("inviteOtherHostText").replace("{org}", preview.org_name)}
          </p>
          <Button asChild className="h-12 w-full font-bold">
            <a href={invite.otherHost} rel="noreferrer">
              {t("inviteOtherHostAction").replace("{org}", preview.org_name)}
            </a>
          </Button>
        </div>
      </AuthShell>
    );
  }

  if (readyNotice) {
    return (
      <AuthShell
        tenant={shellTenant}
        title={title}
        description={description}
        footer={footer}
        notice={noticeNode}
      >
        <div className="flex w-full flex-col gap-4">
          <p role="status" className="m-0 text-sm text-foreground">
            {t("inviteReady")}
          </p>
          <Button asChild className="h-12 w-full font-bold">
            <Link href="/login">{t("signIn")}</Link>
          </Button>
        </div>
      </AuthShell>
    );
  }

  if (auth.status === "authenticated") {
    const displayName = auth.session?.displayName.trim() ?? "";
    return (
      <AuthShell
        tenant={shellTenant}
        title={title}
        description={description}
        footer={footer}
        notice={noticeNode}
      >
        <div className="flex w-full flex-col gap-3">
          {fieldError && (
            <FieldMessage id={ERROR_ID} variant="error" role="alert">
              {errorText}
            </FieldMessage>
          )}
          <Button
            type="button"
            className="h-12 w-full font-bold"
            disabled={submitting}
            aria-busy={submitting || undefined}
            onClick={() => void acceptAsSignedIn()}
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
            className="h-12 w-full"
            disabled={submitting}
            onClick={() => void switchAccount()}
          >
            {t("inviteUseAnother")}
          </Button>
        </div>
      </AuthShell>
    );
  }

  // Signed out. An existing account signs in; otherwise the person creates one.
  const signInMode = accountPath(preview) === "sign-in" || forceSignIn;
  const channel = signInIdentifierKind(preview.channel);
  const isPhone = channel === "phone";

  if (signInMode) {
    return (
      <AuthShell
        tenant={shellTenant}
        title={title}
        description={description}
        footer={footer}
        notice={noticeNode}
      >
        <div className="flex w-full flex-col gap-4">
          {googleBlock}
          <form
            onSubmit={(event) =>
              void signInAsExisting(event, channel, invite.token)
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
                    aria-invalid={
                      fieldError?.field === "identifier" || undefined
                    }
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
                    aria-invalid={
                      fieldError?.field === "identifier" || undefined
                    }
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

  return (
    <AuthShell
      tenant={shellTenant}
      title={title}
      description={description}
      footer={footer}
      notice={noticeNode}
    >
      <div className="flex w-full flex-col gap-4">
        {googleBlock}
        <form
          onSubmit={(event) =>
            void createAccount(
              event,
              invite.token,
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
                onClick={() => void sendPhoneCode(invite.token)}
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

/** The acceptance page: providers and the content, as the sign-in route does. */
export function InvitePage() {
  return (
    <I18nProvider>
      <KitLocaleBridge>
        <InviteContent />
      </KitLocaleBridge>
    </I18nProvider>
  );
}

export default InvitePage;
