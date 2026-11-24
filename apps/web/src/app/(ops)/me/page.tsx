"use client";

import { Button } from "@manovaspace/ui";
import { SystemVersion } from "@manovaspace/versioning";
import { useRouter } from "next/navigation";
import webPackage from "../../../../package.json";
import LanguageSettings from "../../../components/LanguageSettings";
import { AccountActions } from "../../../components/me/AccountActions";
import { SignInMethods } from "../../../components/me/SignInMethods";
import OrgWorkspaceSwitcher from "../../../components/org-workspace-switcher";
import ProfilePage from "../../../components/ProfilePage";
import { useShellOrg } from "../../../components/shell-org";
import { useAuthState, useCurrentUser } from "../../../lib/auth";
import { signOut, updateDisplayName } from "../../../lib/auth-client";
import { useI18n } from "../../../lib/i18n";
import { systemVersionLabels } from "../../../lib/system-version";
import { useHostTenant } from "../../../lib/tenant/use-host-tenant";

/** The account page: profile, language, organization and sign out. */
export default function MeRoute() {
  const router = useRouter();
  const activeUser = useCurrentUser();
  const auth = useAuthState();
  const { locale, t } = useI18n();
  const { org, orgs, onSwitchOrg } = useShellOrg();
  const { tenant } = useHostTenant();
  if (!activeUser) return null;

  return (
    <div className="page !pt-1 !pb-28 lg:!pb-4">
      <div className="mx-auto grid max-w-2xl gap-6">
        <ProfilePage
          user={activeUser}
          displayName={auth.session?.displayName ?? ""}
          onSaveName={updateDisplayName}
          onBack={() => router.back()}
        />
        <SignInMethods slug={tenant?.slug ?? null} />
        <section aria-label={t("language")}>
          {/* LanguageSettings renders its own "language" heading. */}
          <LanguageSettings />
        </section>
        {org && (
          <section
            aria-labelledby="me-organization-heading"
            className="grid gap-2"
          >
            <h2
              id="me-organization-heading"
              className="m-0 text-sm font-semibold text-foreground"
            >
              {t("orgTitle")}
            </h2>
            <div className="rounded-xl border border-border bg-card p-3">
              <OrgWorkspaceSwitcher
                org={org}
                orgs={orgs}
                activeOrgId={org.id}
                onSwitch={onSwitchOrg}
              />
            </div>
          </section>
        )}
        <AccountActions subject={auth.session?.subject ?? null} />
        <Button
          variant="outline"
          className="min-h-11 w-full text-destructive"
          onClick={() => {
            void signOut();
            router.push("/login");
          }}
        >
          {t("logout")}
        </Button>
        <div className="text-xs text-muted-foreground lg:hidden">
          <SystemVersion
            placement="inline"
            fetchOnOpen
            locale={locale === "fa" ? "fa-IR" : "en-US"}
            persianDigits={locale === "fa"}
            packageVersion={webPackage.version}
            labels={systemVersionLabels(t)}
          />
        </div>
      </div>
    </div>
  );
}
