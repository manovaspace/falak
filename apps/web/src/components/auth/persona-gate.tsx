"use client";

import { Button, Input } from "@manovaspace/ui";
import type { ReactNode } from "react";
import { type FormEvent, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";

export function PersonaGate({ children }: { children: ReactNode }) {
  const {
    session,
    ready,
    authenticated,
    login,
    lock,
    requestOTP,
    verifyOTP,
    refreshSession,
  } = useAuth();
  const t = useT();
  const [mode, setMode] = useState<"otp" | "password">("otp");
  const [phone, setPhone] = useState("");
  const [code, setCode] = useState("");
  const [otpSent, setOtpSent] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");

  if (!ready)
    return (
      <main className="fryto-ops mx-auto flex min-h-dvh w-full items-center justify-center px-4">
        <p>{t("common.loading")}</p>
      </main>
    );
  if (authenticated && session?.roles.length) return children;

  if (authenticated) {
    return (
      <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col justify-center px-4 py-8">
        <p className="text-sm font-semibold tracking-wide uppercase">
          {t("login.brand")}
        </p>
        <h1 className="mt-2 text-3xl font-bold">{t("login.pendingTitle")}</h1>
        <p className="mt-2 text-sm text-muted-foreground">
          {t("login.pendingHint", { subject: session?.subject ?? "" })}
        </p>
        {error ? (
          <p className="mt-4 text-sm text-destructive" role="alert">
            {error}
          </p>
        ) : null}
        <div className="mt-6 flex flex-wrap gap-2">
          <Button
            variant="outline"
            disabled={busy}
            onClick={() => void checkAccess()}
          >
            {busy ? t("common.loading") : t("login.checkAccess")}
          </Button>
          <Button variant="outline" onClick={lock}>
            {t("login.signOut")}
          </Button>
        </div>
      </main>
    );
  }

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setBusy(true);
    setError("");
    try {
      if (mode === "password") await login(email.trim(), password);
      else await verifyOTP(phone.trim(), code.trim());
    } catch {
      setError(t("login.authFailed"));
    } finally {
      setBusy(false);
    }
  }

  async function sendCode() {
    setBusy(true);
    setError("");
    try {
      await requestOTP(phone.trim());
      setOtpSent(true);
    } catch {
      setError(t("login.otpRequestFailed"));
    } finally {
      setBusy(false);
    }
  }

  async function checkAccess() {
    setBusy(true);
    setError("");
    try {
      await refreshSession();
    } catch {
      setError(t("login.authFailed"));
    } finally {
      setBusy(false);
    }
  }

  return (
    <main className="fryto-ops mx-auto flex min-h-dvh w-full max-w-lg flex-col justify-center px-4 py-8">
      <p className="text-sm font-semibold tracking-wide uppercase">
        {t("login.brand")}
      </p>
      <h1 className="mt-2 text-3xl font-bold">{t("login.title")}</h1>
      <p className="mt-2 text-sm text-muted-foreground">{t("login.hint")}</p>
      <div className="mt-6 flex gap-2">
        <Button
          type="button"
          variant={mode === "otp" ? "default" : "outline"}
          onClick={() => {
            setMode("otp");
            setError("");
          }}
        >
          {t("login.phoneOtp")}
        </Button>
        <Button
          type="button"
          variant={mode === "password" ? "default" : "outline"}
          onClick={() => {
            setMode("password");
            setError("");
          }}
        >
          {t("login.emailPassword")}
        </Button>
      </div>
      <form className="mt-8 grid gap-4" onSubmit={submit}>
        {mode === "otp" ? (
          <>
            <div className="grid gap-2 text-sm font-medium">
              <label htmlFor="login-phone">{t("login.phone")}</label>
              <Input
                id="login-phone"
                type="tel"
                inputMode="tel"
                autoComplete="tel"
                required
                value={phone}
                onChange={(event) => {
                  setPhone(event.target.value);
                  setOtpSent(false);
                  setCode("");
                }}
              />
            </div>
            {otpSent ? (
              <div className="grid gap-2 text-sm font-medium">
                <label htmlFor="login-code">{t("login.code")}</label>
                <Input
                  id="login-code"
                  inputMode="numeric"
                  autoComplete="one-time-code"
                  required
                  maxLength={8}
                  value={code}
                  onChange={(event) =>
                    setCode(event.target.value.replace(/\D/g, ""))
                  }
                />
              </div>
            ) : null}
            <Button
              type="button"
              variant="outline"
              disabled={busy || !phone.trim()}
              onClick={() => void sendCode()}
            >
              {otpSent ? t("login.resendCode") : t("login.sendCode")}
            </Button>
          </>
        ) : (
          <>
            <div className="grid gap-2 text-sm font-medium">
              <label htmlFor="login-email">{t("login.email")}</label>
              <Input
                id="login-email"
                type="email"
                autoComplete="username"
                required
                value={email}
                onChange={(event) => setEmail(event.target.value)}
              />
            </div>
            <div className="grid gap-2 text-sm font-medium">
              <label htmlFor="login-password">{t("login.password")}</label>
              <Input
                id="login-password"
                type="password"
                autoComplete="current-password"
                required
                value={password}
                onChange={(event) => setPassword(event.target.value)}
              />
            </div>
          </>
        )}
        {error ? (
          <p className="text-sm text-destructive" role="alert">
            {error}
          </p>
        ) : null}
        {mode === "password" || otpSent ? (
          <Button type="submit" disabled={busy}>
            {busy
              ? t("common.loading")
              : mode === "otp"
                ? t("login.verifyCode")
                : t("login.submit")}
          </Button>
        ) : null}
      </form>
    </main>
  );
}
