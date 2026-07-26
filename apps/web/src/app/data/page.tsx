"use client";

import {
  exportStateJson,
  parseImportJson,
  resetAndReseedQa,
  resetAndReseedStory,
} from "@fryto/ops-core";
import { resetPeopleDemo } from "@fryto/ops-people";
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
  cn,
  toast,
} from "@manovaspace/ui";
import { useRef, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { usePeople } from "@/components/people/people-provider";

type ResetKind = "story" | "qa" | null;

export default function DataPage() {
  const { state, ready, setState, refresh } = useOps();
  const { refresh: refreshPeople } = usePeople();
  const { canManageCatalog } = useAuth();
  const t = useT();
  const fileRef = useRef<HTMLInputElement>(null);
  const [error, setError] = useState<string | null>(null);
  const [resetKind, setResetKind] = useState<ResetKind>(null);

  if (!canManageCatalog) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-charcoal)" }}>
          {t("data.managerOnly")}
        </p>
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
      setError(err instanceof Error ? err.message : t("data.importFailed"));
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

  function resetPeople() {
    resetPeopleDemo();
    refreshPeople();
    setError(null);
    toast({ title: t("data.resetPeopleDone"), variant: "success" });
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
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : (
        <div className="space-y-4">
          <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
            {t("data.intro")}
          </p>
          <p className="text-sm" style={{ color: "var(--fryto-charcoal)" }}>
            {t("data.currentProfile", { profile: profileLabel })}
          </p>
          <div className="flex flex-wrap gap-2">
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
            <Button
              type="button"
              variant="outline"
              onClick={() => setResetKind("story")}
            >
              {t("data.resetStory")}
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => setResetKind("qa")}
            >
              {t("data.resetQa")}
            </Button>
            <Button type="button" variant="outline" onClick={resetPeople}>
              {t("data.resetPeople")}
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
            <p
              className="text-sm"
              style={{ color: "var(--fryto-anabi)" }}
              role="alert"
            >
              {error}
            </p>
          ) : null}

          <AlertDialog
            open={resetKind !== null}
            onOpenChange={(open) => {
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
        </div>
      )}
    </AppShell>
  );
}
