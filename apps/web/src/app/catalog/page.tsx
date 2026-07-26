"use client";

import type { Item } from "@fryto/ops-core";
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
import Link from "next/link";
import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import {
  emptyItemForm,
  ItemForm,
  type ItemFormValues,
  itemToForm,
  type LocationParFormRow,
  locationParsToForm,
  parseItemForm,
  parseLocationParForms,
} from "@/components/catalog/item-form";
import { ItemList } from "@/components/catalog/item-list";
import { useT } from "@/components/i18n/locale-provider";
import { AppShell } from "@/components/ops/app-shell";
import { useOps } from "@/components/ops/ops-provider";

function newId(): string {
  return `item-${crypto.randomUUID()}`;
}

export default function CatalogPage() {
  const { state, ready, setState } = useOps();
  const { canManageCatalog } = useAuth();
  const t = useT();
  const [mode, setMode] = useState<"list" | "create" | "edit">("list");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<ItemFormValues>(emptyItemForm);
  const [locationPars, setLocationPars] = useState<LocationParFormRow[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [showInactive, setShowInactive] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<Item | null>(null);

  const items = useMemo(() => {
    const list = showInactive
      ? state.items
      : state.items.filter((i) => i.active);
    return [...list].sort((a, b) => a.name.localeCompare(b.name));
  }, [state.items, showInactive]);

  if (!canManageCatalog) {
    return (
      <AppShell>
        <p style={{ color: "var(--fryto-charcoal)" }}>
          {t("catalog.staffDenied")}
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

  function startCreate() {
    setEditingId(null);
    setForm(emptyItemForm());
    setLocationPars([]);
    setError(null);
    setMode("create");
  }

  function startEdit(item: Item) {
    setEditingId(item.id);
    setForm(itemToForm(item));
    setLocationPars(locationParsToForm(item.id, state.locationPars));
    setError(null);
    setMode("edit");
  }

  function cancel() {
    setMode("list");
    setEditingId(null);
    setLocationPars([]);
    setError(null);
  }

  function save() {
    if (!canManageCatalog) {
      setError(t("catalog.staffMutate"));
      return;
    }
    const parsed = parseItemForm(form);
    if (!parsed) {
      setError(t("catalog.invalidForm"));
      return;
    }

    if (mode === "create") {
      setState((prev) => {
        const item: Item = { id: newId(), ...parsed };
        return { ...prev, items: [...prev.items, item] };
      });
      cancel();
      toast({ title: t("catalog.saved"), variant: "success" });
      return;
    }

    if (!editingId) return;
    const pars = parseLocationParForms(editingId, locationPars);
    if (!pars) {
      setError(t("catalog.invalidPars"));
      return;
    }

    setState((prev) => ({
      ...prev,
      items: prev.items.map((it) =>
        it.id === editingId ? { ...it, ...parsed } : it,
      ),
      locationPars: [
        ...prev.locationPars.filter((p) => p.itemId !== editingId),
        ...pars,
      ],
    }));
    cancel();
    toast({ title: t("catalog.saved"), variant: "success" });
  }

  function confirmDeactivate() {
    const item = pendingDeactivate;
    if (!item || !canManageCatalog) return;
    setState((prev) => ({
      ...prev,
      items: prev.items.map((it) =>
        it.id === item.id ? { ...it, active: false } : it,
      ),
    }));
    setPendingDeactivate(null);
    toast({ title: t("catalog.deactivated"), variant: "success" });
  }

  return (
    <AppShell>
      {!ready ? (
        <p style={{ color: "var(--fryto-steel)" }}>{t("common.loading")}</p>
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
              {t("catalog.showInactive")}
            </label>
            <Button type="button" onClick={startCreate}>
              {t("catalog.addItem")}
            </Button>
          </div>
          <ItemList
            items={items}
            onEdit={startEdit}
            onDeactivate={setPendingDeactivate}
          />
        </>
      ) : (
        <>
          <h2
            className="text-lg font-semibold"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {mode === "create" ? t("catalog.newItem") : t("catalog.editItem")}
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
            submitLabel={
              mode === "create" ? t("common.create") : t("common.save")
            }
            locations={state.locations}
            locationPars={locationPars}
            onLocationParsChange={setLocationPars}
            showLocationPars={mode === "edit"}
          />
        </>
      )}

      <AlertDialog
        open={pendingDeactivate !== null}
        onOpenChange={(open) => {
          if (!open) setPendingDeactivate(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t("catalog.deactivateTitle")}</AlertDialogTitle>
            <AlertDialogDescription>
              {t("catalog.deactivateConfirm", {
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
    </AppShell>
  );
}
