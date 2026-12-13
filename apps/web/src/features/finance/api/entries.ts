"use client";

import type { EntryCreateWithLines } from "@falak/core";
import type {
  EntryCreate,
  EntryCreateMultipartInput,
  EntryUpdate,
  ExpenseRevision,
  ExpenseRevisionPage,
  ListUnbilledReceiptsData,
  ManualValuationOverrideRequest,
  ReceiptLinkList,
  ReceiveAllocationWritable,
  TransferCreate,
  UnbilledReceiptList,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { asExpenseId, type ExpenseId } from "../../../lib/list";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { EXPENSE_REVISION_PAGE_SIZE } from "../model/expense-list";
import { entryToUi } from "../model/mappers";
import { invalidateExpenseRecord } from "./expenses";
import { expenseKeys } from "./keys";

/** Creates a posted M1 entry (`in` or `out`), with optional multipart file upload. */
export function useCreateEntry() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (
      body: EntryCreate | EntryCreateWithLines | EntryCreateMultipartInput,
    ) => opsApi.createEntry(body).then(entryToUi),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
      void client.invalidateQueries({ queryKey: queryRoots.inventory });
    },
  });
}

/** Records a transfer between two distinct active money accounts. */
export function useCreateTransfer() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: TransferCreate) =>
      opsApi.createTransfer(body).then(entryToUi),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
      void client.invalidateQueries({ queryKey: queryRoots.moneyAccounts });
    },
  });
}

/** Edits an M1 entry (`in`, `out`, or `transfer`) under optimistic concurrency. */
export function useUpdateEntry() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: EntryUpdate }) =>
      opsApi.updateEntry(id, body).then(entryToUi),
    onSuccess: (_entry, { id }) => invalidateExpenseRecord(client, id),
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

/** Voids a posted M1 entry (`in`, `out`, or `transfer`). */
export function useVoidEntry() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      expectedVersion,
      reason,
    }: {
      id: string;
      expectedVersion: number;
      reason: string;
    }) =>
      opsApi
        .voidEntry(id, { expected_version: expectedVersion, reason })
        .then(entryToUi),
    onSuccess: (_entry, { id }) => {
      invalidateExpenseRecord(client, id);
      void client.invalidateQueries({ queryKey: queryRoots.moneyAccounts });
      void client.invalidateQueries({
        queryKey: expenseKeys.receiptLinksOf(id),
      });
      void client.invalidateQueries({
        queryKey: expenseKeys.unbilledReceiptsRoot,
      });
      void client.invalidateQueries({ queryKey: queryRoots.inventory });
    },
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

/** Overrides an entry's valuation rate for one reference unit (`USD` / `GOLD_18K_GRAM`). */
export function useOverrideEntryValuation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      entryId,
      unit,
      body,
    }: {
      entryId: string;
      unit: string;
      body: ManualValuationOverrideRequest;
    }) => opsApi.overrideEntryValuation(entryId, unit, body),
    onSuccess: (_val, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
}

/** Restores an entry to an earlier revision; the restore appends a new revision. */
export function useRestoreExpenseRevision() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      id,
      revision,
      expectedVersion,
    }: {
      id: string;
      revision: number;
      expectedVersion: number;
    }) =>
      opsApi.restoreEntryRevision(id, revision, {
        expected_version: expectedVersion,
      }),
    onSuccess: (_entry, { id }) => {
      invalidateExpenseRecord(client, id);
      void client.invalidateQueries({ queryKey: queryRoots.moneyAccounts });
      void client.invalidateQueries({
        queryKey: expenseKeys.receiptLinksOf(id),
      });
      void client.invalidateQueries({
        queryKey: expenseKeys.unbilledReceiptsRoot,
      });
      void client.invalidateQueries({ queryKey: queryRoots.inventory });
    },
    onError: (_error, { id }) => invalidateExpenseRecord(client, id),
  });
}

/**
 * Newest-first revision history, loaded page by page. Only the summaries come
 * back; `useExpenseRevision` reads one revision's snapshot.
 */
