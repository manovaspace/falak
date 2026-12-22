"use client";

import type { ListItemsData } from "@falak/core/api/generated";
import { EntityPagination, Row, RowList } from "@manovaspace/ui";
import { useState } from "react";
import { InlineLoadError } from "../../../components/InlineLoadError";
import { ToneBadge } from "../../../components/ui";
import { type Locale, useI18n } from "../../../lib/i18n";
import { localizedName } from "../../../lib/localized-name";
import { useLinkedItemsPage } from "../api/inventory";
import { itemToUi } from "../model/mappers";

/** Rows per page in the linked-items section of a category or location. */
const LINKED_PAGE_SIZE = 20;

type ItemsQuery = Omit<
  NonNullable<ListItemsData["query"]>,
  "page" | "page_size"
>;

/**
 * One server page of items linked to a category or location. Counts and rows
 * come from `/items` with the link as its filter; nothing is read from the
 * preloaded catalog.
 */
export function LinkedItems({
  heading,
  query,
  rowEnd,
  showCount = false,
  locale,
}: {
  heading: string;
  query: ItemsQuery;
  rowEnd: "stock" | "status";
  showCount?: boolean;
  locale: Locale;
}) {
  const { t, localizeDigits } = useI18n();
  const [page, setPage] = useState(1);
  const params = { ...query, page, page_size: LINKED_PAGE_SIZE };
  const result = useLinkedItemsPage(params);
  const items = (result.data?.items ?? []).map(itemToUi);
  const total = result.data?.total ?? 0;
  const totalPages = Math.max(1, Math.ceil(total / LINKED_PAGE_SIZE));
  const count =
    showCount && result.data ? ` (${localizeDigits(String(total))})` : "";

  return (
    <section className="mt-9 md:mt-12">
      <div className="flex items-center justify-between mb-4">
        <h3>
          {heading}
          {count}
        </h3>
      </div>
      {result.isError && (
        <InlineLoadError
          message={t("catalogLoadFailed")}
          onRetry={() => void result.refetch()}
        />
      )}
      {result.data && total === 0 && (
        <p className="-mt-1.5 text-xs leading-relaxed text-muted-foreground">
          {t("empty")}
        </p>
      )}
      {items.length > 0 && (
        <RowList>
          {items.map((item) => (
            <Row
              key={item.id}
              trailing={
                rowEnd === "stock" ? (
                  item.stock === undefined ? undefined : (
                    <ToneBadge tone="default">
                      {localizeDigits(String(item.stock))} {t(item.unit)}
                    </ToneBadge>
                  )
                ) : (
                  <ToneBadge
                    tone={item.active !== false ? "success" : "neutral"}
                  >
                    {item.active !== false ? t("active") : t("inactive")}
                  </ToneBadge>
                )
              }
            >
              <span className="min-w-0 flex-1 text-start">
                <strong>{localizedName(item, locale)}</strong>
              </span>
            </Row>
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
            t("transactionsPageOf")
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
