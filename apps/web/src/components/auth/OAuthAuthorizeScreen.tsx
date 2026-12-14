"use client";

import {
  Alert,
  AlertDescription,
  Badge,
  Button,
  Card,
  CardContent,
  FieldMessage,
  SelectableOptionCard,
} from "@manovaspace/ui";
import { useSearchParams } from "next/navigation";
import { Suspense, useEffect, useMemo, useState } from "react";
import { useAuthState } from "../../lib/auth";
import {
  AuthError,
  demoSignIn,
  loadOrgs,
  signIn,
  signOut,
} from "../../lib/auth-client";
import { useDemoAccounts } from "../../lib/demo-accounts";
import { I18nProvider, type MessageKey, useI18n } from "../../lib/i18n";
import {
  type LoginMethod,
  normalizeAccountIdentifier,
} from "../../lib/login-method";
import {
  buildOAuthCallbackUrl,
  issueOAuthAuthorizationCode,
  type OAuthAuthorizeRequest,
  OAuthConsentError,
  parseOAuthAuthorizeParams,
  type ResolvedOAuthClient,
  requestMcpAccess,
  resolveOAuthClient,
} from "../../lib/oauth-authorize";
import { toE164IranMobile } from "../../lib/phone";
import { KitLocaleBridge } from "../../shared/kit-locale";
import LoginPage, { type LoginResult } from "../LoginPage";
import { BootScreen } from "../loading/BootScreen";
import { ServerUnavailable } from "../loading/ServerUnavailable";
import { AuthShell } from "./AuthShell";

async function loginForOAuth(
  method: LoginMethod,
  typed: string,
  password: string,
): Promise<LoginResult> {
  const identifier =
    method === "mobile"
      ? toE164IranMobile(typed)
      : normalizeAccountIdentifier(typed);
  if (!identifier) {
    return method === "mobile" ? "invalid-phone" : "invalid-identifier";
  }
  try {
    await signIn(identifier, password, null);
    return "ok";
  } catch (error) {
    if (error instanceof AuthError) {
      if (error.kind === "invalid") return "invalid";
      if (error.kind === "org") return "no-org";
    }
    return "unavailable";
  }
}

async function demoLoginForOAuth(role: string): Promise<LoginResult> {
  try {
    await demoSignIn(role, null);
    return "ok";
  } catch (error) {
    if (error instanceof AuthError && error.kind === "org") return "no-org";
    return "unavailable";
  }
}

