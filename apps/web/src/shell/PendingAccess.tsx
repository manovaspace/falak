"use client";

import { Button } from "@manovaspace/ui";
import { GateScreen } from "../components/GateScreen";
import Icon from "../components/Icon";
import { useDocumentPageTitle } from "../lib/branding/use-tenant-document";
import { useI18n } from "../lib/i18n";

export interface PendingAccessProps {
  onLogout: () => void;
}

/** Shown to an Orbit account that signed in but has no Falak role yet. */
export function PendingAccess({ onLogout }: PendingAccessProps) {
  const { t } = useI18n();
  useDocumentPageTitle(t("pendingAccessTitle"));
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center bg-background px-4 py-10 text-foreground">
      <GateScreen
        icon={<Icon name="user" className="size-7" />}
        title={t("pendingAccessTitle")}
        description={t("pendingAccessBody")}
        actions={
          <Button
            type="button"
            variant="secondary"
            size="touch"
            className="w-full"
            onClick={onLogout}
          >
            {t("logout")}
          </Button>
        }
      />
    </main>
  );
}

export default PendingAccess;
