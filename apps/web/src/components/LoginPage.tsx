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
import { useFeatureFlag } from "../lib/flags";
import { useI18n } from "../lib/i18n";
import { toLatinNumerals } from "../lib/numerals";
import Icon from "./Icon";

export interface LoginPageProps {
  onLogin: (phone: string, pin: string) => boolean;
}

export function LoginPage({ onLogin }: LoginPageProps) {
  const { locale, setLocale, t } = useI18n();
  const [phone, setPhone] = useState("");
  const [pin, setPin] = useState("");
  const [error, setError] = useState("");
  const showQuickLogin = useFeatureFlag("quickLogin");

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (!onLogin(phone.replace(/\s/g, ""), pin)) {
      setError(t("invalidLogin"));
    }
  };

  const handleQuickLogin = (quickPhone: string, quickPin: string) => {
    setPhone(quickPhone);
    setPin(quickPin);
    setError("");
    if (!onLogin(quickPhone, quickPin)) {
      setError(t("invalidLogin"));
    }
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
                <Label htmlFor="login-pin">{t("pin")}</Label>
                <Input
                  id="login-pin"
                  type="password"
                  inputMode="numeric"
                  autoComplete="current-password"
                  maxLength={4}
                  value={pin}
                  onChange={(event: React.ChangeEvent<HTMLInputElement>) => {
                    setPin(
                      toLatinNumerals(event.target.value).replace(/\D/g, ""),
                    );
                    setError("");
                  }}
                  placeholder="••••"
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
                className="w-full font-bold shadow-[0_7px_20px_rgb(23_107_69_/_18%)] h-11"
              >
                {t("login")}
              </Button>
            </form>

            {showQuickLogin && (
              <div className="dev-login-actions border-t border-dashed border-border pt-4">
                <div className="dev-login-divider text-xs font-semibold text-muted-foreground">
                  <span>{t("devQuickLogin")}</span>
                </div>
                <div className="dev-login-buttons mt-2 grid grid-cols-2 gap-2">
                  <Button
                    type="button"
                    variant="solid"
                    className="w-full min-h-11 font-bold text-xs"
                    onClick={() => handleQuickLogin("09120000000", "1111")}
                  >
                    {t("loginAsSystemAdmin")}
                  </Button>
                  <Button
                    type="button"
                    variant="solid"
                    className="w-full min-h-11 font-bold text-xs"
                    onClick={() => handleQuickLogin("09120000001", "1111")}
                  >
                    {t("loginAsAdmin")}
                  </Button>
                  <Button
                    type="button"
                    variant="solid"
                    className="w-full min-h-11 font-bold text-xs"
                    onClick={() => handleQuickLogin("09120000003", "1111")}
                  >
                    {t("loginAsSupervisor")}
                  </Button>
                  <Button
                    type="button"
                    variant="solid"
                    className="w-full min-h-11 font-bold text-xs"
                    onClick={() => handleQuickLogin("09120000002", "1111")}
                  >
                    {t("loginAsStaff")}
                  </Button>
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
