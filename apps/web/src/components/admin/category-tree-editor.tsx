"use client";

import type { Category } from "@fryto/ops-core";
import {
  buildCategoryTree,
  type CategoryNode,
  computePath,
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
import { useMemo, useState } from "react";
import { useAuth } from "@/components/auth/auth-provider";
import { useT } from "@/components/i18n/locale-provider";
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
        className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between py-2 px-3 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900/60 shadow-xs hover:border-slate-300 dark:hover:border-slate-700 transition-all"
        style={{ marginInlineStart: depth * 16 }}
      >
        <div className="flex items-center gap-2 flex-wrap min-w-0">
          {depth > 0 && (
            <span className="text-slate-400 select-none text-xs font-mono">
              ↳
            </span>
          )}
          <span className="text-base select-none">{node.iconSlug || "📁"}</span>
          <p
            className="font-bold text-sm text-slate-900 dark:text-slate-100"
            style={{
              textDecoration: node.active ? undefined : "line-through",
            }}
          >
            {node.name}
          </p>
          <span className="text-[10px] font-mono text-slate-400 bg-slate-100 dark:bg-slate-800 px-1.5 py-0.5 rounded">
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
  "mt-1 w-full rounded-md border px-3 py-2 text-base outline-none focus:ring-2 focus:ring-primary";
const fieldStyle = {
  borderColor: "var(--fryto-steel)",
  color: "var(--fryto-charcoal)",
  background: "var(--fryto-white)",
} as const;

export function CategoryTreeEditor() {
  const { state, setState } = useOps();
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

  const categories = state.categories ?? [];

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

  function save() {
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

    const parent = parentId ? categories.find((c) => c.id === parentId) : null;
    const path = computePath(parentId, name, parent?.path);
    const depth = parent ? parent.depth + 1 : 0;

    setState((prev) => {
      const currentCats = prev.categories ?? [];
      if (mode === "create") {
        const newCat: Category = {
          id: `cat-${crypto.randomUUID()}`,
          name,
          parentId,
          path,
          depth,
          iconSlug: form.iconSlug.trim() || undefined,
          active: form.active,
        };
        return { ...prev, categories: [...currentCats, newCat] };
      }

      return {
        ...prev,
        categories: currentCats.map((c) =>
          c.id === editingId
            ? {
                ...c,
                name,
                parentId,
                path,
                depth,
                iconSlug: form.iconSlug.trim() || undefined,
                active: form.active,
              }
            : c,
        ),
      };
    });

    cancel();
    toast({ title: t("catalog.categorySaved"), variant: "success" });
  }

  function confirmDeactivate() {
    const cat = pendingDeactivate;
    if (!cat || !canManageCatalog) return;
    setState((prev) => ({
      ...prev,
      categories: (prev.categories ?? []).map((c) =>
        c.id === cat.id ? { ...c, active: false } : c,
      ),
    }));
    setPendingDeactivate(null);
    toast({ title: t("catalog.categoryDeactivated"), variant: "success" });
  }

  return (
    <div className="space-y-4">
      {mode === "tree" ? (
        <>
          <div className="flex items-center justify-between">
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
            <Button type="button" size="sm" onClick={() => startCreate()}>
              {t("catalog.addCategory")}
            </Button>
          </div>

          {tree.length === 0 ? (
            <p className="text-sm text-slate-500 py-6 text-center">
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
          <h3 className="text-base font-bold text-slate-900 dark:text-slate-100">
            {mode === "create"
              ? t("catalog.newCategory")
              : t("catalog.editCategory")}
          </h3>

          {error && (
            <p className="text-sm text-rose-500 font-medium" role="alert">
              {error}
            </p>
          )}

          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("common.name")}
            <input
              className={fieldClass}
              style={fieldStyle}
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              required
              autoComplete="off"
            />
          </label>

          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("catalog.parentCategory")}
            <select
              className={fieldClass}
              style={fieldStyle}
              value={form.parentId}
              onChange={(e) => setForm({ ...form, parentId: e.target.value })}
            >
              <option value="">{t("catalog.parentCategoryNone")}</option>
              {categories
                .filter((c) => c.active && c.id !== editingId)
                .map((c) => (
                  <option key={c.id} value={c.id}>
                    {"—".repeat(c.depth)} {c.name}
                  </option>
                ))}
            </select>
          </label>

          <label
            className="block text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
            {t("catalog.imageSlug")}
            <input
              className={fieldClass}
              style={fieldStyle}
              value={form.iconSlug}
              onChange={(e) => setForm({ ...form, iconSlug: e.target.value })}
              placeholder="📁 or emoji"
              autoComplete="off"
            />
          </label>

          <label
            className="flex items-center gap-2 text-sm font-medium"
            style={{ color: "var(--fryto-charcoal)" }}
          >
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
        onOpenChange={(open) => {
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