export function useExpenseRevisions(id: ExpenseId | undefined, enabled = true) {
  return useInfiniteQuery({
    queryKey: expenseKeys.revisions(id ?? asExpenseId("")),
    queryFn: ({ pageParam }) => {
      if (!id) throw new Error("useExpenseRevisions requires a expense id");
      return opsApi.listEntryRevisions(id, {
        page: pageParam,
        page_size: EXPENSE_REVISION_PAGE_SIZE,
      });
    },
    initialPageParam: 1,
    getNextPageParam: (last: ExpenseRevisionPage) =>
      last.page * last.page_size < last.total ? last.page + 1 : undefined,
    enabled: Boolean(id) && enabled,
  });
}

/** One revision with its details and snapshot. */
export function useExpenseRevision(
  id: ExpenseId | undefined,
  revision: number,
  enabled = true,
) {
  return useQuery<ExpenseRevision>({
    queryKey: expenseKeys.revision(id ?? asExpenseId(""), revision),
    queryFn: () => {
      if (!id) throw new Error("useExpenseRevision requires a expense id");
      return opsApi.getEntryRevision(id, revision);
    },
    enabled: Boolean(id) && enabled,
  });
}

/** Replaces failed receive allocations on one bill line (`PUT /entries/:id/lines/:lineId/receive-allocations`). */
export function useCorrectReceiveAllocations() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      entryId,
      lineId,
      allocations,
    }: {
      entryId: string;
      lineId: string;
      allocations: ReceiveAllocationWritable[];
    }) =>
      opsApi
        .correctReceiveAllocations(entryId, lineId, { allocations })
        .then(entryToUi),
    onSuccess: (_entry, { entryId }) => {
      invalidateExpenseRecord(client, entryId);
      void client.invalidateQueries({ queryKey: queryRoots.inventory });
    },
    onError: (_error, { entryId }) => invalidateExpenseRecord(client, entryId),
  });
}

/** Lists active receipt links on one bill line (`GET /entries/:id/lines/:lineId/receipt-links`). */
export function useReceiptLinks(
  entryId: string | undefined,
  lineId: string | undefined,
  enabled = true,
) {
  return useQuery<ReceiptLinkList>({
    queryKey: expenseKeys.receiptLinks(entryId ?? "", lineId ?? ""),
    queryFn: () => {
      if (!entryId || !lineId) {
        throw new Error("useReceiptLinks requires entryId and lineId");
      }
      return opsApi.listReceiptLinks(entryId, lineId);
    },
    enabled: Boolean(entryId && lineId) && enabled,
  });
}

/** Lists unbilled inventory receipts (`GET /unbilled-receipts`, requires `finance.entries.read`). */
export function useUnbilledReceipts(
  query?: ListUnbilledReceiptsData["query"],
  enabled = true,
) {
  return useQuery<UnbilledReceiptList>({
    queryKey: expenseKeys.unbilledReceipts(query),
    queryFn: () => opsApi.listUnbilledReceipts(query),
    enabled,
  });
}

/** Links 1–50 unbilled receipts to one bill line (`POST /entries/:id/lines/:lineId/receipt-links`). */
export function useLinkReceipts() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      entryId,
      lineId,
      batchIds,
    }: {
      entryId: string;
      lineId: string;
      batchIds: string[];
    }) => opsApi.linkReceipts(entryId, lineId, { batch_ids: batchIds }),
    onSuccess: (data, { entryId, lineId }) => {
      client.setQueryData(expenseKeys.receiptLinks(entryId, lineId), data);
      void client.invalidateQueries({
        queryKey: expenseKeys.unbilledReceiptsRoot,
      });
      invalidateExpenseRecord(client, entryId);
    },
  });
}

/** Releases one active receipt link from a bill line (`DELETE /entries/:id/lines/:lineId/receipt-links/:batchId`). */
export function useUnlinkReceipt() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      entryId,
      lineId,
      batchId,
    }: {
      entryId: string;
      lineId: string;
      batchId: string;
    }) => opsApi.unlinkReceipt(entryId, lineId, batchId),
    onSuccess: (data, { entryId, lineId }) => {
      client.setQueryData(expenseKeys.receiptLinks(entryId, lineId), data);
      void client.invalidateQueries({
        queryKey: expenseKeys.unbilledReceiptsRoot,
      });
      invalidateExpenseRecord(client, entryId);
    },
  });
}
