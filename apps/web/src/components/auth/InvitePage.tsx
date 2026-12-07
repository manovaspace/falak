"use client";

import { Button, FieldMessage, Skeleton } from "@manovaspace/ui";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";
import { useAuthState } from "../../lib/auth";
import { useAuthOptions } from "../../lib/auth-options";
import {
  useTenantBrandingTheme,
  useTenantDocumentIdentity,
} from "../../lib/branding/use-tenant-document";
import { takeGoogleReturnError } from "../../lib/google-sign-in";
import { I18nProvider, type MessageKey, useI18n } from "../../lib/i18n";
import {
  accountPath,
  formatInviteExpiry,
  inviteTierHelpKey,
  signInIdentifierKind,
} from "../../lib/invite-acceptance";
import { useHostTenant } from "../../lib/tenant/use-host-tenant";
import { KitLocaleBridge } from "../../shared/kit-locale";
import Icon from "../Icon";
import { BootScreen } from "../loading/BootScreen";
import { ServerUnavailable } from "../loading/ServerUnavailable";
import { AuthShell } from "./AuthShell";
import { InviteAcceptStep } from "./invite/InviteAcceptStep";
import { InviteCreateStep } from "./invite/InviteCreateStep";
import { InviteEntryStep } from "./invite/InviteEntryStep";
import { InviteGoogleAction } from "./invite/InviteGoogleAction";
import { InviteChecking, InviteFailed } from "./invite/InvitePreviewStates";
import { InviteSignInStep } from "./invite/InviteSignInStep";
import { createInviteActions } from "./invite/invite-actions";
import type { InviteShell } from "./invite/types";
import { useInviteEntry } from "./invite/use-invite-entry";
import { useInviteForms } from "./invite/use-invite-forms";

function InviteContent() {
  const router = useRouter();
  const { locale, setLocale, t } = useI18n();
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

  const entry = useInviteEntry();
  const inviteChannel =
    entry.invite.kind === "ready"
      ? signInIdentifierKind(entry.invite.preview.channel)
      : "email";
  const forms = useInviteForms(inviteChannel);
  const actions = createInviteActions({ router, entry, forms });
  const { token, invite } = entry;

  const footer = (
    <div className="text-muted-foreground">
      <Button
        type="button"
        variant="ghost"
        size="touch"
        className="-ms-3 px-3"
        onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
      >
        <Icon name="language" />
        {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
      </Button>
    </div>
  );

  const shellTenant = tenant
    ? { name: tenant.name, logoUrl: tenant.branding.logo_url ?? null }
    : null;
  const shell: InviteShell = {
    tenant: shellTenant,
    footer,
    notice: noticeNode,
  };

  if (auth.status === "unavailable") {
    return <ServerUnavailable reason={auth.reason} />;
  }
  // A blocked session (not a member of this organization, for example) is not
  // sent away: an invitation is how that person gets in, so the page shows the
  // signed-out forms.
  if (forms.leaving || auth.status === "loading") {
    return <BootScreen />;
  }

  // No token yet: the form takes a code or a pasted link.
  if (!token) {
    return <InviteEntryStep shell={shell} entry={entry} actions={actions} />;
  }

  if (invite.kind === "idle" || invite.kind === "loading") {
    return <InviteChecking shell={shell} />;
  }

  if (invite.kind === "failed") {
    return (
      <InviteFailed
        shell={shell}
        invite={invite}
        entry={entry}
        actions={actions}
      />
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
      <div className="flex h-12 w-full" aria-hidden="true">
        <Skeleton className="w-full" />
      </div>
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
          <Button asChild className="h-12 w-full">
            <a href={invite.otherHost} rel="noreferrer">
              <span className="font-bold">
                {t("inviteOtherHostAction").replace("{org}", preview.org_name)}
              </span>
            </a>
          </Button>
        </div>
      </AuthShell>
    );
  }

  if (forms.readyNotice) {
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
          <Button asChild className="h-12 w-full">
            <Link href="/login">
              <span className="font-bold">{t("signIn")}</span>
            </Link>
          </Button>
        </div>
      </AuthShell>
    );
  }

  if (auth.status === "authenticated") {
    return (
      <InviteAcceptStep
        shell={shell}
        title={title}
        description={description}
        displayName={auth.session?.displayName.trim() ?? ""}
        forms={forms}
        actions={actions}
      />
    );
  }

  // Signed out. An existing account signs in; otherwise the person creates one.
  const signInMode = accountPath(preview) === "sign-in" || forms.forceSignIn;
  const channel = signInIdentifierKind(preview.channel);

  if (signInMode) {
    return (
      <InviteSignInStep
        shell={shell}
        title={title}
        description={description}
        google={googleBlock}
        channel={channel}
        token={invite.token}
        forms={forms}
        actions={actions}
      />
    );
  }

  return (
    <InviteCreateStep
      shell={shell}
      title={title}
      description={description}
      google={googleBlock}
      isPhone={channel === "phone"}
      token={invite.token}
      forms={forms}
      actions={actions}
    />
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
