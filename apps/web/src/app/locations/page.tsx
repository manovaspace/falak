"use client";

import type { ClassSlug, Location, ZoneSlug } from "@fryto/ops-core";
import {
  Button,
  buttonVariants,
  cn,
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@manovaspace/ui";
import Link from "next/link";
import { useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import {
  emptyLocationForm,
  LocationForm,
  type LocationFormValues,
  locationToForm,
  parseLocationForm,
} from "@/components/locations/location-form";
import { LocationTree } from "@/components/locations/location-tree";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";
import { toast } from "@/lib/toast";

function newId(): string {
  return `loc-${crypto.randomUUID()}`;
}

export default function LocationsPage() {
  const { state, ready, setState } = useOps();
  const { canManageCatalog } = useAuth();
  const t = useT();
  const [mode, setMode] = useState<"tree" | "create" | "edit">("tree");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<LocationFormValues>(emptyLocationForm());
  const [error, setError] = useState<string | null>(null);
  const [showInactive, setShowInactive] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<Location | null>(
    null,
  );

  if (!canManageCatalog) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-charcoal)" }}>
          {t("locations.staffDenied")}
        </p>
        <Link
          href="/"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          {t("common.backHome")}
        </Link>
      </AppShell>
    );
  }

  function startCreate(zone: ZoneSlug, cls: ClassSlug, parentId = "") {
    setEditingId(null);
    setForm(emptyLocationForm({ zoneSlug: zone, classSlug: cls, parentId }));
    setError(null);
    setMode("create");
  }

  function startEdit(loc: Location) {
    setEditingId(loc.id);
    setForm(locationToForm(loc));
    setError(null);
    setMode("edit");
  }

  function cancel() {
    setMode("tree");
    setEditingId(null);
    setError(null);
  }

  function save() {
    if (!canManageCatalog) {
      setError(t("locations.staffMutate"));
      return;
    }
    const parsed = parseLocationForm(form);
    if (!parsed) {
      setError(t("locations.invalidForm"));
      return;
    }
    if (parsed.parentId === editingId) {
      setError(t("locations.selfParent"));
      return;
    }

    setState((prev) => {
      if (mode === "create") {
        const loc: Location = { id: newId(), ...parsed };
        return { ...prev, locations: [...prev.locations, loc] };
      }
      return {
        ...prev,
        locations: prev.locations.map((l) =>
          l.id === editingId ? { ...l, ...parsed } : l,
        ),
      };
    });
    cancel();
    toast({ title: t("locations.saved"), variant: "success" });
  }

  function confirmDeactivate() {
    const loc = pendingDeactivate;
    if (!loc || !canManageCatalog) return;
    setState((prev) => ({
      ...prev,
      locations: prev.locations.map((l) =>
        l.id === loc.id ? { ...l, active: false } : l,
      ),
    }));
    setPendingDeactivate(null);
    toast({ title: t("locations.deactivated"), variant: "success" });
  }

  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
      ) : mode === "tree" ? (
        <>
          <label
            className="flex items-center gap-2 text-sm"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            <input
              type="checkbox"
              checked={showInactive}
              onChange={(e) => setShowInactive(e.target.checked)}
            />
            {t("locations.showInactive")}
          </label>
          <LocationTree
            locations={state.locations}
            showInactive={showInactive}
            onEdit={startEdit}
            onDeactivate={setPendingDeactivate}
            onAddUnderClass={(zone, cls) => startCreate(zone, cls)}
            onAddChild={(parent) =>
              startCreate(parent.zoneSlug, parent.classSlug, parent.id)
            }
          />
        </>
      ) : (
        <>
          <h2
            className="text-lg font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {mode === "create"
              ? t("locations.newLocation")
              : t("locations.editLocation")}
          </h2>
          {error ? (
            <p
              className="text-sm"
              style={{ color: "var(--fryto-anabi)" }}
              role="alert"
            >
              {error}
            </p>
          ) : null}
          <LocationForm
            values={form}
            parentOptions={state.locations}
            excludeId={editingId ?? undefined}
            onChange={setForm}
            onSubmit={save}
            onCancel={cancel}
            submitLabel={
              mode === "create" ? t("common.create") : t("common.save")
            }
          />
        </>
      )}

      <Dialog
        open={pendingDeactivate !== null}
        onOpenChange={(open: boolean) => {
          if (!open) setPendingDeactivate(null);
        }}
      >
        <DialogContent>
          <DialogHeader>
            <DialogTitle>{t("locations.deactivateTitle")}</DialogTitle>
            <DialogDescription>
              {t("locations.deactivateConfirm", {
                name: pendingDeactivate?.name ?? "",
              })}
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button
              variant="outline"
              type="button"
              onClick={() => setPendingDeactivate(null)}
            >
              {t("common.cancel")}
            </Button>
            <Button
              className={cn(buttonVariants({ variant: "destructive" }))}
              type="button"
              onClick={confirmDeactivate}
            >
              {t("common.deactivate")}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </AppShell>
  );
}
