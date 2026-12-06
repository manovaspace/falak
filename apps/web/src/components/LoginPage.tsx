"use client";

import { Button, FieldMessage } from "@manovaspace/ui";
import Link from "next/link";
import type { MessageKey } from "../lib/i18n";
import { useI18n } from "../lib/i18n";
import type { LoginResult } from "../lib/login-failure";
import type { LoginMethod } from "../lib/login-method";
import { AuthShell } from "./auth/AuthShell";
import { LoginForm } from "./auth/login/LoginForm";
import { LoginMethods } from "./auth/login/LoginMethods";
import { useLoginPage } from "./auth/login/useLoginPage";
import Icon from "./Icon";

export type { LoginResult } from "../lib/login-failure";

export interface LoginPageProps {
  onLogin: (
    method: LoginMethod,
    identifier: string,
    password: string,
  ) => Promise<LoginResult>;
  /**
   * The tenant of the host the page was opened on, for a branded sign-in. Absent
   * on a host that names no tenant, which keeps the platform brand.
   */
  tenant?: { name: string; logoUrl: string | null } | null;
  /**
   * Starts a Google sign-in. Resolves to the copy key of a refusal, or null when
   * the browser is leaving for Google. Null or absent hides the button.
   */
  onGoogle?: (() => Promise<MessageKey | null>) | null;
  /** True while the Google availability is still read; holds the button's place. */
  googlePending?: boolean;
  /** A sign-in error the page was opened with, read once from the address bar. */
  notice?: MessageKey | null;
  /** Where the "I have an invitation" link goes. */
  inviteHref?: string;
  /**
   * Demo roles the API offers for a quick sign-in, one button each. Empty or
   * absent hides the block.
   */
  demoRoles?: string[];
  /**
   * Signs in as a demo role. The block shows only when this is given with
   * demoRoles.
   */
  onDemoLogin?: ((role: string) => Promise<LoginResult>) | null;
}

const NO_DEMO_ROLES: string[] = [];

const NOTICE_ID = "login-notice";

export function LoginPage({
  onLogin,
  tenant = null,
  onGoogle = null,
  googlePending = false,
  notice = null,
  inviteHref = "/invite",
  demoRoles = NO_DEMO_ROLES,
  onDemoLogin = null,
}: LoginPageProps) {
  const { locale, setLocale, t } = useI18n();
  const login = useLoginPage({ onLogin, onGoogle, notice, onDemoLogin });

  const title = tenant
    ? t("loginTitleTenant").replace("{name}", tenant.name)
    : t("loginTitle");

  const footer = (
    <div className="flex w-full items-center justify-between gap-2">
      <Button
        type="button"
        variant="ghost"
        className="-ms-3 min-h-11 gap-2 px-3 text-muted-foreground shadow-none"
        onClick={() => setLocale(locale === "fa" ? "en" : "fa")}
      >
        <Icon name="language" />
        {locale === "fa" ? t("languageEnglish") : t("languagePersian")}
      </Button>
      <Link
        href="/privacy"
        className="inline-flex min-h-11 items-center px-3 text-xs text-muted-foreground underline underline-offset-2 hover:text-foreground focus-visible:outline-2 focus-visible:outline-primary"
      >
        {t("privacyPolicy")}
      </Link>
    </div>
  );

  return (
    <AuthShell
      tenant={tenant}
      title={title}
      footer={footer}
      notice={
        login.shownNotice ? (
          <FieldMessage
            ref={login.noticeRef}
            id={NOTICE_ID}
            variant="error"
            role="alert"
            tabIndex={-1}
          >
            {t(login.shownNotice)}
          </FieldMessage>
        ) : null
      }
    >
      {login.view === "methods" ? (
        <LoginMethods
          login={login}
          onGoogle={onGoogle}
          googlePending={googlePending}
          inviteHref={inviteHref}
          demoRoles={demoRoles}
          onDemoLogin={onDemoLogin}
        />
      ) : (
        <LoginForm login={login} />
      )}
    </AuthShell>
  );
}

export default LoginPage;
