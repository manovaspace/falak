"use client";

import { exportStateJson } from "@fryto/ops-core";
import { createDefaultPeopleState } from "@fryto/ops-people";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  Button,
  buttonVariants,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
  cn,
  toast,
} from "@manovaspace/ui";
import { useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { usePeople } from "@/components/people/people-provider";

export default function DataPage() {
  const { state, ready } = useOps();
  const people = usePeople();
  const { canManageCatalog } = useAuth();
  const t = useT();
  const { locale } = useLocale();
  const [peopleResetOpen, setPeopleResetOpen] = useState(false);

  if (!canManageCatalog)
    return (
      <AppShell>
        <p className="text-foreground">{t("data.managerOnly")}</p>
      </AppShell>
    );

  function downloadInventory() {
    const blob = new Blob([exportStateJson(state)], {
      type: "application/json",
    });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = `fryto-inventory-${new Date().toISOString().slice(0, 10)}.json`;
    anchor.click();
    URL.revokeObjectURL(url);
    toast({ title: t("data.exported"), variant: "success" });
  }

  return (
    <AppShell>
      <div className="mx-auto max-w-4xl space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>{t("settings.data")}</CardTitle>
            <CardDescription>
              {locale === "fa"
                ? "موجودی از سرور بارگیری شده است. فایل دریافت‌شده برای پشتیبان‌گیری است و قابل بازگردانی نیست."
                : "Inventory is loaded from the server. This download is a backup; importing or resetting inventory from the browser is disabled."}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {ready ? (
              <Button type="button" onClick={downloadInventory}>
                {t("data.export")}
              </Button>
            ) : (
              <p className="text-sm text-muted-foreground">
                {t("common.loading")}
              </p>
            )}
          </CardContent>
        </Card>

        <Card className="border-destructive/30">
          <CardHeader>
            <CardTitle className="text-destructive">
              {t("data.resetPeople")}
            </CardTitle>
            <CardDescription>
              {locale === "fa"
                ? "اطلاعات کارکنان، تنظیمات KPI و ارزیابی‌های حقوق این مرورگر به دادهٔ نمایشی برمی‌گردد."
                : "Restore People employees, KPI settings, and pay evaluations in this browser to the demo dataset."}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button
              type="button"
              variant="outline"
              onClick={() => setPeopleResetOpen(true)}
            >
              {t("data.resetPeople")}
            </Button>
          </CardContent>
        </Card>

        <AlertDialog open={peopleResetOpen} onOpenChange={setPeopleResetOpen}>
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>{t("data.resetPeople")}</AlertDialogTitle>
              <AlertDialogDescription>
                {locale === "fa"
                  ? "اطلاعات دموی پرسنل و ارزیابی‌های ذخیره‌شده جایگزین می‌شوند."
                  : "Saved People data and evaluations will be replaced with the demo data."}
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel>{t("common.cancel")}</AlertDialogCancel>
              <AlertDialogAction
                className={cn(buttonVariants({ variant: "destructive" }))}
                onClick={() => {
                  people.setState(createDefaultPeopleState());
                  setPeopleResetOpen(false);
                  toast({
                    title: t("data.resetPeopleDone"),
                    variant: "success",
                  });
                }}
              >
                {t("common.continue")}
              </AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </div>
    </AppShell>
  );
}
