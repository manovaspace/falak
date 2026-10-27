"use client";

import {
  Button,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@manovaspace/ui";
import { useI18n } from "../lib/i18n";

export interface PendingAccessProps {
  onLogout: () => void;
}

/** Shown to an Orbit account that signed in but has no Fryto role yet. */
export function PendingAccess({ onLogout }: PendingAccessProps) {
  const { t } = useI18n();
  return (
    <main className="login-page">
      <div className="login-panel">
        <Card className="w-full border-border bg-card shadow-sm">
          <CardHeader className="space-y-1">
            <CardTitle className="text-xl font-bold tracking-tight">
              {t("pendingAccessTitle")}
            </CardTitle>
            <CardDescription className="text-sm text-muted-foreground">
              {t("pendingAccessBody")}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              type="button"
              variant="secondary"
              className="w-full font-bold"
              onClick={onLogout}
            >
              {t("logout")}
            </Button>
          </CardContent>
        </Card>
      </div>
    </main>
  );
}

export default PendingAccess;
