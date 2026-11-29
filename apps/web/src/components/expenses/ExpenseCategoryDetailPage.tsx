"use client";

import type { ExpenseCategory } from "@falak/core/api/generated";
import { Button, EmptyState, EntityPagination, RowList } from "@manovaspace/ui";
import {
  type QueryClient,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useRouter } from "next/navigation";
import { type FormEvent, type ReactNode, useState } from "react";
import { opsApi } from "../../lib/api";
import { usePermissions } from "../../lib/auth";
import {
  EXPENSE_CATEGORIES_QUERY_KEY,
  isCategoryConflict,
  saveExpenseCategory,
  setExpenseCategoryActive,
  useExpenseCategoriesAdmin,
} from "../../lib/data/expense-categories";
import {
  expenseKeys,
  expensesPageToResult,
  toExpenseSortKey,
} from "../../lib/data/expenses";
import { type MessageKey, useI18n } from "../../lib/i18n";
import { useShellTitle } from "../../lib/shell-title";
import { useDialog } from "../Dialog";
import Icon from "../Icon";
import { InlineLoadError } from "../InlineLoadError";
import { LoadingSpinner } from "../loading/LoadingSpinner";
import { IconButton, TextField, ToneBadge } from "../ui";
import { ExpenseRow } from "./ExpenseRow";

/** Expenses per page in the expenses-in-category section. */
const CATEGORY_EXPENSE_PAGE_SIZE = 20;

type NameDraft = { fa: string; en: string };

function invalidateCategories(client: QueryClient) {
  return Promise.all([
    client.invalidateQueries({ queryKey: EXPENSE_CATEGORIES_QUERY_KEY }),
    client.invalidateQueries({
      queryKey: [...EXPENSE_CATEGORIES_QUERY_KEY, "all"],
    }),
  ]);
}

export default function ExpenseCategoryDetailPage({ id }: { id: string }) {
  const { t, locale } = useI18n();
  const router = useRouter();
  const permissions = usePermissions();
  const categories = useExpenseCategoriesAdmin();
  const category = categories.data?.find((cat) => cat.id === id);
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
      <CategoryDetail
        key={category.id}
        category={category}
        canReadExpenses={permissions.has("finance.entries.read")}
      />
    );
  } else if (!categories.data) {
    body = categories.isError ? (
      <InlineLoadError
        message={t("catalogLoadFailed")}
        onRetry={() => void categories.refetch()}
      />
    ) : (
      <p role="status" className="field-hint">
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
              <ToneBadge tone={category.is_active ? "success" : "neutral"}>
                {category.is_active ? t("active") : t("inactive")}
              </ToneBadge>
              <span className="catalog-detail__subtext">{secondaryName}</span>
            </div>
          </div>
        )}
      </div>

      <div className="catalog-detail__body">{body}</div>
    </div>
  );
}

function CategoryDetail({
  category,
  canReadExpenses,
}: {
  category: ExpenseCategory;
  canReadExpenses: boolean;
}) {
  return (
    <div className="detail-cards">
      <CategoryEditSection category={category} />
      {canReadExpenses && <CategoryExpenses categoryId={category.id} />}
    </div>
  );
}

