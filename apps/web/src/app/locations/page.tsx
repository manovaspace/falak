"use client";

import Link from "next/link";
import { LocationTreeEditor } from "@/components/admin";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";

export default function LocationsPage() {
  const { canManageCatalog } = useAuth();
  const t = useT();

  if (!canManageCatalog) {
    return (
      <AppShell>
        <p className="text-foreground">{t("locations.staffDenied")}</p>
        <Link href="/" className="text-primary underline">
          {t("common.backHome")}
        </Link>
      </AppShell>
    );
  }

  return (
    <AppShell>
      <div className="space-y-4">
        <h1 className="text-xl font-bold text-slate-900 dark:text-slate-100">
          {t("locations.title")}
        </h1>
        <LocationTreeEditor />
      </div>
    </AppShell>
  );
}
