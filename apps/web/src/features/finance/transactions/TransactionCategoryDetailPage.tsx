"use client";

import { Badge, Button, EmptyState } from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { type ReactNode, useRef, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { BackButton } from "../../../components/ui";
import { useI18n } from "../../../lib/i18n";
import { useShellTitle } from "../../../lib/shell-title";
import { useCan } from "../../../shared/capabilities";
import { useSavedNotice } from "../../../shared/saved-notice";
import {
  useTransactionCategories,
  useTransactionCategoriesAdmin,
  useUpdateTransactionCategory,
} from "../api/categories";
import { EntityStatusField } from "../EntityStatusSheet";
import {
  type CategoryFormValues,
  categoryPatch,
  normalizeFieldToggles,
  type TransactionCategory,
} from "../model/categories";
import {
  CategoryFacts,
  CategoryStatusSheet,
  CategoryTransactions,
} from "./CategoryDetailContent";
import { CategoryForm } from "./CategoryForm";
import { CATEGORY_NATURE_LABEL_KEYS } from "./category-helpers";
import { PartyFormFooter } from "./TransactionPartyForms";

const DETAIL_EDIT_FORM_ID = "category-detail-edit-form";

export default function TransactionCategoryDetailPage({ id }: { id: string }) {
  const { t, locale } = useI18n();
  const router = useRouter();
  const can = useCan();
  const canManage = can("finance.categories.manage");
  const canReadEntries = can("finance.entries.read");

  const adminQuery = useTransactionCategoriesAdmin(canManage);
  const activeQuery = useTransactionCategories();
  const categoriesQuery = canManage ? adminQuery : activeQuery;

  const categories = categoriesQuery.data ?? [];
  const category = categories.find((cat) => cat.id === id);

  const primaryName = category
    ? locale === "fa"
      ? category.name_fa
      : category.name_en
    : null;
  const secondaryName = category
    ? locale === "fa"
      ? category.name_en
      : category.name_fa
    : null;
  useShellTitle(primaryName);

  let body: ReactNode;
  if (category) {
    body = (
      <CategoryDetailBody
        key={category.id}
        category={category}
        categories={categories}
        canManage={canManage}
        canReadEntries={canReadEntries}
      />
    );
  } else if (!categoriesQuery.data) {
    body = categoriesQuery.isError ? (
      <InlineLoadError
        message={t("catalogLoadFailed")}
        onRetry={() => void categoriesQuery.refetch()}
      />
    ) : (
      <p role="status" className="text-xs text-muted-foreground">
        {t("loading")}
      </p>
    );
  } else {
    body = <EmptyState title={t("catalogEntryNotFound")} />;
  }

  return (
    <div className="pt-12 pb-8 max-[35rem]:pt-8">
      <div className="flex items-center gap-4 mb-6">
        <BackButton
          className="border-border bg-card"
          label={t("back")}
          onClick={() => router.push("/finance/categories")}
        />
        {category && (
          <div>
            <h2 className="m-0 text-xl font-bold">{primaryName}</h2>
            <div className="flex items-center gap-2 mt-1">
              <Badge variant={category.is_active ? "default" : "secondary"}>
                {category.is_active ? t("active") : t("inactive")}
              </Badge>
              <Badge variant="outline">
                {t(CATEGORY_NATURE_LABEL_KEYS[category.nature])}
              </Badge>
              <span className="text-xs text-muted-foreground">
                {secondaryName}
              </span>
            </div>
          </div>
        )}
      </div>

      <div>{body}</div>
    </div>
  );
}

function CategoryDetailBody({
  category,
  categories,
  canManage,
  canReadEntries,
}: {
  category: TransactionCategory;
  categories: readonly TransactionCategory[];
  canManage: boolean;
  canReadEntries: boolean;
}) {
  const { t } = useI18n();
  const update = useUpdateTransactionCategory();
  const saved = useSavedNotice();
  const [editing, setEditing] = useState(false);
  const [canSave, setCanSave] = useState(false);
  const [statusSheetOpen, setStatusSheetOpen] = useState(false);
  const statusTriggerRef = useRef<HTMLButtonElement | null>(null);

  const handleSave = async (values: CategoryFormValues) => {
    const patch = categoryPatch(category, values);
    if (Object.keys(patch).length === 0) {
      setEditing(false);
      return;
    }
    await update.mutateAsync({ id: category.id, patch });
    setEditing(false);
    saved.show(t("saved"));
  };

  const saveStatus = async (isActive: boolean) => {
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

  return (
    <div className="flex flex-col gap-6">
      <section className="mt-9 md:mt-12 space-y-4">
        <div className="flex items-center justify-between gap-2">
          <h3 className="m-0 text-sm font-semibold text-foreground">
            {editing ? t("editTransactionCategory") : t("specifications")}
          </h3>
          {canManage && !editing && (
            <Button
              type="button"
              variant="outline"
              size="touch"
              onClick={() => setEditing(true)}
            >
              {t("edit")}
            </Button>
          )}
        </div>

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

        {editing && canManage ? (
          <div className="space-y-4">
            <CategoryForm
              key={category.id}
              formId={DETAIL_EDIT_FORM_ID}
              idPrefix="category-detail-edit"
              current={{
                ...category,
                field_toggles: normalizeFieldToggles(category.field_toggles),
              }}
              categories={categories}
              pending={update.isPending}
              onCanSaveChange={setCanSave}
              onSubmit={handleSave}
            />
            <div className="flex flex-wrap items-center justify-end gap-2">
              <PartyFormFooter
                formId={DETAIL_EDIT_FORM_ID}
                submitLabel={t("save")}
                disabled={!canSave || update.isPending}
                onCancel={() => setEditing(false)}
              />
            </div>
          </div>
        ) : (
          <>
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
            {canManage && (
              <CategoryStatusSheet
                open={statusSheetOpen}
                category={category}
                pending={update.isPending}
                returnFocus={statusTriggerRef}
                onClose={() => setStatusSheetOpen(false)}
                onSubmit={saveStatus}
              />
            )}
          </>
        )}
      </section>

      {canReadEntries && (
        <section className="mt-9 md:mt-12">
          <CategoryTransactions categoryId={category.id} bleed={false} />
        </section>
      )}
    </div>
  );
}