function CategoryEditSection({ category }: { category: ExpenseCategory }) {
  const { t } = useI18n();
  const client = useQueryClient();
  const { confirm } = useDialog();
  // `synced` is the last server state the form was built from; `draft` is what
  // the user sees. Server changes overwrite the draft only when it is not dirty.
  const [synced, setSynced] = useState<NameDraft>({
    fa: category.name_fa,
    en: category.name_en,
  });
  const [draft, setDraft] = useState<NameDraft>(synced);
  const [saving, setSaving] = useState(false);
  const [toggling, setToggling] = useState(false);
  const [error, setError] = useState<MessageKey | null>(null);
  const [saved, setSaved] = useState(false);

  const dirty = draft.fa !== synced.fa || draft.en !== synced.en;
  if (synced.fa !== category.name_fa || synced.en !== category.name_en) {
    const next = { fa: category.name_fa, en: category.name_en };
    setSynced(next);
    if (!dirty) setDraft(next);
  }

  const trimmedFa = draft.fa.trim();
  const trimmedEn = draft.en.trim();
  const busy = saving || toggling;

  function editField(field: keyof NameDraft, value: string) {
    setSaved(false);
    setDraft((current) => ({ ...current, [field]: value }));
  }

  async function handleSave(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!trimmedFa || !trimmedEn || !dirty || busy) return;
    setSaving(true);
    setError(null);
    setSaved(false);
    try {
      const updated = await saveExpenseCategory({
        id: category.id,
        name_fa: trimmedFa,
        name_en: trimmedEn,
      });
      setDraft({ fa: updated.name_fa, en: updated.name_en });
      await invalidateCategories(client);
      setSaved(true);
    } catch (err) {
      setError(
        isCategoryConflict(err) ? "categoryConflictError" : "errorGeneric",
      );
    } finally {
      setSaving(false);
    }
  }

  async function handleToggleActive() {
    if (category.is_active) {
      const ok = await confirm({
        title: t("deactivateConfirmTitle"),
        body: t("deactivateConfirmBody"),
        confirmLabel: t("deactivate"),
        tone: "warning",
      });
      if (!ok) return;
    }
    setToggling(true);
    setError(null);
    setSaved(false);
    try {
      await setExpenseCategoryActive(category.id, !category.is_active);
      await invalidateCategories(client);
      setSaved(true);
    } catch {
      setError("errorGeneric");
    } finally {
      setToggling(false);
    }
  }

  return (
    <section className="section-block">
      <div className="section-heading">
        <h3>{t("editExpenseCategory")}</h3>
      </div>
      <form onSubmit={handleSave} className="flex flex-col gap-4">
        <TextField
          label={t("expenseCategoryNameFA")}
          value={draft.fa}
          onChange={(e) => editField("fa", e.target.value)}
          dir="rtl"
          required
        />
        <TextField
          label={t("expenseCategoryNameEN")}
          value={draft.en}
          onChange={(e) => editField("en", e.target.value)}
          required
        />
        {error && (
          <p role="alert" className="text-sm text-destructive">
            {t(error)}
          </p>
        )}
        {saved && (
          <p
            role="status"
            aria-live="polite"
            className="flex items-center gap-1 text-xs font-medium text-success-ink"
          >
            <Icon name="check" className="size-4" />
            {t("saved")}
          </p>
        )}
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Button
            type="button"
            variant="secondary"
            onClick={handleToggleActive}
            disabled={busy}
          >
            {category.is_active ? t("deactivate") : t("activate")}
          </Button>
          <Button
            type="submit"
            disabled={busy || !dirty || !trimmedFa || !trimmedEn}
          >
            {saving ? <LoadingSpinner size="sm" tone="inverse" /> : t("save")}
          </Button>
        </div>
      </form>
    </section>
  );
}

/**
 * One server page of expenses in the category. Fetched only when the viewer
 * can read expenses; the parent decides that.
 */
function CategoryExpenses({ categoryId }: { categoryId: string }) {
  const { locale, t, localizeDigits } = useI18n();
  const router = useRouter();
  const [page, setPage] = useState(1);
  const result = useQuery({
    queryKey: [...expenseKeys.list, "category", categoryId, page],
    queryFn: () =>
      opsApi.listExpenses({
        category_id: categoryId,
        page,
        page_size: CATEGORY_EXPENSE_PAGE_SIZE,
        sort: toExpenseSortKey(null),
      }),
    placeholderData: (previous) => previous,
  });
  const { items: expenses, total } = result.data
    ? expensesPageToResult(result.data)
    : { items: [], total: 0 };
  const totalPages = Math.max(1, Math.ceil(total / CATEGORY_EXPENSE_PAGE_SIZE));
  const count = result.data ? ` (${localizeDigits(String(total))})` : "";

  return (
    <section className="section-block">
      <div className="section-heading">
        <h3>
          {t("expensesInCategory")}
          {count}
        </h3>
      </div>
      {result.isError && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={() => void result.refetch()}
        />
      )}
      {!result.data && !result.isError && (
        <p role="status" className="field-hint">
          {t("loading")}
        </p>
      )}
      {result.data && total === 0 && <p className="field-hint">{t("empty")}</p>}
      {expenses.length > 0 && (
        <RowList variant="flush" className="[--page-gutter:0px]">
          {expenses.map((expense) => (
            <ExpenseRow
              key={expense.id}
              expense={expense}
              selected={false}
              onOpen={(opened) =>
                router.push(`/finance/expenses?expense=${opened.id}`)
              }
            />
          ))}
        </RowList>
      )}
      {totalPages > 1 && (
        <EntityPagination
          page={page}
          totalPages={totalPages}
          prevLabel={t("paginationPrevious")}
          nextLabel={t("paginationNext")}
          pageOf={({ page: p, total: tot }) =>
            t("expensesPageOf")
              .replace("{page}", String(p))
              .replace("{of}", String(tot))
          }
          onPageChange={setPage}
          locale={locale === "fa" ? "fa-IR" : "en-US"}
        />
      )}
    </section>
  );
}
