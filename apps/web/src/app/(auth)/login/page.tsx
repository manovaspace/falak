"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import LoginPage, { type LoginResult } from "../../../components/LoginPage";
import { BootScreen } from "../../../components/loading/BootScreen";
import { ServerUnavailable } from "../../../components/loading/ServerUnavailable";
import { useAccessBlock, useAuthState } from "../../../lib/auth";
import { AuthError, signIn } from "../../../lib/auth-client";
import { I18nProvider } from "../../../lib/i18n";
import { toE164IranMobile } from "../../../lib/phone";

async function handleLogin(
  phone: string,
  password: string,
): Promise<LoginResult> {
  const identifier = toE164IranMobile(phone);
  if (!identifier) return "invalid-phone";
  try {
    await signIn(identifier, password);
    return "ok";
  } catch (error) {
    if (error instanceof AuthError) {
      if (error.kind === "invalid") return "invalid";
      if (error.kind === "org") return "no-org";
    }
    return "unavailable";
  }
}

function LoginRouteContent() {
  const router = useRouter();
  const auth = useAuthState();
  const accessBlock = useAccessBlock();

  useEffect(() => {
    if (
      auth.status === "authenticated" ||
      auth.status === "blocked" ||
      accessBlock !== null
    ) {
      router.replace("/");
    }
  }, [auth.status, accessBlock, router]);

  if (auth.status === "unavailable") {
    return <ServerUnavailable reason={auth.reason} />;
  }
  if (auth.status !== "anonymous" || accessBlock !== null) {
    return <BootScreen />;
  }
  return <LoginPage onLogin={handleLogin} />;
}

export default function LoginRoutePage() {
  return (
    <I18nProvider>
      <LoginRouteContent />
    </I18nProvider>
  );
}
