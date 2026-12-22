"use client";

import { useDelayedLoading } from "@manovaspace/ui/loading";
import { useEffect, useRef, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { SKELETON_DELAY_MS } from "../../../components/loading/min-skeleton";
import ResponsiveSheet from "../../../components/Sheet";
import { IconButton } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useCan } from "../../../shared/capabilities";
import { useSavedNotice } from "../../../shared/saved-notice";
import { useUpdateTransactionCategory } from "../api/categories";
import { EntityStatusField } from "../EntityStatusSheet";
import {
  type CategoryFormValues,
  categoryPatch,
  normalizeFieldToggles,
  type TransactionCategory,
} from "../model/categories";
import { PartyFactsSkeleton } from "../PartyFactsSkeleton";
import { type PartyDetailView, showsPartyEditPen } from "../party-detail-view";
import {
  CategoryFacts,
  CategoryStatusSheet,
  CategoryTransactions,
} from "./CategoryDetailContent";
import { CategoryForm } from "./CategoryForm";
import { PartyFormFooter } from "./TransactionPartyForms";

const EDIT_FORM_ID = "category-edit-form";

/**
 * Detail of one finance category in a full sheet: nature/hierarchy/toggles facts,
 * edit view, activate/deactivate, and transactions in this category (gated on
 * `finance.entries.read`). `categoryId` null means closed.
 */
export function TransactionCategoryDetailSheet({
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
  category: TransactionCategory | undefined;
  categories: readonly TransactionCategory[];
  listPending: boolean;
  listError: boolean;
  onRetryList: () => void;
  onClose: () => void;
  onMissing: () => void;
}) {
  const { t, locale } = useI18n();
  const can = useCan();
  const canManage = can("finance.categories.manage");
  const canReadEntries = can("finance.entries.read");

  const update = useUpdateTransactionCategory();
  const saved = useSavedNotice();
  const [view, setView] = useState<PartyDetailView>({ kind: "detail" });
  const [statusSheetOpen, setStatusSheetOpen] = useState(false);
  const [editCanSave, setEditCanSave] = useState(false);
  const statusTriggerRef = useRef<HTMLButtonElement | null>(null);

  const factsPending =
    category === undefined && categoryId !== null && listPending;
  const showFactsSkeleton = useDelayedLoading(factsPending, SKELETON_DELAY_MS);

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
    setStatusSheetOpen(false);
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

  const saveStatus = async (isActive: boolean) => {
    if (!category) return;
    await update.mutateAsync({
      id: category.id,
      patch: { is_active: isActive },
    });
    setStatusSheetOpen(false);
    saved.show(
      t(
        isActive
          ? "categoryStatusActivatedNotice"
          : "categoryStatusDeactivatedNotice",
      ),
    );
  };

  const primaryName = category
    ? locale === "fa"
      ? category.name_fa
      : category.name_en
    : undefined;

  return (
    <ResponsiveSheet
      variant="full"
      title={primaryName ?? t("transactionCategory")}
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
            <CategoryFacts
              category={category}
              categories={categories}
              statusField={
                <EntityStatusField
                  isActive={category.is_active}
                  editable={canManage}
                  triggerRef={statusTriggerRef}
                  onOpen={() => setStatusSheetOpen(true)}
                />
              }
            />
          ) : (
            listError && (
              <InlineLoadError
                message={t("catalogLoadFailed")}
                onRetry={onRetryList}
              />
            )
          )}

          {canManage && category && (
            <CategoryStatusSheet
              open={statusSheetOpen}
              category={category}
              pending={update.isPending}
              returnFocus={statusTriggerRef}
              onClose={() => setStatusSheetOpen(false)}
              onSubmit={saveStatus}
            />
          )}

          {canReadEntries && category && (
            <CategoryTransactions categoryId={category.id} />
          )}
        </div>
      )}
    </ResponsiveSheet>
  );
}
