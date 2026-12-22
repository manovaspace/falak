"use client";

import { InfiniteScrollTrigger, RowList } from "@manovaspace/ui";
import { useRouter } from "next/navigation";
import type { ReactNode, RefObject } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { useI18n } from "../../../lib/i18n";
import { useCategoryTransactionsInfinite } from "../api/transactions";
import { EntityStatusSheet } from "../EntityStatusSheet";
import {
  CORE_FIELD_TOGGLE_KEYS,
  normalDirectionForNature,
  type TransactionCategory,
} from "../model/categories";
import { PartyFact } from "../PartyFact";
import {
  CATEGORY_NATURE_LABEL_KEYS,
  CORE_FIELD_MODE_LABEL_KEYS,
  CORE_FIELD_TOGGLE_LABEL_KEYS,
  standardCategoryLabelKey,
} from "./category-helpers";
import { TransactionRow } from "./TransactionRow";

export function CategoryFacts({
  category,
  categories,
  statusField,
}: {
  category: TransactionCategory;
  categories: readonly TransactionCategory[];
  statusField?: ReactNode;
}) {
  const { t, locale, localizeDigits } = useI18n();
  const parent = category.parent_id
    ? categories.find((c) => c.id === category.parent_id)
    : undefined;
  const parentLabel = parent
    ? locale === "fa"
      ? parent.name_fa
      : parent.name_en
    : "—";
  const stdKey = standardCategoryLabelKey(category.standard_category_code);
  const standardLabel = stdKey
    ? t(stdKey)
    : (category.standard_category_code ?? "—");
  const directionLabel =
    normalDirectionForNature(category.nature) === "in"
      ? t("categoryDirectionIn")
      : t("categoryDirectionOut");

  return (
    <div className="grid grid-cols-2 gap-3 text-xs">
      <PartyFact label={t("transactionCategoryNameFA")}>
        {category.name_fa}
      </PartyFact>
      <PartyFact label={t("transactionCategoryNameEN")} ltr>
        {category.name_en}
      </PartyFact>
      <PartyFact label={t("categoryNature")}>
        {`${t(CATEGORY_NATURE_LABEL_KEYS[category.nature])} · ${directionLabel}`}
      </PartyFact>
      {statusField ?? (
        <PartyFact label={t("status")}>
          {category.is_active ? t("active") : t("inactive")}
        </PartyFact>
      )}
      <PartyFact label={t("categoryParent")}>{parentLabel}</PartyFact>
      <PartyFact label={t("categoryLevel")}>
        {t("categoryLevelValue").replace(
          "{n}",
          localizeDigits(String(category.depth)),
        )}
      </PartyFact>
      <PartyFact label={t("categoryStandardCode")} className="col-span-2">
        {standardLabel}
      </PartyFact>
      <PartyFact label={t("categoryFieldToggles")} className="col-span-2">
        <span className="flex flex-wrap gap-x-3 gap-y-1 font-normal">
          {CORE_FIELD_TOGGLE_KEYS.map((key) => {
            const mode = category.field_toggles[key];
            return (
              <span key={key}>
                {`${t(CORE_FIELD_TOGGLE_LABEL_KEYS[key])}: ${t(CORE_FIELD_MODE_LABEL_KEYS[mode])}`}
              </span>
            );
          })}
        </span>
      </PartyFact>
    </div>
  );
}

export function CategoryStatusSheet({
  open,
  category,
  pending,
  returnFocus,
  onClose,
  onSubmit,
}: {
  open: boolean;
  category: TransactionCategory;
  pending: boolean;
  returnFocus?: RefObject<HTMLElement | null>;
  onClose: () => void;
  onSubmit: (isActive: boolean) => Promise<void>;
}) {
  const { t, locale } = useI18n();
  const entityName = locale === "fa" ? category.name_fa : category.name_en;

  return (
    <EntityStatusSheet
      open={open}
      radioName="category-status"
      title={t("categoryStatusTitle")}
      entityName={entityName}
      isActive={category.is_active}
      pending={pending}
      activeDescription={t("categoryStatusActiveDesc")}
      inactiveDescription={t("categoryStatusInactiveDesc")}
      deactivateBody={t("deactivateCategoryBody")}
      reactivateHint={t("categoryStatusReactivateHint")}
      activateLabel={t("activateCategory")}
      deactivateLabel={t("deactivateCategory")}
      returnFocus={returnFocus}
      onClose={onClose}
      onSubmit={onSubmit}
    />
  );
}

/**
 * Infinite-scroll list of transactions in the category. Fetched only when the
 * viewer can read transactions (`finance.entries.read`); the caller decides that.
 */
export function CategoryTransactions({
  categoryId,
  bleed,
}: {
  categoryId: string;
  bleed?: boolean;
}) {
  const { t, localizeDigits } = useI18n();
  const router = useRouter();
  const list = useCategoryTransactionsInfinite(categoryId);
  const count =
    !list.isPending && !list.isError
      ? ` (${localizeDigits(String(list.total))})`
      : "";

  return (
    <section className="space-y-3 pt-2">
      <h3 className="m-0 text-sm font-semibold text-foreground">
        {t("transactionsInCategory")}
        {count}
      </h3>
      {list.isError && list.items.length === 0 && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={list.refetch}
        />
      )}
      {list.isPending && (
        <p role="status" className="m-0 text-xs text-muted-foreground">
          {t("loading")}
        </p>
      )}
      {!list.isPending && !list.isError && list.total === 0 && (
        <p className="m-0 text-xs text-muted-foreground">{t("empty")}</p>
      )}
      {list.items.length > 0 && (
        <RowList variant="flush" bleed={bleed}>
          {list.items.map((transaction) => (
            <TransactionRow
              key={transaction.id}
              transaction={transaction}
              onOpen={(opened) =>
                router.push(`/finance/transactions?transaction=${opened.id}`)
              }
            />
          ))}
        </RowList>
      )}
      {(list.hasMore ||
        list.isFetchingNextPage ||
        (list.isError && list.items.length > 0)) && (
        <div className="flex w-full justify-center">
          <InfiniteScrollTrigger
            hasMore={list.hasMore}
            loading={list.isFetchingNextPage}
            failed={list.isError && list.items.length > 0}
            onLoadMore={list.loadMore}
            loadMoreLabel={t("paginationLoadMore")}
            retryLabel={t("retry")}
            loadingLabel={t("loading")}
          />
        </div>
      )}
    </section>
  );
}
