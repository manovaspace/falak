"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import LoginPage, { type LoginResult } from "../../../components/LoginPage";
import { BootScreen } from "../../../components/loading/BootScreen";
import { ServerUnavailable } from "../../../components/loading/ServerUnavailable";
import { useAccessBlock, useAuthState } from "../../../lib/auth";
import { AuthError, demoSignIn, signIn } from "../../../lib/auth-client";
import { useAuthOptions } from "../../../lib/auth-options";
import {
  useTenantBrandingTheme,
  useTenantDocumentIdentity,
} from "../../../lib/branding/use-tenant-document";
import { useDemoAccounts } from "../../../lib/demo-accounts";
import {
  startGoogleSignIn,
  takeGoogleReturnError,
} from "../../../lib/google-sign-in";
import { I18nProvider, type MessageKey, useI18n } from "../../../lib/i18n";
import {
  type LoginMethod,
  normalizeAccountIdentifier,
} from "../../../lib/login-method";
import { toE164IranMobile } from "../../../lib/phone";
import { useHostTenant } from "../../../lib/tenant/use-host-tenant";
import { KitLocaleBridge } from "../../../shared/kit-locale";

async function handleLogin(
  method: LoginMethod,
  typed: string,
  password: string,
  orgId: string | null,
): Promise<LoginResult> {
  let identifier: string | null;
  if (method === "mobile") {
    identifier = toE164IranMobile(typed);
    if (!identifier) return "invalid-phone";
  } else {
    identifier = normalizeAccountIdentifier(typed);
    if (!identifier) return "invalid-identifier";
  }
  try {
    await signIn(identifier, password, orgId);
    return "ok";
  } catch (error) {
    return failureResult(error);
  }
}

/** A demo sign-in: the same outcomes as handleLogin, with no typed fields. */
async function handleDemoLogin(
  role: string,
  orgId: string | null,
): Promise<LoginResult> {
  try {
    await demoSignIn(role, orgId);
    return "ok";
  } catch (error) {
    return failureResult(error);
  }
}

function failureResult(error: unknown): LoginResult {
  if (error instanceof AuthError) {
    if (error.kind === "invalid") return "invalid";
    if (error.kind === "org") return "no-org";
  }
  return "unavailable";
}

function LoginRouteContent() {
  const router = useRouter();
  const { t } = useI18n();
  const auth = useAuthState();
  const accessBlock = useAccessBlock();
  const { tenant, ready: tenantReady } = useHostTenant();
  const authOptions = useAuthOptions();
  const demoRoles = useDemoAccounts();
  // A refused Google sign-in comes back as ?error=; it is read once, then the
  // address bar is cleaned, and the page keeps the copy.
  const [notice, setNotice] = useState<MessageKey | null>(null);
  useEffect(() => {
    const key = takeGoogleReturnError();
    if (key) setNotice(key);
  }, []);

  // A tenant host brands its own sign-in page before anyone has signed in: the
  // palette, the name in the tab and the icon come from the public tenant
  // answer. A host that names no tenant keeps the platform brand.
  useTenantBrandingTheme(
    tenant?.branding ?? null,
    tenant?.orgId ?? null,
    tenantReady,
  );
  useTenantDocumentIdentity(
    tenant?.name ?? t("appName"),
    t("signIn"),
    tenant?.branding.icon_url ?? null,
  );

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
  // The tenant host names its organization; the API binds it at sign-in.
  const onLogin = (method: LoginMethod, typed: string, password: string) =>
    handleLogin(method, typed, password, tenant?.orgId ?? null);
  const onDemoLogin = (role: string) =>
    handleDemoLogin(role, tenant?.orgId ?? null);
  // Google is offered only on a tenant host, where the API knows the tenant.
  const onGoogle =
    authOptions.google && tenant
      ? () => startGoogleSignIn({ slug: tenant.slug })
      : null;
  return (
    <LoginPage
      onLogin={onLogin}
      onGoogle={onGoogle}
      googlePending={tenant !== null && !authOptions.ready}
      demoRoles={demoRoles}
      onDemoLogin={onDemoLogin}
      notice={notice}
      tenant={
        tenant
          ? { name: tenant.name, logoUrl: tenant.branding.logo_url ?? null }
          : null
      }
    />
  );
}

export default function LoginRoutePage() {
  return (
    <I18nProvider>
      <KitLocaleBridge>
        <LoginRouteContent />
      </KitLocaleBridge>
    </I18nProvider>
  );
}
