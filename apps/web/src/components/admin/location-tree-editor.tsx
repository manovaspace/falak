"use client";

import type { ClassSlug, Location, ZoneSlug } from "@fryto/ops-core";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  buttonVariants,
  cn,
  toast,
} from "@manovaspace/ui";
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
import {
  LookupControls,
  useInventoryLookups,
} from "@/components/ops/inventory-lookups";
import { useOps } from "@/components/ops/ops-provider";

export function LocationTreeEditor() {
  const {
    state,
    ready,
    error: providerError,
    createLocation,
    updateLocation,
    setLocationActive,
  } = useOps();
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
  const lookups = useInventoryLookups({
    itemsEnabled: false,
    locationsEnabled: true,
    locationIds: [editingId ?? "", form.parentId],
    activeOnly: !showInactive,
  });
  const locations = lookups.locations;
  // Parent pages are independent. Render orphan page rows at this page's root,
  // preserving the actual parent when invoking an edit.
  const treeLocations = locations.map((row) =>
    row.parentId && !locations.some((parent) => parent.id === row.parentId)
      ? { ...row, parentId: null }
      : row,
  );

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

  async function save() {
    if (!canManageCatalog) {
      setError(t("locations.staffMutate"));
      return;
    }
    const parsed = parseLocationForm(form, locations);
    if (!parsed) {
      setError(t("locations.invalidForm"));
      return;
    }
    if (parsed.parentId === editingId) {
      setError(t("locations.selfParent"));
      return;
    }

    const current =
      locations.find((location) => location.id === editingId) ??
      state.locations.find((location) => location.id === editingId);
    const code =
      current?.code ?? `${parsed.classSlug}-${crypto.randomUUID().slice(0, 8)}`;
    const input = {
      parent_id: parsed.parentId,
      code,
      name_en: parsed.name,
      name_fa: parsed.name,
      type: parsed.classSlug.toUpperCase(),
      zone_slug: parsed.zoneSlug,
      class_slug: parsed.classSlug,
      storage_capability: parsed.storageCapability || null,
      is_facility: parsed.isFacility,
    };
    try {
      if (mode === "create") {
        const created = await createLocation(input);
        if (!parsed.active) await setLocationActive(created.id, false);
      } else if (editingId) {
        await updateLocation(editingId, input);
        if (current && current.active !== parsed.active)
          await setLocationActive(editingId, parsed.active);
      }
      cancel();
      toast({ title: t("locations.saved"), variant: "success" });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("locations.invalidForm"),
      );
    }
  }

  async function confirmDeactivate() {
    const loc = pendingDeactivate;
    if (!loc || !canManageCatalog) return;
    try {
      await setLocationActive(loc.id, false);
      setPendingDeactivate(null);
      toast({ title: t("locations.deactivated"), variant: "success" });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("locations.invalidForm"),
      );
    }
  }

  if (!ready) {
    return <p className="text-muted-foreground">{t("common.loading")}</p>;
  }

  return (
    <div className="space-y-4">
      <LookupControls
        lookup={lookups.locationLookup}
        label={t("locations.parent")}
        search={lookups.locationQuery}
        onSearch={lookups.setLocationQuery}
      />
      {mode === "tree" ? (
        <>
          {error || providerError ? (
            <p className="text-sm text-primary" role="alert">
              {error ?? providerError}
            </p>
          ) : null}
          <label className="flex items-center gap-2 text-sm text-foreground">
            <input
              type="checkbox"
              checked={showInactive}
              onChange={(e) => setShowInactive(e.target.checked)}
            />
            {t("locations.showInactive")}
          </label>
          <LocationTree
            locations={treeLocations}
            showInactive={showInactive}
            onEdit={(row) =>
              startEdit(
                locations.find((location) => location.id === row.id) ?? row,
              )
            }
            onDeactivate={setPendingDeactivate}
            onAddUnderClass={(zone, cls) => startCreate(zone, cls)}
            onAddChild={(parent) =>
              startCreate(parent.zoneSlug, parent.classSlug, parent.id)
            }
          />
        </>
      ) : (
        <>
          <h2 className="text-lg font-semibold text-foreground">
            {mode === "create"
              ? t("locations.newLocation")
              : t("locations.editLocation")}
          </h2>
          {error ? (
            <p className="text-sm text-primary" role="alert">
              {error}
            </p>
          ) : null}
          <LocationForm
            values={form}
            parentOptions={
              form.parentId &&
              !locations.some((row) => row.id === form.parentId)
                ? [
                    ...locations,
                    {
                      ...(state.locations.find(
                        (row) => row.id === form.parentId,
                      ) ?? locations[0]),
                      id: form.parentId,
                      name: t("locations.parent"),
                    } as Location,
                  ]
                : locations
            }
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

      <AlertDialog
        open={pendingDeactivate !== null}
        onOpenChange={(open: boolean) => {
          if (!open) setPendingDeactivate(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t("locations.deactivateTitle")}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t("locations.deactivateConfirm", {
                name: pendingDeactivate?.name ?? "",
              })}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("common.cancel")}</AlertDialogCancel>
            <AlertDialogAction
              className={cn(buttonVariants({ variant: "destructive" }))}
              onClick={confirmDeactivate}
            >
              {t("common.deactivate")}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
