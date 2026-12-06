"use client";

import { Badge, Button, EmptyState } from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import { type ReactNode, useState } from "react";
import Icon from "../../../components/Icon";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { IconButton } from "../../../components/ui";
import { usePermissions } from "../../../lib/auth";
import { useI18n } from "../../../lib/i18n";
import { useShellTitle } from "../../../lib/shell-title";
import { useSavedNotice } from "../../../shared/saved-notice";
import {
  useExpenseCategories,
  useExpenseCategoriesAdmin,
  useUpdateExpenseCategory,
} from "../api/categories";
import {
  type CategoryFormValues,
  categoryPatch,
  createCan,
  type ExpenseCategory,
  normalizeFieldToggles,
} from "../model/categories";
import {
  CategoryArchiveSection,
  CategoryExpenses,
  CategoryFacts,
} from "./CategoryDetailContent";
import { CategoryForm } from "./CategoryForm";
import { CATEGORY_NATURE_LABEL_KEYS } from "./category-helpers";
import { PartyFormFooter } from "./ExpensePartyForms";

const DETAIL_EDIT_FORM_ID = "category-detail-edit-form";

export default function ExpenseCategoryDetailPage({ id }: { id: string }) {
  const { t, locale } = useI18n();
  const router = useRouter();
  const permissions = usePermissions();
  const can = createCan(permissions);
  const canManage = can("finance.categories.manage");
  const canReadEntries = can("finance.entries.read");

  const adminQuery = useExpenseCategoriesAdmin(canManage);
  const activeQuery = useExpenseCategories();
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
    <div className="page catalog-detail">
      <div className="catalog-detail__header">
        <IconButton
          className="page-back border-border bg-card"
          icon="back"
          label={t("back")}
          onClick={() => router.push("/finance/categories")}
        />
        {category && (
          <div className="catalog-detail__title-wrap">
            <h2>{primaryName}</h2>
            <div className="catalog-detail__tags">
              <Badge variant={category.is_active ? "default" : "secondary"}>
                {category.is_active ? t("active") : t("inactive")}
              </Badge>
              <Badge variant="outline">
                {t(CATEGORY_NATURE_LABEL_KEYS[category.nature])}
              </Badge>
              <span className="catalog-detail__subtext">{secondaryName}</span>
            </div>
          </div>
        )}
      </div>

      <div className="catalog-detail__body">{body}</div>
    </div>
  );
}

function CategoryDetailBody({
  category,
  categories,
  canManage,
  canReadEntries,
}: {
  category: ExpenseCategory;
  categories: readonly ExpenseCategory[];
  canManage: boolean;
  canReadEntries: boolean;
}) {
  const { t } = useI18n();
  const update = useUpdateExpenseCategory();
  const saved = useSavedNotice();
  const [editing, setEditing] = useState(false);
  const [canSave, setCanSave] = useState(false);
  const [toggleFailed, setToggleFailed] = useState(false);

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

  const handleToggle = (isActive: boolean) => {
    setToggleFailed(false);
    update
      .mutateAsync({ id: category.id, patch: { is_active: isActive } })
      .then(() => saved.show(t("saved")))
      .catch(() => setToggleFailed(true));
  };

  return (
    <div className="detail-cards">
      <section className="section-block space-y-4">
        <div className="flex items-center justify-between gap-2">
          <h3 className="m-0 text-sm font-semibold text-foreground">
            {editing ? t("editExpenseCategory") : t("specifications")}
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
            <CategoryFacts category={category} categories={categories} />
            {canManage && (
              <CategoryArchiveSection
                category={category}
                pending={update.isPending}
                failed={toggleFailed}
                onToggle={handleToggle}
              />
            )}
          </>
        )}
      </section>

      {canReadEntries && (
        <section className="section-block">
          <CategoryExpenses
            categoryId={category.id}
            rowListClassName="[--page-gutter:0px]"
          />
        </section>
      )}
    </div>
  );
}
