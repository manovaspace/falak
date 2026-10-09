"use client";

import {
  exportStateJson,
  parseImportJson,
  resetAndReseedQa,
  resetAndReseedStory,
} from "@fryto/ops-core";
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
  AlertTriangleIcon,
  Badge,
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
import { useRef, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { usePeople } from "@/components/people/people-provider";

type ResetKind = "story" | "qa" | null;

export default function DataPage() {
  const { state, ready, setState, refresh } = useOps();
  const people = usePeople();
  const { canManageCatalog } = useAuth();
  const t = useT();
  const { locale } = useLocale();
  const fileRef = useRef<HTMLInputElement>(null);
  const [error, setError] = useState<string | null>(null);
  const [resetKind, setResetKind] = useState<ResetKind>(null);
  const [peopleResetOpen, setPeopleResetOpen] = useState(false);

  if (!canManageCatalog) {
    return (
      <AppShell>
        <p className="text-foreground">{t("data.managerOnly")}</p>
      </AppShell>
    );
  }

  function download() {
    const blob = new Blob([exportStateJson(state)], {
      type: "application/json",
    });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = `fryto-ops-${new Date().toISOString().slice(0, 10)}.json`;
    a.click();
    URL.revokeObjectURL(url);
    setError(null);
    toast({ title: t("data.exported"), variant: "success" });
  }

  async function onImportFile(file: File | null) {
    if (!file) return;
    try {
      const text = await file.text();
      const next = parseImportJson(text);
      setState(next);
      setError(null);
      toast({ title: t("data.imported"), variant: "success" });
    } catch (err) {
      const message =
        err instanceof Error ? err.message : t("data.importFailed");
      setError(message);
      toast({ title: message, variant: "destructive" });
    }
  }

  function confirmReset() {
    const kind = resetKind ?? "story";
    const next = kind === "qa" ? resetAndReseedQa() : resetAndReseedStory();
    setState(next);
    refresh();
    setError(null);
    toast({
      title: kind === "qa" ? t("data.resetQaDone") : t("data.resetStoryDone"),
      variant: "success",
    });
    setResetKind(null);
  }

  const profileLabel =
    state.meta.seedProfile === "qa"
      ? t("data.profileQa")
      : state.meta.seedProfile === "story"
        ? t("data.profileStory")
        : t("data.profileUnknown");

  return (
    <AppShell>
      {!ready ? (
        <div className="flex items-center justify-center py-20">
          <span className="size-8 border-4 border-primary border-t-transparent rounded-full animate-spin" />
        </div>
      ) : (
        <div className="max-w-4xl mx-auto space-y-6">
          {/* Export / Import data card */}
          <Card>
            <CardHeader>
              <CardTitle>{t("settings.data")}</CardTitle>
              <CardDescription>{t("data.intro")}</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="rounded-lg border border-border bg-muted/40 p-3 text-sm">
                <span className="text-muted-foreground">
                  {t("data.currentProfile", { profile: profileLabel })}
                </span>
              </div>
              <div className="flex flex-wrap items-center gap-3">
                <Button type="button" onClick={download}>
                  {t("data.export")}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => fileRef.current?.click()}
                >
                  {t("data.import")}
                </Button>
              </div>
              <input
                ref={fileRef}
                type="file"
                accept="application/json,.json"
                className="hidden"
                onChange={(e) => {
                  void onImportFile(e.target.files?.[0] ?? null);
                  e.target.value = "";
                }}
              />
              {error ? (
                <p className="text-sm text-destructive" role="alert">
                  {error}
                </p>
              ) : null}
            </CardContent>
          </Card>

          {/* Reseed QA & Story data card with warning badge */}
          <Card className="border-destructive/30">
            <CardHeader>
              <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
                <div className="space-y-1">
                  <CardTitle className="flex items-center gap-2 text-destructive">
                    <AlertTriangleIcon className="size-5" />
                    <span>
                      {locale === "fa"
                        ? "تنظیم مجدد داده‌ها"
                        : "Reseed & Reset Data"}
                    </span>
                  </CardTitle>
                  <CardDescription>
                    {locale === "fa"
                      ? "بازنشانی داده‌های برنامه به سناریوهای نمایشی یا آزمون QA"
                      : "Reset application ledger and state to predefined demo story or QA matrix."}
                  </CardDescription>
                </div>
                <Badge variant="destructive" className="w-fit gap-1 text-xs">
                  {locale === "fa" ? "حساس / غیرقابل بازگشت" : "Destructive"}
                </Badge>
              </div>
            </CardHeader>
            <CardContent className="space-y-4">
              <p className="text-sm text-muted-foreground">
                {locale === "fa"
                  ? "با بازنشانی داده‌ها، تمامی تراکنش‌ها و اسناد تغییر یافته پاک شده و با مقادیر اولیه جایگزین می‌شوند."
                  : "Resetting clears all recorded movements and ledger entries, replacing them with initial seed data."}
              </p>
              <div className="flex flex-wrap items-center gap-3">
                <Button
                  type="button"
                  variant="outline"
                  className="hover:border-destructive/50 hover:text-destructive transition-colors"
                  onClick={() => setResetKind("story")}
                >
                  {t("data.resetStory")}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  className="hover:border-destructive/50 hover:text-destructive transition-colors"
                  onClick={() => setResetKind("qa")}
                >
                  {t("data.resetQa")}
                </Button>
              </div>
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

          <AlertDialog
            open={resetKind !== null}
            onOpenChange={(open: boolean) => {
              if (!open) setResetKind(null);
            }}
          >
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>
                  {resetKind === "qa"
                    ? t("data.resetQaTitle")
                    : t("data.resetStoryTitle")}
                </AlertDialogTitle>
                <AlertDialogDescription>
                  {resetKind === "qa"
                    ? t("data.resetQaConfirm")
                    : t("data.resetStoryConfirm")}
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel>{t("common.cancel")}</AlertDialogCancel>
                <AlertDialogAction
                  className={cn(buttonVariants({ variant: "destructive" }))}
                  onClick={confirmReset}
                >
                  {t("common.continue")}
                </AlertDialogAction>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>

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
      )}
    </AppShell>
  );
}
