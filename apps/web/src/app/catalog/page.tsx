"use client";

import type { Item } from "@fryto/ops-core";
import { Button } from "@manovaspace/ui";
import Link from "next/link";
import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import {
  emptyItemForm,
  ItemForm,
  type ItemFormValues,
  itemToForm,
  parseItemForm,
} from "@/components/catalog/item-form";
import { ItemList } from "@/components/catalog/item-list";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

function newId(): string {
  return `item-${crypto.randomUUID()}`;
}

export default function CatalogPage() {
  const { state, ready, setState } = useOps();
  const { canManageCatalog } = useAuth();
  const [mode, setMode] = useState<"list" | "create" | "edit">("list");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<ItemFormValues>(emptyItemForm);
  const [error, setError] = useState<string | null>(null);
  const [showInactive, setShowInactive] = useState(false);

  const items = useMemo(() => {
    const list = showInactive
      ? state.items
      : state.items.filter((i) => i.active);
    return [...list].sort((a, b) => a.name.localeCompare(b.name));
  }, [state.items, showInactive]);

  if (!canManageCatalog) {
    return (
      <AppShell title="Catalog">
        <p style={{ color: "var(--fryto-charcoal)" }}>
          Staff cannot change the catalog. Ask a manager (PIN 1111).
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

  function startCreate() {
    setEditingId(null);
    setForm(emptyItemForm());
    setError(null);
    setMode("create");
  }

  function startEdit(item: Item) {
    setEditingId(item.id);
    setForm(itemToForm(item));
    setError(null);
    setMode("edit");
  }

  function cancel() {
    setMode("list");
    setEditingId(null);
    setError(null);
  }

  function save() {
    if (!canManageCatalog) {
      setError("Staff cannot mutate catalog.");
      return;
    }
    const parsed = parseItemForm(form);
    if (!parsed) {
      setError("Enter a name and a valid optional cost.");
      return;
    }

    setState((prev) => {
      if (mode === "create") {
        const item: Item = { id: newId(), ...parsed };
        return { ...prev, items: [...prev.items, item] };
      }
      return {
        ...prev,
        items: prev.items.map((it) =>
          it.id === editingId ? { ...it, ...parsed } : it,
        ),
      };
    });
    cancel();
  }

  function deactivate(item: Item) {
    if (!canManageCatalog) return;
    setState((prev) => ({
      ...prev,
      items: prev.items.map((it) =>
        it.id === item.id ? { ...it, active: false } : it,
      ),
    }));
  }

  return (
    <AppShell title="Catalog">
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>Loading…</p>
      ) : mode === "list" ? (
        <>
          <div className="flex flex-wrap items-center justify-between gap-2">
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
            <Button type="button" onClick={startCreate}>
              Add item
            </Button>
          </div>
          <ItemList
            items={items}
            onEdit={startEdit}
            onDeactivate={deactivate}
          />
        </>
      ) : (
        <>
          <h2
            className="text-lg font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {mode === "create" ? "New item" : "Edit item"}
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
          <ItemForm
            values={form}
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
