"use client";

import {
  Button,
  Card,
  CardContent,
  Input,
  Label,
  LockIcon,
  Skeleton,
} from "@manovaspace/ui";
import { type ReactNode, useState } from "react";
import { useStaffSession } from "../../lib/auth";
import { useI18n } from "../../lib/i18n";

export function StaffAuthGate({ children }: { children: ReactNode }) {
  const { session, loading, loginWithToken, logout } = useStaffSession();
  const { t } = useI18n();
  const [tokenInput, setTokenInput] = useState("");
  const [error, setError] = useState("");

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

  // Not signed in: Show staff token login (dev/testing)
  if (!session) {
    const handleLogin = (e: React.FormEvent) => {
      e.preventDefault();
      if (!tokenInput.trim()) {
        setError("Token is required");
        return;
      }
      try {
        loginWithToken(tokenInput.trim());
      } catch (err) {
        setError(err instanceof Error ? err.message : "Invalid token");
      }
    };

    return (
      <div className="flex min-h-screen w-full items-center justify-center bg-background p-4">
        <Card className="w-full max-w-md border-border shadow-md">
          <CardContent className="pt-6">
            <div className="flex flex-col items-center gap-2 text-center mb-6">
              <div className="flex size-12 items-center justify-center rounded-full bg-primary/10 text-primary">
                <LockIcon className="size-6" />
              </div>
              <h1 className="text-xl font-bold tracking-tight text-foreground">
                {t("token_login_title")}
              </h1>
              <p className="text-xs text-muted-foreground">
                {t("token_login_desc")}
              </p>
            </div>

            <form onSubmit={handleLogin} className="flex flex-col gap-4">
              <div className="flex flex-col gap-2">
                <Label htmlFor="staff-token" className="text-xs font-semibold">
                  JWT Bearer Token
                </Label>
                <Input
                  id="staff-token"
                  type="password"
                  placeholder={t("token_input_placeholder")}
                  value={tokenInput}
                  onChange={(e) => {
                    setTokenInput(e.target.value);
                    setError("");
                  }}
                  className="font-mono text-xs"
                />
                {error && (
                  <span className="text-xs text-destructive">{error}</span>
                )}
              </div>

              <Button type="submit" className="w-full font-semibold">
                {t("submit_login")}
              </Button>
            </form>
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
