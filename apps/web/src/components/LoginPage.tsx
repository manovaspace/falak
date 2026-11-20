"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  Input,
  Label,
  MsisdnInput,
} from "@manovaspace/ui";
import type React from "react";
import { type FormEvent, useLayoutEffect, useRef, useState } from "react";
import {
  DEV_QUICK_LOGIN_ACCOUNTS,
  DEV_QUICK_LOGIN_PASSWORD,
  type DevQuickLoginAccount,
  isDevQuickLoginEnabled,
} from "../lib/dev-quick-login";
import { useI18n } from "../lib/i18n";
import Icon from "./Icon";
import { LoadingSpinner } from "./loading/LoadingSpinner";
import TenantLogo from "./TenantLogo";

export type LoginResult =
  | "ok"
  | "invalid"
  | "invalid-phone"
  | "no-org"
  | "unavailable";

export interface LoginPageProps {
  onLogin: (phone: string, password: string) => Promise<LoginResult>;
  /**
   * The tenant of the host the page was opened on, for a branded sign-in. Absent
   * on a host that names no tenant, which keeps the platform brand.
   */
  tenant?: { name: string; logoUrl: string | null } | null;
}

export function LoginPage({ onLogin, tenant = null }: LoginPageProps) {
  const { locale, setLocale, t } = useI18n();
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const passwordRef = useRef<HTMLInputElement>(null);

  // Signing in unmounts this form while the password field still holds the
  // secret. Browsers read that as a successful sign-in and offer to save it on
  // the next form submit, such as a expense. Empty the field as the form leaves.
  useLayoutEffect(() => {
    const input = passwordRef.current;
    return () => {
      if (input) input.value = "";
    };
  }, []);

  const attempt = async (identifier: string, secret: string) => {
    setSubmitting(true);
    setError("");
    const result = await onLogin(identifier, secret);
    setSubmitting(false);
    if (result === "invalid-phone") setError(t("invalidPhone"));
    else if (result === "no-org") setError(t("loginNoOrganization"));
    else if (result === "unavailable") setError(t("loginUnavailable"));
    else if (result === "invalid") setError(t("invalidLogin"));
  };

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (submitting) return;
    await attempt(phone, password);
  };

  const quickLogin = async (account: DevQuickLoginAccount) => {
    if (submitting) return;
    setPhone(account.mobile);
    setPassword(DEV_QUICK_LOGIN_PASSWORD);
    await attempt(account.mobile, DEV_QUICK_LOGIN_PASSWORD);
  };

  const showDevQuickLogin = isDevQuickLoginEnabled();

  return (
    <main className="login-page">
      <div className="login-decoration login-decoration--one" />
      <div className="login-decoration login-decoration--two" />
      <div className="login-panel">
        <div className="brand brand--login justify-center">
          {tenant && (
            <TenantLogo
              logoUrl={tenant.logoUrl}
              displayName={tenant.name}
              className="size-12"
            />
          )}
          <span>{tenant ? tenant.name : t("appName")}</span>
        </div>

        <Card className="w-full border-border bg-card shadow-sm">
          <CardHeader className="space-y-1">
            <h1 className="text-xl font-bold tracking-tight">
              {t("loginTitle")}
            </h1>
            <CardDescription className="text-sm text-muted-foreground">
              {t("loginSubtitle")}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <form onSubmit={submit} className="space-y-4">
              <div className="space-y-1.5">
                <Label htmlFor="login-phone">{t("phone")}</Label>
                <MsisdnInput
                  id="login-phone"
                  value={phone}
                  onValueChange={(val: string) => {
                    setPhone(val);
                    setError("");
                  }}
                  locale={locale === "fa" ? "fa-IR" : "en-US"}
                />
              </div>

              <div className="space-y-1.5">
                <Label htmlFor="login-password">{t("password")}</Label>
                <Input
                  ref={passwordRef}
                  id="login-password"
                  type="password"
                  autoComplete="current-password"
                  value={password}
                  onChange={(event: React.ChangeEvent<HTMLInputElement>) => {
                    setPassword(event.target.value);
                    setError("");
                  }}
                  dir="ltr"
                  aria-invalid={Boolean(error)}
                />
                {error && (
                  <p
                    className="text-sm font-medium text-destructive"
                    role="alert"
                  >
                    {error}
                  </p>
                )}
              </div>

              <Button
                type="submit"
                variant="default"
                disabled={submitting || !phone || !password}
                aria-busy={submitting || undefined}
                className="w-full font-bold shadow-[0_7px_20px_rgb(23_107_69_/_18%)] h-11 text-primary-foreground"
              >
                {submitting && (
                  <LoadingSpinner size="sm" tone="inverse" className="me-2" />
                )}
                {t("login")}
              </Button>
            </form>

            {showDevQuickLogin && (
              <div className="dev-login-actions border-t border-dashed border-border pt-4">
                <div className="dev-login-divider flex-col gap-1.5 text-xs font-semibold text-muted-foreground">
                  <span className="rounded-md bg-muted px-2 py-0.5 text-foreground">
                    {t("devOnly")}
                  </span>
                  <span>{t("fastLoginAs")}</span>
                </div>
                <div className="dev-login-buttons mt-2 grid grid-cols-2 gap-2">
                  {DEV_QUICK_LOGIN_ACCOUNTS.map((account) => (
                    <Button
                      key={account.role}
                      type="button"
                      variant="secondary"
                      className="min-h-11 w-full font-bold text-xs"
                      disabled={submitting}
                      onClick={() => quickLogin(account)}
                    >
                      {t(account.role)}
                    </Button>
                  ))}
                </div>
              </div>
            )}
          </CardContent>
        </Card>

        <button
          type="button"
          className="language-switch mt-4 min-h-11 justify-center"
          onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
        >
          <Icon name="language" />
          {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
        </button>
      </div>

      <aside className="login-story">
        <div className="story-visual">
          <div className="story-box story-box--large">
            <Icon name="box" />
          </div>
          <div className="story-route">
            <span />
            <span />
            <span />
          </div>
          <div className="story-box story-box--small">
            <Icon name="check" />
          </div>
        </div>
        <h2>{t("appTagline")}</h2>
        <p>{t("loginStory")}</p>
      </aside>
    </main>
  );
}

export default LoginPage;
