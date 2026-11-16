"use client";

import { RowList } from "@manovaspace/ui";
import type { ReceiptListQuery } from "../../lib/data/receipts";
import { useI18n } from "../../lib/i18n";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type ListStatus,
} from "../../lib/list";
import { queryViewState } from "../../lib/query-state";
import type { Receipt } from "../../lib/store";
import { InlineLoadError } from "../InlineLoadError";
import { MobileRowsSkeleton, TableRowsSkeleton } from "../loading/Skeletons";
import { ReceiptRow } from "./ReceiptRow";

/** Scroll-to-load receipt list: rows accumulate as the next pages arrive. */
export function ReceiptDirectory({
  query,
  receipts,
  list,
  labels,
  emptyState,
  selectedReceiptId,
  onOpen,
}: {
  query: ReceiptListQuery;
  receipts: Receipt[];
  list: {
    total: number;
    status: ListStatus;
    hasMore: boolean;
    loadMore: () => void;
    refetch: () => void;
  };
  labels: ListLabels;
  emptyState: ListEmptyState;
  selectedReceiptId: string | null;
  onOpen: (receipt: Receipt) => void;
}) {
  const { t } = useI18n();
  const listStatus = list.status;
  const listView = queryViewState({
    isError: listStatus === "error",
    isPending: listStatus === "loading",
    isEmpty: list.total === 0 && receipts.length === 0,
  });
  const initialLoading = listView === "loading" && receipts.length === 0;

  return (
    <>
      {initialLoading ? (
        <div className="overflow-hidden rounded-xl border border-border bg-card max-md:border-0 max-md:rounded-none">
          <div className="hidden md:block">
            <table role="presentation" className="w-full">
              <tbody>
                <TableRowsSkeleton
                  widths={[
                    "w-10",
                    "w-3/5",
                    "w-20",
                    "w-24",
                    "w-20",
                    "w-28",
                    "w-6",
                  ]}
                />
              </tbody>
            </table>
          </div>
          <div className="md:hidden">
            <MobileRowsSkeleton />
          </div>
        </div>
      ) : null}

      <ListResults
        mode="load-more"
        storageKey="receipts"
        query={query}
        total={list.total}
        status={listStatus}
        items={receipts}
        onPageChange={() => undefined}
        onSizeChange={() => undefined}
        onLoadMore={list.loadMore}
        hasMore={list.hasMore}
        renderItems={(items) => (
          <RowList variant="flush">
            {items.map((receipt) => (
              <ReceiptRow
                key={receipt.id}
                receipt={receipt}
                selected={selectedReceiptId === receipt.id}
                onOpen={onOpen}
              />
            ))}
          </RowList>
        )}
        emptyState={emptyState}
        errorState={
          <InlineLoadError
            message={t("receiptsLoadFailed")}
            onRetry={list.refetch}
          />
        }
        labels={labels}
      />
    </>
  );
}
