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
import { type FormEvent, useState } from "react";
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

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (submitting) return;
    setSubmitting(true);
    setError("");
    const result = await onLogin(phone, password);
    setSubmitting(false);
    if (result === "invalid-phone") setError(t("invalidPhone"));
    else if (result === "unavailable") setError(t("loginUnavailable"));
    else if (result === "invalid") setError(t("invalidLogin"));
  };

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
