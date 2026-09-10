"use client";

import type { Item } from "@fryto/ops-core";
import {
  Button,
  ConfirmDialog,
  CubeIcon,
  cn,
  iconProps,
  toast,
} from "@manovaspace/ui";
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
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import { useOps } from "@/components/ops/ops-provider";
import { StorageBadge } from "@/components/wizard/storage-badge";
import { CATEGORY_KEYS, displayItemName, UNIT_KEYS } from "@/i18n";

function newId(): string {
  return `item-${crypto.randomUUID()}`;
}

function ItemCatalogRow({
  item,
  onEdit,
  onDeactivate,
}: {
  item: Item;
  onEdit: (item: Item) => void;
  onDeactivate: (item: Item) => void;
}) {
  const t = useT();
  const { locale } = useLocale();

  return (
    <li className="space-y-2">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between py-2 px-3 rounded-xl border border-border bg-card shadow-xs transition-all">
        <div className="flex items-center gap-2.5 flex-wrap min-w-0">
          {item.imageSlug ? (
            <ItemThumb imageSlug={item.imageSlug} size={32} />
          ) : (
            <div className="flex size-8 shrink-0 items-center justify-center rounded-lg border border-border bg-muted text-muted-foreground">
              <CubeIcon {...iconProps({ size: "sm" })} />
            </div>
          )}
          <p
            className={cn(
              "font-bold text-sm",
              item.active
                ? "text-foreground"
                : "text-muted-foreground line-through",
            )}
          >
            {displayItemName(item, locale)}
          </p>
          <span className="text-[10px] font-mono text-muted-foreground bg-muted px-1.5 py-0.5 rounded">
            {t(CATEGORY_KEYS[item.categorySlug])} / {t(UNIT_KEYS[item.unit])}
          </span>
          {item.storageRequirement && (
            <StorageBadge requirement={item.storageRequirement} size="sm" />
          )}
          {!item.active && (
            <span className="text-xs text-rose-500 font-medium">
              ({t("common.inactive")})
            </span>
          )}
        </div>
        <div className="flex items-center gap-1.5 self-end sm:self-auto">
          <Button
            type="button"
            size="sm"
            variant="outline"
            className="h-7 px-2.5 text-xs"
            onClick={() => onEdit(item)}
          >
            {t("common.edit")}
          </Button>
          {item.active && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="h-7 px-2.5 text-xs text-rose-600 hover:text-rose-700 dark:text-rose-400"
              onClick={() => onDeactivate(item)}
            >
              {t("common.deactivate")}
            </Button>
          )}
        </div>
      </div>
    </li>
  );
}

export function ItemCatalogEditor() {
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

    const parsedPars = parseLocationParForms(editingId, locationPars);
    if (parsedPars === null) {
      setError(t("catalog.invalidPars"));
      return;
    }

    setState((prev) => {
      const remainingPars = prev.locationPars.filter(
        (p) => p.itemId !== editingId,
      );
      return {
        ...prev,
        items: prev.items.map((i) =>
          i.id === editingId ? { ...i, ...parsed } : i,
        ),
        locationPars: [...remainingPars, ...parsedPars],
      };
    });
    cancel();
    toast({ title: t("catalog.saved"), variant: "success" });
  }

  function confirmDeactivate() {
    const item = pendingDeactivate;
    if (!item || !canManageCatalog) return;
    setState((prev) => ({
      ...prev,
      items: prev.items.map((i) =>
        i.id === item.id ? { ...i, active: false } : i,
      ),
    }));
    setPendingDeactivate(null);
    toast({ title: t("catalog.deactivated"), variant: "success" });
  }

  if (!ready) {
    return <p className="text-muted-foreground">{t("common.loading")}</p>;
  }

  return (
    <div className="space-y-4">
      {mode === "list" ? (
        <>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <label className="flex items-center gap-2 text-sm text-foreground">
              <input
                type="checkbox"
                checked={showInactive}
                onChange={(e) => setShowInactive(e.target.checked)}
              />
              {t("catalog.showInactive")}
            </label>
            <Button type="button" size="sm" onClick={startCreate}>
              {t("catalog.addItem")}
            </Button>
          </div>
          {items.length === 0 ? (
            <p className="text-sm text-muted-foreground py-6 text-center">
              {t("catalog.noItems")}
            </p>
          ) : (
            <ul className="space-y-2">
              {items.map((item) => (
                <ItemCatalogRow
                  key={item.id}
                  item={item}
                  onEdit={startEdit}
                  onDeactivate={setPendingDeactivate}
                />
              ))}
            </ul>
          )}
        </>
      ) : (
        <>
          <h2 className="text-lg font-semibold text-foreground">
            {mode === "create" ? t("catalog.newItem") : t("catalog.editItem")}
          </h2>
          {error ? (
            <p className="text-sm text-primary" role="alert">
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

      <ConfirmDialog
        open={pendingDeactivate !== null}
        onOpenChange={(open) => {
          if (!open) setPendingDeactivate(null);
        }}
        title={t("catalog.deactivateTitle")}
        description={t("catalog.deactivateConfirm", {
          name: pendingDeactivate?.name ?? "",
        })}
        confirmLabel={t("common.deactivate")}
        cancelLabel={t("common.cancel")}
        variant="destructive"
        onConfirm={confirmDeactivate}
      />
    </div>
  );
}
