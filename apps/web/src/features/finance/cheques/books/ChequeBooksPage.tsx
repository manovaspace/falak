"use client";

import type { ChequeBookStatus } from "@falak/core/api/generated";
import {
  Button,
  DataValue,
  EmptyState,
  type EntityListQueryState,
  entityTableCellClass,
  entityTableEndEdgeCellClass,
  entityTableHeaderRowClass,
  entityTableStartEdgeCellClass,
  type FilterSheetField,
  InfiniteScrollTrigger,
  Row,
  RowList,
  TableCell,
  TableHead,
  TableRow,
  TableRowAction,
} from "@manovaspace/ui";
import type { ListPageFilterChip } from "@manovaspace/ui/experimental";
import { usePathname, useRouter, useSearchParams } from "next/navigation";
import { useMemo, useState } from "react";
import AdaptiveEntityTable from "../../../../components/AdaptiveEntityTable";
import Icon from "../../../../components/Icon";
import NotAllowed from "../../../../components/NotAllowed";
import { AppListPage } from "../../../../components/page/AppListPage";
import { ToneBadge } from "../../../../components/ui";
import { useI18n } from "../../../../lib/i18n";
import { useCan } from "../../../../shared/capabilities";
import { useMoneyAccounts } from "../../api/money-accounts";
import { useChequeBooks } from "../api/books";
import { ChequeSectionNav } from "../ChequeSectionNav";
import { ChequeBookCreateSheet } from "./ChequeBookCreateSheet";
import { ChequeBookDetailSheet } from "./ChequeBookDetailSheet";
import { bookStatusLabelKey, bookStatusTone } from "./model/book-helpers";

export function ChequeBooksPage() {
  const can = useCan();
  if (!can("finance.cheques.read")) {
    return <NotAllowed />;
  }
  return <ChequeBooksContent />;
}

