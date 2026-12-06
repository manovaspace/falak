"use client";

import { useMinimumVisible } from "@manovaspace/ui/loading";
import { useEffect, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { MIN_SKELETON_MS } from "../../../components/loading/min-skeleton";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton } from "../../../components/ui";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { useSavedNotice } from "../../../shared/saved-notice";
import { useUpdateExpenseCategory } from "../api/categories";
import {
  type CategoryFormValues,
  categoryPatch,
  createCan,
  type ExpenseCategory,
  normalizeFieldToggles,
} from "../model/categories";
import { PartyFactsSkeleton } from "../PartyFactsSkeleton";
import { type PartyDetailView, showsPartyEditPen } from "../party-detail-view";
import {
  CategoryArchiveSection,
  CategoryExpenses,
  CategoryFacts,
} from "./CategoryDetailContent";
import { CategoryForm } from "./CategoryForm";
import { PartyFormFooter } from "./ExpensePartyForms";

const EDIT_FORM_ID = "category-edit-form";

/**
 * Detail of one finance category in a full sheet: nature/hierarchy/toggles facts,
 * edit view, activate/deactivate, and expenses in this category (gated on
 * `finance.entries.read`). `categoryId` null means closed.
 */
export function ExpenseCategoryDetailSheet({
  categoryId,
  category,
  categories,
  listPending,
  listError,
  onRetryList,
  onClose,
  onMissing,
}: {
  categoryId: string | null;
  category: ExpenseCategory | undefined;
  categories: readonly ExpenseCategory[];
  listPending: boolean;
  listError: boolean;
  onRetryList: () => void;
  onClose: () => void;
  onMissing: () => void;
}) {
  const { t, locale } = useI18n();
  const permissions = usePermissions();
  const can = createCan(permissions);
  const canManage = can("finance.categories.manage");
  const canReadEntries = can("finance.entries.read");

  const update = useUpdateExpenseCategory();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [toggleFailed, setToggleFailed] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);

  const factsPending =
    category === undefined && categoryId !== null && listPending;
  const showFactsSkeleton = useMinimumVisible(factsPending, MIN_SKELETON_MS);

  useEffect(() => {
    if (
      categoryId !== null &&
      !listPending &&
      !listError &&
      category === undefined
    ) {
      onMissing();
    }
  }, [categoryId, listPending, listError, category, onMissing]);

  const handleClose = () => {
    setView({ kind: "detail" });
    setToggleFailed(false);
    onClose();
  };

  const save = async (input: CategoryFormValues) => {
    if (!category) return;
    const patch = categoryPatch(category, input);
    if (Object.keys(patch).length === 0) {
      setView({ kind: "detail" });
      return;
    }
    await update.mutateAsync({ id: category.id, patch });
    setView({ kind: "detail" });
    saved.show(t("saved"));
  };

  const toggle = (isActive: boolean) => {
    if (!category) return;
    setToggleFailed(false);
    update
      .mutateAsync({ id: category.id, patch: { is_active: isActive } })
      .then(() => saved.show(t("saved")))
      .catch(() => setToggleFailed(true));
  };

  const primaryName = category
    ? locale === "fa"
      ? category.name_fa
      : category.name_en
    : undefined;

  return (
    <ResponsiveSheet
      variant="full"
      title={primaryName ?? t("expenseCategory")}
      open={categoryId !== null}
      onClose={handleClose}
      onBack={
        view.kind === "edit" ? () => setView({ kind: "detail" }) : undefined
      }
      actions={
        showsPartyEditPen(view, canManage) ? (
          <IconButton
            type="button"
            icon="edit"
            label={t("edit")}
            disabled={!category}
            className="size-11 shrink-0 shadow-none border-0 bg-transparent hover:bg-muted"
            onClick={() => setView({ kind: "edit" })}
          />
        ) : undefined
      }
      footer={
        view.kind === "edit" ? (
          <PartyFormFooter
            formId={EDIT_FORM_ID}
            submitLabel={t("save")}
            disabled={!editCanSave || update.isPending}
            onCancel={() => setView({ kind: "detail" })}
          />
        ) : undefined
      }
      focusKey={view.kind}
    >
      {view.kind === "edit" && category && canManage && (
        <CategoryForm
          key={category.id}
          formId={EDIT_FORM_ID}
          idPrefix="category-edit"
          current={{
            ...category,
            field_toggles: normalizeFieldToggles(category.field_toggles),
          }}
          categories={categories}
          pending={update.isPending}
          onCanSaveChange={setEditCanSave}
          onSubmit={save}
        />
      )}

      {view.kind === "detail" && (
        <div className="space-y-4">
          {saved.notice && (
            <p
              role="status"
              aria-live="polite"
              className="m-0 text-xs font-medium text-success-ink"
            >
              <span className="inline-flex items-center gap-1.5">
                <Icon name="check" className="size-4" />
                {saved.notice.message}
              </span>
            </p>
          )}

          {showFactsSkeleton ? (
            <PartyFactsSkeleton
              cells={["half", "half", "half", "half", "half", "half", "full"]}
            />
          ) : category ? (
            <CategoryFacts category={category} categories={categories} />
          ) : (
            listError && (
              <InlineLoadError
                message={t("catalogLoadFailed")}
                onRetry={onRetryList}
              />
            )
          )}

          {canManage && category && (
            <CategoryArchiveSection
              category={category}
              pending={update.isPending}
              failed={toggleFailed}
              onToggle={toggle}
            />
          )}

          {canReadEntries && category && (
            <CategoryExpenses categoryId={category.id} />
          )}
        </div>
      )}
    </ResponsiveSheet>
  );
}
