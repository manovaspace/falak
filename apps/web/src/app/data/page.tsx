"use client";

import {
  exportStateJson,
  parseImportJson,
  resetAndReseed,
} from "@fryto/ops-core";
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

export default function DataPage() {
  const { state, ready, setState, refresh } = useOps();
  const { canManageCatalog } = useAuth();
  const t = useT();
  const fileRef = useRef<HTMLInputElement>(null);
  const [error, setError] = useState<string | null>(null);
  const [resetOpen, setResetOpen] = useState(false);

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
    const next = resetAndReseed();
    setState(next);
    refresh();
    setError(null);
    toast({ title: t("data.resetDone"), variant: "success" });
  }

  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : (
        <div className="space-y-4">
          <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
            {t("data.intro")}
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
              onClick={() => setResetOpen(true)}
            >
              {t("data.reset")}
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

          <AlertDialog open={resetOpen} onOpenChange={setResetOpen}>
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>{t("data.resetTitle")}</AlertDialogTitle>
                <AlertDialogDescription>
                  {t("data.resetConfirm")}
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