function ChequeBooksContent() {
  const { t, localizeDigits } = useI18n();
  const can = useCan();
  const router = useRouter();
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const openBookId = searchParams.get("open");

  const canManage = can("finance.cheque_books.manage");
  const canReadAccounts = can("finance.accounts.read");

  const [accountId, setAccountId] = useState("");
  const [status, setStatus] = useState<ChequeBookStatus | "">("");
  const [createOpen, setCreateOpen] = useState(false);

  const accountsQuery = useMoneyAccounts({ enabled: canReadAccounts });
  const books = useChequeBooks({ moneyAccountId: accountId, status }, true);

  const accountNames = useMemo(
    () => new Map((accountsQuery.data ?? []).map((a) => [a.id, a.label])),
    [accountsQuery.data],
  );

  function setOpenBook(id: string | null) {
    const params = new URLSearchParams(searchParams.toString());
    if (id) params.set("open", id);
    else params.delete("open");
    const qs = params.toString();
    router.replace(qs ? `${pathname}?${qs}` : pathname, { scroll: false });
  }

  const clearAll = () => {
    setAccountId("");
    setStatus("");
  };

  const hasFilters = Boolean(accountId || status);
  const chips: ListPageFilterChip[] = [];
  if (accountId) {
    chips.push({
      id: "account",
      label: `${t("chequeBooksAccount")}: ${accountNames.get(accountId) ?? accountId}`,
      onRemove: () => setAccountId(""),
    });
  }
  if (status) {
    chips.push({
      id: "status",
      label: `${t("chequeBooksStatusFilter")}: ${t(bookStatusLabelKey(status))}`,
      onRemove: () => setStatus(""),
    });
  }

  const filterFields: FilterSheetField[] = [
    {
      kind: "single",
      id: "account",
      label: t("chequeBooksAccount"),
      allLabel: t("chequesAllAccounts"),
      value: accountId || null,
      options: (accountsQuery.data ?? []).map((a) => ({
        value: a.id,
        label: a.label,
      })),
      onValueChange: (next) => setAccountId(next ?? ""),
    },
    {
      kind: "single",
      id: "status",
      label: t("chequeBooksStatusFilter"),
      allLabel: t("chequesStatusAll"),
      value: status || null,
      options: (["active", "finished", "cancelled"] as const).map((s) => ({
        value: s,
        label: t(bookStatusLabelKey(s)),
      })),
      onValueChange: (next) => setStatus((next ?? "") as ChequeBookStatus | ""),
    },
  ];

  const tableState: EntityListQueryState = {
    isLoading: books.query.isLoading,
    isError: books.query.isError,
    isEmpty: books.items.length === 0,
    hasActiveFilters: hasFilters,
    loadErrorMessage: t("chequeBooksLoadError"),
    retryLabel: t("retry"),
    onRetry: () => void books.query.refetch(),
    emptyMessage: t("chequeBooksEmpty"),
    emptyFilteredMessage: t("chequeBooksNoMatch"),
    clearFiltersLabel: t("clearAllFilters"),
    onClearFilters: clearAll,
    emptyContent: (
      <EmptyState
        icon={<Icon name="receipt" className="size-7" />}
        title={hasFilters ? t("chequeBooksNoMatch") : t("chequeBooksEmpty")}
        action={
          hasFilters ? (
            <Button type="button" variant="outline" onClick={clearAll}>
              {t("clearAllFilters")}
            </Button>
          ) : canManage ? (
            <Button type="button" onClick={() => setCreateOpen(true)}>
              {t("chequeBooksNew")}
            </Button>
          ) : undefined
        }
      />
    ),
  };

  return (
    <>
      <AppListPage
        aria-label={t("chequeBooksTitle")}
        searchHidden
        lead={<ChequeSectionNav active="books" />}
        search={{
          id: "cheque-books-search",
          placeholder: t("chequeBooksTitle"),
          value: "",
          onValueChange: () => undefined,
        }}
        addAction={
          canManage
            ? {
                label: t("chequeBooksNew"),
                icon: <Icon name="plus" className="size-5 shrink-0" />,
                onClick: () => setCreateOpen(true),
              }
            : undefined
        }
        filters={{
          chips,
          activeCount: chips.length,
          onClearChips: clearAll,
          resultCount: books.items.length,
          sheet: {
            fields: filterFields,
            onReset: clearAll,
            resetDisabled: chips.length === 0,
          },
        }}
        footer={
          <InfiniteScrollTrigger
            hasMore={books.hasMore}
            loading={books.query.isFetchingNextPage}
            failed={books.query.isFetchNextPageError}
            onLoadMore={books.loadMore}
            loadMoreLabel={t("chequesShowMore")}
            loadingLabel={t("commonLoading")}
          />
        }
      >
        <AdaptiveEntityTable
          colSpan={6}
          state={tableState}
          header={
            <TableRow className={entityTableHeaderRowClass}>
              <TableHead className={entityTableStartEdgeCellClass}>
                {t("chequesColBank")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("chequeBooksSeries")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("chequeBooksSerialRangeCol")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("chequeBooksLeavesCol")}
              </TableHead>
              <TableHead className={entityTableCellClass}>
                {t("chequesColAccount")}
              </TableHead>
              <TableHead className={entityTableEndEdgeCellClass}>
                {t("status")}
              </TableHead>
            </TableRow>
          }
          mobile={
            <RowList variant="flush">
              {books.items.map((book) => (
                <Row
                  key={book.id}
                  onPress={() => setOpenBook(book.id)}
                  trailing={
                    <ToneBadge tone={bookStatusTone(book.status)}>
                      {t(bookStatusLabelKey(book.status))}
                    </ToneBadge>
                  }
                >
                  <div className="min-h-11 min-w-0 py-1.5">
                    <div className="flex flex-wrap items-center gap-1.5 font-medium">
                      <span>{book.bank_code}</span>
                      <span>·</span>
                      <span dir="ltr">{book.series}</span>
                    </div>
                    <p className="text-xs text-muted-foreground">
                      {[
                        `${localizeDigits(String(book.first_serial))}–${localizeDigits(String(book.last_serial))}`,
                        localizeDigits(String(book.leaf_count)),
                        book.money_account_label,
                      ]
                        .filter(Boolean)
                        .join(" · ")}
                    </p>
                  </div>
                </Row>
              ))}
            </RowList>
          }
        >
          {books.items.map((book) => (
            <TableRow key={book.id} interactive>
              <TableCell className={entityTableStartEdgeCellClass}>
                <TableRowAction onClick={() => setOpenBook(book.id)}>
                  {book.bank_code}
                </TableRowAction>
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <DataValue dir="ltr" value={book.series} />
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <DataValue
                  dir="ltr"
                  value={`${localizeDigits(String(book.first_serial))}–${localizeDigits(String(book.last_serial))}`}
                />
              </TableCell>
              <TableCell className={entityTableCellClass}>
                <span className="tabular-nums">
                  {localizeDigits(String(book.leaf_count))}
                </span>
              </TableCell>
              <TableCell className={entityTableCellClass}>
                {book.money_account_label ?? "—"}
              </TableCell>
              <TableCell className={entityTableEndEdgeCellClass}>
                <ToneBadge tone={bookStatusTone(book.status)}>
                  {t(bookStatusLabelKey(book.status))}
                </ToneBadge>
              </TableCell>
            </TableRow>
          ))}
        </AdaptiveEntityTable>
      </AppListPage>

      <ChequeBookCreateSheet
        open={createOpen}
        onCreated={(id) => {
          setCreateOpen(false);
          setOpenBook(id);
        }}
        onClose={() => setCreateOpen(false)}
      />

      {openBookId && (
        <ChequeBookDetailSheet
          bookId={openBookId}
          onClose={() => setOpenBook(null)}
        />
      )}
    </>
  );
}
