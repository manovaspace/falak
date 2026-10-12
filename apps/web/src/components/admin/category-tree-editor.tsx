"use client";

import type { Category } from "@fryto/ops-core";
import { buildCategoryTree, type CategoryNode } from "@fryto/ops-core";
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
  CornerDownRightIcon,
  cn,
  FolderIcon,
  iconProps,
  toast,
} from "@manovaspace/ui";
import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
import {
  LookupControls,
  useInventoryLookups,
} from "@/components/ops/inventory-lookups";
import { useOps } from "@/components/ops/ops-provider";

export interface CategoryFormValues {
  name: string;
  parentId: string;
  iconSlug: string;
  active: boolean;
}

const emptyCategoryForm = (parentId = ""): CategoryFormValues => ({
  name: "",
  parentId,
  iconSlug: "",
  active: true,
});

function CategoryTreeNode({
  node,
  depth,
  onEdit,
  onAddChild,
  onDeactivate,
}: {
  node: CategoryNode;
  depth: number;
  onEdit: (cat: Category) => void;
  onAddChild: (parent: Category) => void;
  onDeactivate: (cat: Category) => void;
}) {
  const t = useT();

  return (
    <li className="space-y-2">
      <div
        className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between py-2 px-3 rounded-xl border border-border bg-card shadow-xs transition-all"
        style={{ marginInlineStart: depth * 16 }}
      >
        <div className="flex items-center gap-2 flex-wrap min-w-0">
          {depth > 0 && (
            <CornerDownRightIcon
              {...iconProps({ size: "xs" })}
              className="text-muted-foreground select-none"
            />
          )}
          <FolderIcon
            {...iconProps({ size: "sm" })}
            className="text-muted-foreground"
          />
          <p
            className="font-bold text-sm text-foreground"
            style={{
              textDecoration: node.active ? undefined : "line-through",
            }}
          >
            {node.name}
          </p>
          <span className="text-[10px] font-mono text-muted-foreground bg-muted px-1.5 py-0.5 rounded">
            {node.path}
          </span>
          {!node.active && (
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
            onClick={() => onEdit(node)}
          >
            {t("common.edit")}
          </Button>
          <Button
            type="button"
            size="sm"
            variant="outline"
            className="h-7 px-2.5 text-xs"
            onClick={() => onAddChild(node)}
          >
            {t("common.addChild")}
          </Button>
          {node.active && (
            <Button
              type="button"
              size="sm"
              variant="outline"
              className="h-7 px-2.5 text-xs text-rose-600 hover:text-rose-700 dark:text-rose-400"
              onClick={() => onDeactivate(node)}
            >
              {t("common.deactivate")}
            </Button>
          )}
        </div>
      </div>
      {node.children && node.children.length > 0 && (
        <ul className="space-y-2">
          {node.children.map((child) => (
            <CategoryTreeNode
              key={child.id}
              node={child}
              depth={depth + 1}
              onEdit={onEdit}
              onAddChild={onAddChild}
              onDeactivate={onDeactivate}
            />
          ))}
        </ul>
      )}
    </li>
  );
}

const fieldClass =
  "mt-1 w-full rounded-md border border-input bg-background px-3 py-2 text-base text-foreground outline-none focus:ring-2 focus:ring-primary";

export function CategoryTreeEditor() {
  const { state, createCategory, updateCategory, setCategoryActive } = useOps();
  const { canManageCatalog } = useAuth();
  const t = useT();

  const [mode, setMode] = useState<"tree" | "create" | "edit">("tree");
  const [editingId, setEditingId] = useState<string | null>(null);
  const [form, setForm] = useState<CategoryFormValues>(emptyCategoryForm());
  const [showInactive, setShowInactive] = useState(false);
  const [pendingDeactivate, setPendingDeactivate] = useState<Category | null>(
    null,
  );
  const [error, setError] = useState<string | null>(null);

  const lookups = useInventoryLookups({
    itemsEnabled: false,
    locationsEnabled: false,
    categoriesEnabled: true,
    categoryIds: [editingId ?? "", form.parentId],
    activeOnly: !showInactive,
  });
  const categories = lookups.categories;
  const currentParent = state.categories?.find(
    (row) => row.id === form.parentId,
  );

  const visibleCategories = useMemo(() => {
    return showInactive ? categories : categories.filter((c) => c.active);
  }, [categories, showInactive]);

  const tree = useMemo(() => {
    return buildCategoryTree(visibleCategories);
  }, [visibleCategories]);

  function startCreate(parentId = "") {
    setEditingId(null);
    setForm(emptyCategoryForm(parentId));
    setError(null);
    setMode("create");
  }

  function startEdit(cat: Category) {
    setEditingId(cat.id);
    setForm({
      name: cat.name,
      parentId: cat.parentId ?? "",
      iconSlug: cat.iconSlug ?? "",
      active: cat.active,
    });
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
      setError(t("catalog.staffMutate"));
      return;
    }
    const name = form.name.trim();
    if (!name) {
      setError(t("catalog.invalidForm"));
      return;
    }

    const parentId = form.parentId || null;
    if (parentId === editingId) {
      setError(t("locations.selfParent"));
      return;
    }

    const current = categories.find((c) => c.id === editingId);
    const slug =
      current?.slug ??
      (name
        .toLowerCase()
        .normalize("NFKD")
        .replace(/[^a-z0-9]+/g, "-")
        .replace(/^-|-$/g, "") ||
        `category-${crypto.randomUUID()}`);
    const input = {
      parent_id: parentId,
      slug,
      name_en: name,
      name_fa: name,
      icon_slug: form.iconSlug.trim(),
      sort_order: 0,
    };
    try {
      if (mode === "create") {
        const created = await createCategory(input);
        if (!form.active) await setCategoryActive(created.id, false);
      } else if (editingId) {
        await updateCategory(editingId, input);
        if (current && current.active !== form.active)
          await setCategoryActive(editingId, form.active);
      }
      cancel();
      toast({ title: t("catalog.categorySaved"), variant: "success" });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("catalog.invalidForm"),
      );
    }
  }

  async function confirmDeactivate() {
    const cat = pendingDeactivate;
    if (!cat || !canManageCatalog) return;
    try {
      await setCategoryActive(cat.id, false);
      setPendingDeactivate(null);
      toast({ title: t("catalog.categoryDeactivated"), variant: "success" });
    } catch (cause) {
      setError(
        cause instanceof Error ? cause.message : t("catalog.invalidForm"),
      );
    }
  }

  return (
    <div className="space-y-4">
      <LookupControls
        lookup={lookups.categoryLookup}
        label={t("catalog.parentCategory")}
      />
      {mode === "tree" ? (
        <>
          <div className="flex items-center justify-between">
            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={showInactive}
                onChange={(e) => setShowInactive(e.target.checked)}
              />
              {t("catalog.showInactive")}
            </label>
            <Button type="button" size="sm" onClick={() => startCreate()}>
              {t("catalog.addCategory")}
            </Button>
          </div>

          {tree.length === 0 ? (
            <p className="text-sm text-muted-foreground py-6 text-center">
              {t("catalog.noItems")}
            </p>
          ) : (
            <ul className="space-y-2">
              {tree.map((rootNode) => (
                <CategoryTreeNode
                  key={rootNode.id}
                  node={rootNode}
                  depth={0}
                  onEdit={startEdit}
                  onAddChild={(p) => startCreate(p.id)}
                  onDeactivate={setPendingDeactivate}
                />
              ))}
            </ul>
          )}
        </>
      ) : (
        <form
          className="space-y-4"
          onSubmit={(e) => {
            e.preventDefault();
            save();
          }}
        >
          <h3 className="text-base font-bold text-foreground">
            {mode === "create"
              ? t("catalog.newCategory")
              : t("catalog.editCategory")}
          </h3>

          {error && (
            <p className="text-sm text-rose-500 font-medium" role="alert">
              {error}
            </p>
          )}

          <label className="block text-sm font-medium">
            {t("common.name")}
            <input
              className={fieldClass}
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              required
              autoComplete="off"
            />
          </label>

          <label className="block text-sm font-medium">
            {t("catalog.parentCategory")}
            <select
              className={fieldClass}
              value={form.parentId}
              onChange={(e) => setForm({ ...form, parentId: e.target.value })}
            >
              <option value="">{t("catalog.parentCategoryNone")}</option>
              {form.parentId &&
              !categories.some((row) => row.id === form.parentId) ? (
                <option value={form.parentId}>
                  {currentParent?.name ?? t("catalog.parentCategory")}
                </option>
              ) : null}
              {categories
                .filter((c) => c.active && c.id !== editingId)
                .map((c) => (
                  <option key={c.id} value={c.id}>
                    {"—".repeat(c.depth)} {c.name}
                  </option>
                ))}
            </select>
          </label>

          <label className="block text-sm font-medium">
            {t("catalog.imageSlug")}
            <input
              className={fieldClass}
              value={form.iconSlug}
              onChange={(e) => setForm({ ...form, iconSlug: e.target.value })}
              placeholder="📁 or emoji"
              autoComplete="off"
            />
          </label>

          <label className="flex items-center gap-2 text-sm font-medium">
            <input
              type="checkbox"
              checked={form.active}
              onChange={(e) => setForm({ ...form, active: e.target.checked })}
            />
            {t("common.active")}
          </label>

          <div className="flex flex-wrap gap-2">
            <Button type="submit">
              {mode === "create" ? t("common.create") : t("common.save")}
            </Button>
            <Button type="button" variant="outline" onClick={cancel}>
              {t("common.cancel")}
            </Button>
          </div>
        </form>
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
              {t("catalog.deactivateCategoryTitle")}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t("catalog.deactivateCategoryConfirm", {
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
