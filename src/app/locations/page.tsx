"use client";

import Link from "next/link";
import { useState } from "react";

import { useAuth } from "@/components/auth/auth-provider";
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
import type { ClassSlug, ZoneSlug } from "@/domain/enums";
import type { Location } from "@/domain/types";

function newId(): string {
  return `loc-${crypto.randomUUID()}`;
}

export default function LocationsPage() {
  const { state, ready, setState } = useOps();
  const { canManageCatalog } = useAuth();
  const [mode, setMode] = useState<"tree" | "create" | "edit">("tree");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<LocationFormValues>(emptyLocationForm());
  const [error, setError] = useState<string | null>(null);
  const [showInactive, setShowInactive] = useState(false);

  if (!canManageCatalog) {
    return (
      <AppShell title="Locations">
        <p style={{ color: "var(--fryto-charcoal)" }}>
          Staff cannot change locations. Ask a manager (PIN 1111).
        </p>
        <Link
          href="/"
          className="underline"
          style={{ color: "var(--fryto-anabi)" }}
        >
          Back home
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
      setError("Staff cannot mutate locations.");
      return;
    }
    const parsed = parseLocationForm(form);
    if (!parsed) {
      setError("Enter a name and a valid zone/class pair.");
      return;
    }
    if (parsed.parentId === editingId) {
      setError("A location cannot be its own parent.");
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
  }

  function deactivate(loc: Location) {
    if (!canManageCatalog) return;
    setState((prev) => ({
      ...prev,
      locations: prev.locations.map((l) =>
        l.id === loc.id ? { ...l, active: false } : l,
      ),
    }));
  }

  return (
    <AppShell title="Locations">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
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
            Show inactive
          </label>
          <LocationTree
            locations={state.locations}
            showInactive={showInactive}
            onEdit={startEdit}
            onDeactivate={deactivate}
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
            {mode === "create" ? "New location" : "Edit location"}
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
            submitLabel={mode === "create" ? "Create" : "Save"}
          />
        </>
      )}
    </AppShell>
  );
}
