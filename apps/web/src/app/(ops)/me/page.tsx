"use client";

import { SystemVersion } from "@manovaspace/versioning";
import { useRouter } from "next/navigation";
import webPackage from "../../../../package.json";
import LanguageSettings from "../../../components/LanguageSettings";
import ProfilePage from "../../../components/ProfilePage";
import { useShellOrg } from "../../../components/shell-org";
import WorkspaceSwitcher from "../../../components/workspace-switcher";
import { useAuthState, useCurrentUser } from "../../../lib/auth";
import { signOut, updateDisplayName } from "../../../lib/auth-client";
import { useI18n } from "../../../lib/i18n";
import { useStore } from "../../../lib/store";
import { systemVersionLabels } from "../../../lib/system-version";

/** The account page: profile, language, organization and sign out. */
export default function MeRoute() {
  const router = useRouter();
  useStore();
  const activeUser = useCurrentUser();
  const auth = useAuthState();
  const { locale, t } = useI18n();
  const { org, orgs, onSwitchOrg } = useShellOrg();
  if (!activeUser) return null;

  return (
    <div className="grid gap-8">
      <ProfilePage
        user={activeUser}
        displayName={auth.session?.displayName ?? ""}
        onSaveName={updateDisplayName}
        onBack={() => router.back()}
        onLogout={() => {
          void signOut();
          router.push("/login");
        }}
      />
      <LanguageSettings />
      {org && (
        <section
          aria-labelledby="me-organization-heading"
          className="space-y-2"
        >
          <h2 id="me-organization-heading" className="text-base font-semibold">
            {t("orgTitle")}
          </h2>
          <WorkspaceSwitcher
            org={org}
            orgs={orgs}
            activeOrgId={org.id}
            onSwitch={onSwitchOrg}
          />
        </section>
      )}
      <div className="lg:hidden">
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
  );
}
