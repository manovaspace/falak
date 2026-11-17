"use client";

import { Button, Card, CardContent, LockIcon, Skeleton } from "@manovaspace/ui";
import { type ReactNode, useEffect, useState } from "react";
import { useStaffSession } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";

export function StaffAuthGate({ children }: { children: ReactNode }) {
  const { session, loading, logout } = useStaffSession();
  const { t } = useI18n();
  const [authFailed, setAuthFailed] = useState(false);

  // The OIDC callback returns failed sign-ins to the console with auth=failed.
  useEffect(() => {
    setAuthFailed(
      new URLSearchParams(window.location.search).get("auth") === "failed",
    );
  }, []);

  if (loading) {
    return (
      <div className="flex h-screen w-full items-center justify-center p-6">
        <div className="flex w-full max-w-md flex-col gap-4">
          <Skeleton className="h-8 w-48" />
          <Skeleton className="h-32 w-full" />
        </div>
      </div>
    );
  }

  // Not signed in: start the Keycloak sign-in flow.
  if (!session) {
    return (
      <div className="flex min-h-screen w-full items-center justify-center bg-background p-4">
        <Card className="w-full max-w-md border-border shadow-md">
          <CardContent className="pt-6">
            <div className="flex flex-col items-center gap-2 text-center mb-6">
              <div className="flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
                <LockIcon className="size-6" />
              </div>
              <h1 className="text-xl font-bold tracking-tight text-foreground">
                {t("sign_in_title")}
              </h1>
              <p className="text-xs text-muted-foreground">
                {t("sign_in_desc")}
              </p>
            </div>

            <div className="flex flex-col gap-4">
              {authFailed && (
                <p
                  role="alert"
                  className="text-center text-xs text-destructive"
                >
                  {t("sign_in_failed")}
                </p>
              )}

              <Button
                type="button"
                className="w-full font-semibold"
                onClick={() => window.location.assign("/auth/login")}
              >
                {t("sign_in")}
              </Button>
            </div>
          </CardContent>
        </Card>
      </div>
    );
  }

  // Signed in but missing staff role
  if (!session.isStaff) {
    return (
      <div className="flex min-h-screen w-full items-center justify-center bg-background p-4">
        <Card className="w-full max-w-md border-destructive/30 bg-destructive/5 shadow-md">
          <CardContent className="pt-6 text-center">
            <div className="flex size-12 items-center justify-center rounded-full bg-destructive/10 text-destructive mx-auto mb-4">
              <LockIcon className="size-6" />
            </div>
            <h1 className="text-xl font-bold tracking-tight text-destructive mb-2">
              {t("no_permission_title")}
            </h1>
            <p className="text-xs text-muted-foreground mb-6">
              {t("no_permission_desc")}
            </p>
            <Button variant="outline" onClick={logout} className="w-full">
              {t("logout")}
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  return <>{children}</>;
}
