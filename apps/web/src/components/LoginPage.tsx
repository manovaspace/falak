"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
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

export type LoginResult = "ok" | "invalid" | "invalid-phone" | "unavailable";

export interface LoginPageProps {
  onLogin: (phone: string, password: string) => Promise<LoginResult>;
}

export function LoginPage({ onLogin }: LoginPageProps) {
  const { locale, setLocale, t } = useI18n();
  const [phone, setPhone] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const passwordRef = useRef<HTMLInputElement>(null);

  // Signing in unmounts this form while the password field still holds the
  // secret. Browsers read that as a successful sign-in and offer to save it on
  // the next form submit, such as a receipt. Empty the field as the form leaves.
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
        <div className="brand brand--login">
          <span className="brand__mark">
            <Icon name="box" />
          </span>
          <span>{t("appName")}</span>
        </div>

        <Card className="w-full border-border bg-card shadow-sm">
          <CardHeader className="space-y-1">
            <CardTitle className="text-xl font-bold tracking-tight">
              {t("loginTitle")}
            </CardTitle>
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
                <div className="dev-login-divider text-xs font-semibold text-muted-foreground">
                  <span>{t("fastLoginAs")}</span>
                </div>
                <div className="dev-login-buttons mt-2 grid grid-cols-2 gap-2">
                  {DEV_QUICK_LOGIN_ACCOUNTS.map((account) => (
                    <Button
                      key={account.role}
                      type="button"
                      variant="secondary"
                      className="w-full font-bold text-xs"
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
          className="language-switch mt-4"
          onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
        >
          <Icon name="language" />
          {locale === "fa" ? "English" : "فارسی"}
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
        <p>
          {locale === "fa"
            ? "ورود، انتقال و مصرف کالاها؛ همه در یک جریان روشن."
            : "Receive, move, and use stock in one clear flow."}
        </p>
      </aside>
    </main>
  );
}

export default LoginPage;
