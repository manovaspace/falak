"use client";

import { useRouter } from "next/navigation";
import { useEffect } from "react";
import LoginPage, { type LoginResult } from "../../../components/LoginPage";
import { BootScreen } from "../../../components/loading/BootScreen";
import { ServerUnavailable } from "../../../components/loading/ServerUnavailable";
import { useAccessBlock, useAuthState } from "../../../lib/auth";
import { AuthError, signIn } from "../../../lib/auth-client";
import {
  useTenantBrandingTheme,
  useTenantDocumentIdentity,
} from "../../../lib/branding/use-tenant-document";
import { I18nProvider, useI18n } from "../../../lib/i18n";
import { KitLocaleBridge } from "../../../lib/kit-locale";
import { toE164IranMobile } from "../../../lib/phone";
import { useHostTenant } from "../../../lib/tenant/use-host-tenant";

async function handleLogin(
  phone: string,
  password: string,
  orgId: string | null,
): Promise<LoginResult> {
  const identifier = toE164IranMobile(phone);
  if (!identifier) return "invalid-phone";
  try {
    await signIn(identifier, password, orgId);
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
  const { t } = useI18n();
  const auth = useAuthState();
  const accessBlock = useAccessBlock();
  const { tenant, ready: tenantReady } = useHostTenant();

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
    t("appTagline"),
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
  const onLogin = (phone: string, password: string) =>
    handleLogin(phone, password, tenant?.orgId ?? null);
  return (
    <LoginPage
      onLogin={onLogin}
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