function ConsentContent({ request }: { request: OAuthAuthorizeRequest }) {
  const { locale, setLocale, t } = useI18n();
  const auth = useAuthState();
  const demoRoles = useDemoAccounts();

  const [client, setClient] = useState<ResolvedOAuthClient | null>(null);
  const [clientError, setClientError] = useState<MessageKey | null>(null);
  const [selectedOrgId, setSelectedOrgId] = useState<string>("");
  const [submitError, setSubmitError] = useState<MessageKey | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [requestStatus, setRequestStatus] = useState<
    "idle" | "sending" | "sent" | "error"
  >("idle");

  useEffect(() => {
    if (auth.status !== "authenticated") return;
    void loadOrgs();
    let cancelled = false;
    setClientError(null);
    resolveOAuthClient(request)
      .then((resolved) => {
        if (!cancelled) setClient(resolved);
      })
      .catch((error: unknown) => {
        if (cancelled) return;
        setClientError(
          error instanceof OAuthConsentError && error.kind === "invalid_request"
            ? "oauthInvalidRequest"
            : "oauthApproveFailed",
        );
      });
    return () => {
      cancelled = true;
    };
  }, [auth.status, request]);

  const orgs = auth.status === "authenticated" ? auth.session.orgs : [];
  const activeOrgId =
    auth.status === "authenticated" ? (auth.session.org?.id ?? "") : "";

  useEffect(() => {
    if (selectedOrgId || orgs.length === 0) return;
    if (activeOrgId && orgs.some((o) => o.id === activeOrgId)) {
      setSelectedOrgId(activeOrgId);
    } else if (orgs.length === 1 && orgs[0]) {
      setSelectedOrgId(orgs[0].id);
    }
  }, [activeOrgId, orgs, selectedOrgId]);

  if (auth.status === "unavailable") {
    return <ServerUnavailable reason={auth.reason} />;
  }
  if (auth.status === "anonymous") {
    return (
      <LoginPage
        onLogin={loginForOAuth}
        demoRoles={demoRoles}
        onDemoLogin={demoLoginForOAuth}
      />
    );
  }
  if (auth.status !== "authenticated" || !auth.session.orgsLoaded) {
    return <BootScreen />;
  }

  const footer = (
    <div className="flex w-full items-center justify-between gap-2">
      <Button
        type="button"
        variant="ghost"
        className="-ms-3"
        onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
      >
        {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
      </Button>
      <Button type="button" variant="ghost" onClick={() => void signOut()}>
        {t("oauthSwitchAccount")}
      </Button>
    </div>
  );

  if (clientError) {
    return (
      <AuthShell tenant={null} title={t("oauthAuthorizeTitle")} footer={footer}>
        <Alert variant="destructive">
          <AlertDescription>{t(clientError)}</AlertDescription>
        </Alert>
      </AuthShell>
    );
  }

  if (!client) {
    return <BootScreen />;
  }

  const handleApprove = async () => {
    if (!selectedOrgId) return;
    setSubmitError(null);
    setSubmitting(true);
    try {
      const res = await issueOAuthAuthorizationCode(request, selectedOrgId);
      window.location.assign(
        buildOAuthCallbackUrl(request.redirectUri, {
          code: res.code,
          state: request.state,
        }),
      );
    } catch (error: unknown) {
      setSubmitting(false);
      if (error instanceof OAuthConsentError && error.kind === "forbidden") {
        setSubmitError("oauthForbidden");
      } else {
        setSubmitError("oauthApproveFailed");
      }
    }
  };

  const handleDeny = () => {
    window.location.assign(
      buildOAuthCallbackUrl(request.redirectUri, {
        error: "access_denied",
        state: request.state,
      }),
    );
  };

  return (
    <AuthShell
      tenant={null}
      title={t("oauthAuthorizeTitleWithClient").replace(
        "{client}",
        client.clientName,
      )}
      description={t("oauthAuthorizeSubtitle")}
      footer={footer}
    >
      <div className="flex flex-col gap-4">
        <Card>
          <CardContent className="flex flex-col gap-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <span className="text-sm font-medium">{client.clientName}</span>
              <div className="flex flex-wrap items-center gap-1.5">
                {(client.scopes.length > 0
                  ? client.scopes
                  : request.scopes
                ).map((scope) => (
                  <Badge key={scope} variant="secondary">
                    {scope === "mcp:write"
                      ? t("oauthScopeMcpWrite")
                      : scope === "mcp:read"
                        ? t("oauthScopeMcpRead")
                        : scope}
                  </Badge>
                ))}
              </div>
            </div>
            <p className="text-sm text-muted-foreground">
              {(client.scopes.length > 0
                ? client.scopes
                : request.scopes
              ).includes("mcp:write")
                ? t("oauthReadWriteNotice")
                : t("oauthReadOnlyNotice")}
            </p>
          </CardContent>
        </Card>

        {orgs.length === 0 ? (
          <FieldMessage variant="error">{t("oauthNoOrgs")}</FieldMessage>
        ) : (
          <fieldset className="flex flex-col gap-2">
            <legend className="mb-1 text-xs font-semibold text-foreground">
              {t("oauthOrgLabel")}
            </legend>
            {orgs.map((org) => (
              <SelectableOptionCard
                key={org.id}
                name="oauth-org"
                value={org.id}
                selected={selectedOrgId === org.id}
                onSelect={() => setSelectedOrgId(org.id)}
                label={org.name}
              />
            ))}
          </fieldset>
        )}

        {submitError ? (
          <div className="flex flex-col gap-2">
            <FieldMessage variant="error" role="alert">
              {t(submitError)}
            </FieldMessage>
            {submitError === "oauthForbidden" ? (
              <div className="flex flex-wrap items-center gap-2">
                {requestStatus === "sent" ? (
                  <FieldMessage variant="success">
                    {t("oauthRequestAccessSent")}
                  </FieldMessage>
                ) : (
                  <Button
                    type="button"
                    variant="outline"
                    disabled={requestStatus === "sending"}
                    onClick={() => {
                      setRequestStatus("sending");
                      void requestMcpAccess(client.clientName)
                        .then(() => setRequestStatus("sent"))
                        .catch(() => setRequestStatus("error"));
                    }}
                  >
                    {t("oauthRequestAccess")}
                  </Button>
                )}
                {requestStatus === "error" ? (
                  <FieldMessage variant="error">
                    {t("oauthRequestAccessFailed")}
                  </FieldMessage>
                ) : null}
              </div>
            ) : null}
          </div>
        ) : null}

        <div className="flex flex-col gap-2 sm:flex-row">
          <Button
            type="button"
            className="flex-1"
            disabled={!selectedOrgId || submitting || orgs.length === 0}
            onClick={() => void handleApprove()}
          >
            {submitting ? t("oauthApproving") : t("oauthApprove")}
          </Button>
          <Button
            type="button"
            variant="outline"
            disabled={submitting}
            onClick={handleDeny}
          >
            {t("oauthDeny")}
          </Button>
        </div>
      </div>
    </AuthShell>
  );
}

function InvalidOAuthScreen() {
  const { t } = useI18n();
  return (
    <AuthShell tenant={null} title={t("oauthAuthorizeTitle")}>
      <Alert variant="destructive">
        <AlertDescription>{t("oauthInvalidRequest")}</AlertDescription>
      </Alert>
    </AuthShell>
  );
}

function OAuthAuthorizeContent() {
  const searchParams = useSearchParams();
  const request = useMemo(
    () =>
      parseOAuthAuthorizeParams(
        searchParams,
        typeof window !== "undefined" ? window.location.origin : undefined,
      ),
    [searchParams],
  );
  if (!request) {
    return <InvalidOAuthScreen />;
  }
  return <ConsentContent request={request} />;
}

export default function OAuthAuthorizeScreen() {
  return (
    <I18nProvider>
      <KitLocaleBridge>
        <Suspense fallback={<BootScreen />}>
          <OAuthAuthorizeContent />
        </Suspense>
      </KitLocaleBridge>
    </I18nProvider>
  );
}
