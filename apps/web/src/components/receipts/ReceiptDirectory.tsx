"use client";

import { RowList } from "@manovaspace/ui";
import type { ReceiptListQuery } from "../../lib/data/receipts";
import { useI18n } from "../../lib/i18n";
import {
  type ListEmptyState,
  type ListLabels,
  ListResults,
  type ListStatus,
  type PageSize,
} from "../../lib/list";
import { queryViewState } from "../../lib/query-state";
import type { Receipt } from "../../lib/store";
import { InlineLoadError } from "../InlineLoadError";
import { MobileRowsSkeleton, TableRowsSkeleton } from "../loading/Skeletons";
import { ReceiptListHeader } from "./ReceiptListHeader";
import { ReceiptRow } from "./ReceiptRow";

export function ReceiptDirectory({
  query,
  receipts,
  list,
  labels,
  emptyState,
  canRecord,
  selectedReceiptId,
  onOpen,
  onQuickPayment,
  onPageChange,
  onSizeChange,
}: {
  query: ReceiptListQuery;
  receipts: Receipt[];
  list: {
    total: number;
    status: ListStatus;
    refetch: () => void;
  };
  labels: ListLabels;
  emptyState: ListEmptyState;
  canRecord: boolean;
  selectedReceiptId: string | null;
  onOpen: (receipt: Receipt) => void;
  onQuickPayment: (receipt: Receipt) => void;
  onPageChange: (page: number) => void;
  onSizeChange: (size: PageSize) => void;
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

      {receipts.length > 0 ? <ReceiptListHeader /> : null}

      <ListResults
        mode="pages"
        compactPager
        storageKey="receipts"
        pageSize={query.size}
        query={query}
        total={list.total}
        status={listStatus}
        items={receipts}
        onPageChange={onPageChange}
        onSizeChange={onSizeChange}
        onLoadMore={() => undefined}
        hasMore={false}
        renderItems={(items) => (
          <RowList variant="flush" className="[--page-gutter:0px]">
            {items.map((receipt) => (
              <ReceiptRow
                key={receipt.id}
                receipt={receipt}
                selected={selectedReceiptId === receipt.id}
                canRecord={canRecord}
                onOpen={onOpen}
                onQuickPayment={onQuickPayment}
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
