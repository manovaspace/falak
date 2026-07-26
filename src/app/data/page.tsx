"use client";

import { Button } from "@manovaspace/ui";
import { useRef, useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import {
  exportStateJson,
  parseImportJson,
  resetAndReseed,
} from "@/storage/backup";

export default function DataPage() {
  const { state, ready, setState, refresh } = useOps();
  const { canManageCatalog } = useAuth();
  const fileRef = useRef<HTMLInputElement>(null);
  const [message, setMessage] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  if (!canManageCatalog) {
    return (
      <AppShell title="Data">
        <p style={{ color: "var(--fryto-charcoal)" }}>
          Export, import, and reset are manager-only.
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
    setMessage("Exported JSON downloaded.");
    setError(null);
  }

  async function onImportFile(file: File | null) {
    if (!file) return;
    try {
      const text = await file.text();
      const next = parseImportJson(text);
      setState(next);
      setMessage("Import applied.");
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Import failed");
      setMessage(null);
    }
  }

  function onReset() {
    if (
      !window.confirm(
        "Reset clears all movements and restores seed items/locations. Continue?",
      )
    ) {
      return;
    }
    const next = resetAndReseed();
    setState(next);
    refresh();
    setMessage("Reset and re-seeded.");
    setError(null);
  }

  return (
    <AppShell title="Data">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      ) : (
        <div className="space-y-4">
          <p className="text-sm" style={{ color: "var(--fryto-steel)" }}>
            Backup and restore OpsState JSON. Manager only.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button type="button" onClick={download}>
              Export JSON
            </Button>
            <Button
              type="button"
              variant="outline"
              onClick={() => fileRef.current?.click()}
            >
              Import JSON
            </Button>
            <Button type="button" variant="outline" onClick={onReset}>
              Reset + re-seed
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
          {message ? (
            <p className="text-sm" style={{ color: "var(--fryto-charcoal)" }}>
              {message}
            </p>
          ) : null}
          {error ? (
            <p
              className="text-sm"
              style={{ color: "var(--fryto-anabi)" }}
              role="alert"
            >
              {error}
            </p>
          ) : null}
        </div>
      )}
    </AppShell>
  );
}
