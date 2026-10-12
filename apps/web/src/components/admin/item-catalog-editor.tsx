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
import { useEffect, useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import {
  emptyItemForm,
  ItemForm,
  type ItemFormValues,
  itemToForm,
  type LocationParFormRow,
  parseItemForm,
  parseLocationParForms,
} from "@/components/catalog/item-form";
import { ItemThumb } from "@/components/catalog/item-thumb";
import { useLocale, useT } from "@/components/i18n/locale-provider";
import {
  LookupControls,
  useInventoryLookups,
} from "@/components/ops/inventory-lookups";
import { useOps } from "@/components/ops/ops-provider";
import { StorageBadge } from "@/components/wizard/storage-badge";
import { CATEGORY_KEYS, displayItemName, UNIT_KEYS } from "@/i18n";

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
  const {
    state,
    ready,
    createItem,
    updateItem,
    setItemActive,
    saveLocationThresholds,
    listItems,
    listItemLocationSettings,
  } = useOps();
  const { canManageCatalog } = useAuth();
  const t = useT();

  const [mode, setMode] = useState<"list" | "create" | "edit">("list");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<ItemFormValues>(emptyItemForm);
  const [locationPars, setLocationPars] = useState<LocationParFormRow[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [showInactive, setShowInactive] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<Item | null>(null);
  const [catalogItems, setCatalogItems] = useState<Item[]>([]);
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [loadingItems, setLoadingItems] = useState(true);

  const [selectedCategoryId, setSelectedCategoryId] = useState("");
  const lookups = useInventoryLookups({
    itemsEnabled: false,
    locationsEnabled: mode !== "list",
    categoriesEnabled: mode !== "list",
    categoryIds: [selectedCategoryId],
    locationIds: locationPars.map((row) => row.locationId),
    activeOnly: true,
  });
  const [thresholdPage, setThresholdPage] = useState(1);
  const [thresholdTotal, setThresholdTotal] = useState(0);
  const [loadingThresholds, setLoadingThresholds] = useState(false);
  useEffect(() => {
    if (mode !== "edit" || !editingId) return;
    let active = true;
    setLoadingThresholds(true);
    void listItemLocationSettings({
      item_id: editingId,
      page: thresholdPage,
      page_size: 50,
    })
      .then((result) => {
        if (!active) return;
        const rows = result.items.map((row) => ({
          key: `par-${row.item_id}-${row.location_id}`,
          locationId: row.location_id,
          minQty: String(row.min_threshold),
          warnQty: row.warn_threshold == null ? "" : String(row.warn_threshold),
        }));
        // User-visited pages may contribute draft edits; no automatic page walk.
        setLocationPars((previous) => [
          ...previous,
          ...rows.filter(
            (row) =>
              !previous.some((draft) => draft.locationId === row.locationId),
          ),
        ]);
        setThresholdTotal(result.total);
      })
      .catch((cause: unknown) => {
        if (active)
          setError(
            cause instanceof Error ? cause.message : t("catalog.invalidPars"),
          );
      })
      .finally(() => {
        if (active) setLoadingThresholds(false);
      });
    return () => {
      active = false;
    };
  }, [mode, editingId, thresholdPage, listItemLocationSettings, t]);

  useEffect(() => {
    let active = true;
    setLoadingItems(true);
    void listItems({
      page,
      page_size: 50,
      ...(showInactive ? {} : { is_active: true }),
    })
      .then((result) => {
        if (active) {
          setCatalogItems(
            result.items.map((row) => ({
              id: row.id,
              sku: row.sku,
              name: row.name_en || row.name_fa,
              categoryId: row.category_id,
              categorySlug: (row.category_slug === "raw-ingredients"
                ? "protein"
                : row.category_slug === "sauces"
                  ? "sauces_condiments"
                  : row.category_slug) as Item["categorySlug"],
              storageRequirement: row.storage_requirement,
              unit: row.unit as Item["unit"],
              minQty: row.min_threshold,
              warnQty: row.warn_threshold ?? undefined,
              imageSlug: row.image_slug ?? undefined,
              active: row.is_active,
            })),
          );
          setTotal(result.total);
        }
      })
      .catch((cause: unknown) => {
        if (active)
          setError(
            cause instanceof Error ? cause.message : t("catalog.invalidForm"),
          );
      })
      .finally(() => {
        if (active) setLoadingItems(false);
      });
    return () => {
      active = false;
    };
  }, [listItems, page, showInactive, t]);

  const items = useMemo(() => catalogItems, [catalogItems]);

  function startCreate() {
    setEditingId(null);
    setForm(emptyItemForm());
    setSelectedCategoryId("");
    setLocationPars([]);
    setError(null);
    setMode("create");
  }

  function startEdit(item: Item) {
    setEditingId(item.id);
    setForm(itemToForm(item));
    setSelectedCategoryId(item.categoryId ?? "");
    setLocationPars([]);
    setThresholdPage(1);
    setError(null);
    setMode("edit");
  }

  function cancel() {
    setMode("list");
    setEditingId(null);
    setLocationPars([]);
    setError(null);
  }

  async function save() {
    if (!canManageCatalog) {
      setError(t("catalog.staffMutate"));
      return;
    }
    const parsed = parseItemForm(form);
    if (!parsed) {
      setError(t("catalog.invalidForm"));
      return;
    }

    const category = lookups.categories.find(
      (c) => c.slug === parsed.categorySlug,
    );
    const current =
      items.find((item) => item.id === editingId) ??
      state.items.find((item) => item.id === editingId);
    const categoryId =
      category?.id ??
      (current?.categorySlug === parsed.categorySlug
        ? current.categoryId
        : undefined);
    if (!categoryId) {
      setError(t("catalog.invalidForm"));
      return;
    }
    const sku =
      current?.sku ??
      (parsed.name
        .toLowerCase()
        .normalize("NFKD")
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-|-$/g, "") ||
        `item-${crypto.randomUUID()}`);
    const input = {
      category_id: categoryId,
      sku,
      name_en: parsed.name,
      name_fa: parsed.name,
      unit: parsed.unit,
      min_threshold: parsed.minQty ?? 0,
      warn_threshold: parsed.warnQty ?? null,
      storage_requirement: parsed.storageRequirement,
      image_slug: parsed.imageSlug ?? null,
    };
    try {
      let savedId = editingId;
      if (mode === "create") {
        const created = await createItem(input);
        savedId = created.id;
        if (!parsed.active) await setItemActive(created.id, false);
      } else {
        if (!editingId) return;
        await updateItem(editingId, input);
        if (current && current.active !== parsed.active)
          await setItemActive(editingId, parsed.active);
      }
      if (savedId && mode === "edit") {
        const parsedPars = parseLocationParForms(savedId, locationPars);
        if (parsedPars === null) {
          setError(t("catalog.invalidPars"));
          return;
        }
        for (const par of parsedPars) {
          await saveLocationThresholds(savedId, par.locationId, {
            min_threshold: par.minQty ?? 0,
            warn_threshold: par.warnQty ?? null,
          });
        }
      }
      cancel();
      toast({ title: t("catalog.saved"), variant: "success" });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("catalog.invalidForm"),
      );
    }
  }

  async function confirmDeactivate() {
    const item = pendingDeactivate;
    if (!item || !canManageCatalog) return;
    try {
      await setItemActive(item.id, false);
      setPendingDeactivate(null);
      toast({ title: t("catalog.deactivated"), variant: "success" });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("catalog.invalidForm"),
      );
    }
  }

  if (!ready) {
    return <p className="text-muted-foreground">{t("common.loading")}</p>;
  }

  return (
    <div className="space-y-4">
      {mode === "list" ? (
        <>
          {error ? (
            <p className="text-sm text-primary" role="alert">
              {error}
            </p>
          ) : null}
          <div className="flex flex-wrap items-center justify-between gap-2">
            <label className="flex items-center gap-2 text-sm text-foreground">
              <input
                type="checkbox"
                checked={showInactive}
                onChange={(e) => {
                  setPage(1);
                  setShowInactive(e.target.checked);
                }}
              />
              {t("catalog.showInactive")}
            </label>
            <Button type="button" size="sm" onClick={startCreate}>
              {t("catalog.addItem")}
            </Button>
          </div>
          {loadingItems ? (
            <p
              className="py-6 text-center text-sm text-muted-foreground"
              role="status"
            >
              {t("common.loading")}
            </p>
          ) : items.length === 0 ? (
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
          {total > 50 ? (
            <div className="flex items-center justify-between gap-3 py-3">
              <span className="text-sm text-muted-foreground">
                {page} / {Math.ceil(total / 50)}
              </span>
              <div className="flex gap-2">
                <button
                  type="button"
                  aria-label={t("wizard.back")}
                  className="rounded-md border border-border px-3 py-2 text-sm disabled:opacity-50"
                  disabled={page <= 1 || loadingItems}
                  onClick={() => setPage((value) => value - 1)}
                >
                  ‹
                </button>
                <button
                  type="button"
                  aria-label={t("wizard.next")}
                  className="rounded-md border border-border px-3 py-2 text-sm disabled:opacity-50"
                  disabled={page >= Math.ceil(total / 50) || loadingItems}
                  onClick={() => setPage((value) => value + 1)}
                >
                  ›
                </button>
              </div>
            </div>
          ) : null}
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
          <LookupControls
            lookup={lookups.categoryLookup}
            label={t("catalog.category")}
          />
          <LookupControls
            lookup={lookups.locationLookup}
            label={t("move.location")}
            search={lookups.locationQuery}
            onSearch={lookups.setLocationQuery}
          />
          {mode === "edit" ? (
            <LookupControls
              lookup={{
                page: thresholdPage,
                total: thresholdTotal,
                loading: loadingThresholds,
                error: null,
                setPage: setThresholdPage,
              }}
              label={t("catalog.locationPars")}
            />
          ) : null}
          <ItemForm
            values={form}
            onChange={(next) => {
              if (next.categorySlug !== form.categorySlug)
                setSelectedCategoryId(
                  lookups.categories.find(
                    (row) => row.slug === next.categorySlug,
                  )?.id ?? "",
                );
              setForm(next);
            }}
            onSubmit={save}
            onCancel={cancel}
            submitLabel={
              mode === "create" ? t("common.create") : t("common.save")
            }
            locations={lookups.locations}
            categories={lookups.categories}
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
