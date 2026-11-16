"use client";

import type {
  ListReceiptsData,
  ReceiptPage,
  ReceiptRevision,
  ReceiptRevisionPage,
  ReceiptUpdateInput,
} from "@falak/core/api/generated";
import {
  keepPreviousData,
  type QueryClient,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { opsApi } from "../api";
import { usePermissions } from "../auth";
import {
  asReceiptId,
  DEFAULT_PAGE_SIZE,
  type ListQuery,
  type ListStatus,
  type PageSize,
  type ReceiptId,
} from "../list";
import type {
  PaymentMethod,
  Receipt,
  ReceiptDraft,
  ReceiptPayment,
} from "../store";
import { paymentToUi, receiptDraftToBody, receiptToUi } from "./mappers";

/** Wait for a pause in typing before asking the server for a new page. */
export const RECEIPT_SEARCH_DEBOUNCE_MS = 250;

/**
 * Server parameters for one receipt page, taken from the generated client so
 * the web cannot drift from the OpenAPI contract.
 */
export type ReceiptListRequest = NonNullable<ListReceiptsData["query"]>;

/** Sort values the generated contract accepts. */
export type ReceiptSortKey = NonNullable<ReceiptListRequest["sort"]>;

/** Status values the generated contract accepts; "all" is a UI-only value. */
export type ReceiptStatusParam = NonNullable<ReceiptListRequest["status"]>;
export type ReceiptStatusFilter = ReceiptStatusParam | "all";

/** Runtime mirror of the sort union for URL values. */
export const RECEIPT_SORT_KEYS = [
  "newest",
  "oldest",
  "amount_desc",
  "amount_asc",
  "remaining_desc",
  "due_asc",
] as const satisfies readonly ReceiptSortKey[];

/** Runtime mirror of the status union for URL values. */
export const RECEIPT_STATUS_KEYS = [
  "unpaid",
  "partial",
  "paid",
  "overdue",
] as const satisfies readonly ReceiptStatusParam[];

const sortKeys: readonly string[] = RECEIPT_SORT_KEYS;
const statusKeys: readonly string[] = RECEIPT_STATUS_KEYS;

/**
 * Read model handed to `ListResults`; filters are URL-safe strings. Page and
 * size are not part of the URL or the state: the list is one infinite query,
 * so they are fixed here only to satisfy the shared `ListQuery` shape.
 */
export type ReceiptListQuery = ListQuery<ReceiptSortKey>;

/** Rows per server request; the list loads the next one on scroll. */
export const RECEIPT_LIST_PAGE_SIZE: PageSize = DEFAULT_PAGE_SIZE;

/** Server filter parameters: everything except the page envelope. */
export type ReceiptFilterParams = Omit<
  ReceiptListRequest,
  "page" | "page_size"
>;

const STATUS_FILTER = "status";
const CATEGORY_FILTER = "category";

function filterValue(
  query: Pick<ReceiptListQuery, "filters">,
  key: string,
): string | undefined {
  const value = query.filters[key];
  return typeof value === "string" && value.trim() ? value.trim() : undefined;
}

export function toReceiptSortKey(value: unknown): ReceiptSortKey {
  return typeof value === "string" && sortKeys.includes(value)
    ? (value as ReceiptSortKey)
    : "newest";
}

export function toReceiptStatusFilter(value: unknown): ReceiptStatusFilter {
  return typeof value === "string" && statusKeys.includes(value)
    ? (value as ReceiptStatusFilter)
    : "all";
}

/** Status chip value from the shared query filters. */
export function receiptStatusOf(
  query: Pick<ReceiptListQuery, "filters">,
): ReceiptStatusFilter {
  return toReceiptStatusFilter(filterValue(query, STATUS_FILTER));
}

/** Optional category filter from the shared query filters. */
export function receiptCategoryOf(
  query: Pick<ReceiptListQuery, "filters">,
): string | undefined {
  return filterValue(query, CATEGORY_FILTER);
}

/**
 * Translate the list query into the server's filter and sort parameters. Blank
 * search text and "all" filters are omitted; trimming happens once here.
 */
export function receiptFilterParams(
  query: Pick<ReceiptListQuery, "q" | "filters" | "sort">,
): ReceiptFilterParams {
  const params: ReceiptFilterParams = { sort: query.sort };
  const q = query.q.trim();
  if (q) params.q = q;
  const status = receiptStatusOf(query);
  if (status !== "all") params.status = status;
  const categoryId = receiptCategoryOf(query);
  if (categoryId) params.category_id = categoryId;
  return params;
}

/** Full server parameters for one page of the list query. */
export function receiptListParams(query: ReceiptListQuery): ReceiptListRequest {
  return {
    page: query.page,
    page_size: query.size,
    ...receiptFilterParams(query),
  };
}

/**
 * Read the list state from a URL search string. Only search, filters and sort
 * are read; `page` and `size` from older links are ignored.
 */
export function receiptListQueryFromSearch(search: string): ReceiptListQuery {
  const params = new URLSearchParams(search);
  const filters: Record<string, string> = {};
  const status = toReceiptStatusFilter(params.get(STATUS_FILTER));
  if (status !== "all") filters[STATUS_FILTER] = status;
  const category = params.get(CATEGORY_FILTER)?.trim();
  if (category) filters[CATEGORY_FILTER] = category;
  return {
    page: 1,
    size: RECEIPT_LIST_PAGE_SIZE,
    q: params.get("q") ?? "",
    filters,
    sort: toReceiptSortKey(params.get("sort")),
  };
}

/**
 * Canonical receipt URL: search, filter and sort only. Defaults are omitted, so
 * a fresh list has no query string.
 */
export function receiptListSearch(query: ReceiptListQuery): URLSearchParams {
  const params = new URLSearchParams();
  const q = query.q.trim();
  if (q) params.set("q", q);
  const status = receiptStatusOf(query);
  if (status !== "all") params.set(STATUS_FILTER, status);
  const categoryId = receiptCategoryOf(query);
  if (categoryId) params.set(CATEGORY_FILTER, categoryId);
  params.set("sort", query.sort);
  return params;
}

/** One server page in the UI shape. The total is the server's, never a guess. */
export function receiptsPageToResult(page: ReceiptPage): {
  items: Receipt[];
  total: number;
} {
  return {
    items: page.items.map(receiptToUi),
    total: page.total,
  };
}

/** Keep `list` as the prefix so `["receipts","list"]` invalidations refresh it. */
export const receiptKeys = {
  all: ["receipts"] as const,
  list: ["receipts", "list"] as const,
  listInfinite: (filters: ReceiptFilterParams) =>
    ["receipts", "list", "infinite", filters] as const,
  detail: (id: ReceiptId) => ["receipts", "detail", id] as const,
  file: (id: string) => ["receipts", "file", id] as const,
  /** Paged revision list of one receipt. */
  revisions: (id: ReceiptId) => ["receipts", "revisions", id] as const,
  /** One revision with its snapshot. */
  revision: (id: ReceiptId, revision: number) =>
    ["receipts", "revision", id, revision] as const,
};

/** Revisions per history page. */
export const RECEIPT_REVISION_PAGE_SIZE = 20;

/**
 * Refreshes everything that shows one receipt: the list, its detail with the
 * ledger, and its history. Every write that changes the receipt calls this.
 */
function invalidateReceiptRecord(client: QueryClient, receiptId: string) {
  const id = asReceiptId(receiptId);
  void client.invalidateQueries({ queryKey: receiptKeys.list });
  void client.invalidateQueries({ queryKey: receiptKeys.detail(id) });
  void client.invalidateQueries({ queryKey: receiptKeys.revisions(id) });
  void client.invalidateQueries({ queryKey: ["receipts", "revision", id] });
}

export type ReceiptsStatus = "disabled" | "loading" | "ready" | "error";

/** Next server page while the loaded rows are fewer than the server total. */
export function nextReceiptPage(last: ReceiptPage): number | undefined {
  return last.page * last.page_size < last.total ? last.page + 1 : undefined;
}

/** Flatten loaded pages into UI rows; a row shifted across a page edge is kept once. */
export function receiptRowsFromPages(
  pages: readonly ReceiptPage[] | undefined,
): Receipt[] {
  const seen = new Set<string>();
  const rows: Receipt[] = [];
  for (const page of pages ?? []) {
    for (const receipt of receiptsPageToResult(page).items) {
      if (seen.has(receipt.id)) continue;
      seen.add(receipt.id);
      rows.push(receipt);
    }
  }
  return rows;
}

/**
 * Receipts loaded page by page for scroll-to-load. The query key holds search,
 * filters and sort, never the page. Previous rows stay mounted while a new
 * filter loads, so the list never flashes empty between requests.
 */
export function useReceiptsInfiniteList(
  query: ReceiptListQuery,
  enabled = true,
): {
  items: Receipt[];
  total: number;
  status: ListStatus;
  isFetching: boolean;
  isFetchingNextPage: boolean;
  hasMore: boolean;
  loadMore: () => void;
  refetch: () => void;
} {
  const filters = receiptFilterParams(query);
  const result = useInfiniteQuery({
    queryKey: receiptKeys.listInfinite(filters),
    queryFn: ({ pageParam }) =>
      opsApi.listReceipts({
        ...filters,
        page: pageParam,
        page_size: RECEIPT_LIST_PAGE_SIZE,
      }),
    initialPageParam: 1,
    getNextPageParam: nextReceiptPage,
    placeholderData: keepPreviousData,
    enabled,
  });
  const pages = result.data?.pages;
  const items = useMemo(() => receiptRowsFromPages(pages), [pages]);
  const total = pages?.at(-1)?.total ?? 0;
  // Placeholder pages belong to the previous filter: never page past them.
  const settled = !result.isPlaceholderData;
  const status: ListStatus = result.isError
    ? "error"
    : result.isFetching || !result.data
      ? "loading"
      : "ready";
  return {
    items,
    total,
    status,
    isFetching: result.isFetching,
    isFetchingNextPage: result.isFetchingNextPage,
    hasMore: settled && result.hasNextPage,
    loadMore: () => {
      if (settled && result.hasNextPage && !result.isFetchingNextPage) {
        void result.fetchNextPage();
      }
    },
    refetch: () => void result.refetch(),
  };
}

/**
 * One receipt with its payment ledger. List rows omit the ledger, so the
 * timeline reads from here; roles without `receipts.read` never fire it.
 */
export function useReceiptDetail(id: ReceiptId | undefined, enabled = true) {
  const permissions = usePermissions();
  const allowed = Boolean(id) && enabled && permissions.has("receipts.read");
  const query = useQuery({
    queryKey: receiptKeys.detail(id ?? asReceiptId("")),
    queryFn: async () => {
      if (!id) throw new Error("useReceiptDetail requires a receipt id");
      return receiptToUi(await opsApi.getReceipt(id));
    },
    enabled: allowed,
  });
  const status: ReceiptsStatus = !allowed
    ? "disabled"
    : query.isError
      ? "error"
      : query.isSuccess
        ? "ready"
        : "loading";
  return { receipt: query.data, status, refetch: query.refetch };
}

/** One ledger entry to record; the key makes retries idempotent server-side. */
export type PaymentInput = {
  /** Positive Toman amount. */
  amount: number;
  paidAt: string;
  method: PaymentMethod;
  reference?: string;
  note?: string;
  idempotencyKey: string;
};

export function useReceiptActions() {
  const client = useQueryClient();
  // Payment writes refresh the list, this receipt and its history, not the image blob.
  const invalidateLedger = (receiptId: string) =>
    invalidateReceiptRecord(client, receiptId);
  const create = useMutation({
    mutationFn: (draft: ReceiptDraft) =>
      opsApi.createReceipt(receiptDraftToBody(draft)),
    onSuccess: () => client.invalidateQueries({ queryKey: receiptKeys.all }),
  });
  const record = useMutation({
    mutationFn: ({
      receiptId,
      input,
    }: {
      receiptId: string;
      input: PaymentInput;
    }) =>
      opsApi.recordReceiptPayment(receiptId, {
        amount: String(input.amount),
        method: input.method,
        paid_at: input.paidAt,
        ...(input.reference ? { reference: input.reference } : {}),
        ...(input.note ? { note: input.note } : {}),
        idempotency_key: input.idempotencyKey,
      }),
    onSuccess: (_payment, { receiptId }) => invalidateLedger(receiptId),
    // A 409 means the receipt moved on; refresh the ledger and the remaining
    // amount so the retry is based on the current balance.
    onError: (_error, { receiptId }) => invalidateLedger(receiptId),
  });
  const voidPaymentMutation = useMutation({
    mutationFn: ({
      receiptId,
      paymentId,
      reason,
    }: {
      receiptId: string;
      paymentId: string;
      reason: string;
    }) => opsApi.voidReceiptPayment(receiptId, paymentId, { reason }),
    onSuccess: (_payment, { receiptId }) => invalidateLedger(receiptId),
    onError: (_error, { receiptId }) => invalidateLedger(receiptId),
  });
  return {
    createReceipt: (draft: ReceiptDraft) =>
      create.mutateAsync(draft).then(receiptToUi),
    recordPayment: (
      receiptId: string,
      input: PaymentInput,
    ): Promise<ReceiptPayment> =>
      record.mutateAsync({ receiptId, input }).then(paymentToUi),
    voidPayment: (
      receiptId: string,
      paymentId: string,
      reason: string,
    ): Promise<void> =>
      voidPaymentMutation
        .mutateAsync({ receiptId, paymentId, reason })
        .then(() => undefined),
  };
}

/**
 * Edits receipt fields. The body names only the changed fields and the version
 * the edit started from; a stale version is refused with 409
 * `receipt_version_conflict`, and the receipt is refetched either way.
 */
export function useUpdateReceipt() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: ReceiptUpdateInput }) =>
      opsApi.updateReceipt(id, body),
    onSuccess: (_receipt, { id }) => invalidateReceiptRecord(client, id),
    onError: (_error, { id }) => invalidateReceiptRecord(client, id),
  });
}

/** Restores a receipt to an earlier revision; the restore appends a new revision. */
export function useRestoreReceiptRevision() {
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
      opsApi.restoreReceiptRevision(id, revision, {
        expected_version: expectedVersion,
      }),
    onSuccess: (_receipt, { id }) => invalidateReceiptRecord(client, id),
    onError: (_error, { id }) => invalidateReceiptRecord(client, id),
  });
}

/**
 * Newest-first revision history, loaded page by page. Only the summaries come
 * back; `useReceiptRevision` reads one revision's snapshot.
 */
export function useReceiptRevisions(id: ReceiptId | undefined, enabled = true) {
  return useInfiniteQuery({
    queryKey: receiptKeys.revisions(id ?? asReceiptId("")),
    queryFn: ({ pageParam }) => {
      if (!id) throw new Error("useReceiptRevisions requires a receipt id");
      return opsApi.listReceiptRevisions(id, {
        page: pageParam,
        page_size: RECEIPT_REVISION_PAGE_SIZE,
      });
    },
    initialPageParam: 1,
    getNextPageParam: (last: ReceiptRevisionPage) =>
      last.page * last.page_size < last.total ? last.page + 1 : undefined,
    enabled: Boolean(id) && enabled,
  });
}

/** One revision with its details and snapshot. */
export function useReceiptRevision(
  id: ReceiptId | undefined,
  revision: number,
  enabled = true,
) {
  return useQuery<ReceiptRevision>({
    queryKey: receiptKeys.revision(id ?? asReceiptId(""), revision),
    queryFn: () => {
      if (!id) throw new Error("useReceiptRevision requires a receipt id");
      return opsApi.getReceiptRevision(id, revision);
    },
    enabled: Boolean(id) && enabled,
  });
}

/** Object URL for a stored receipt file, fetched with the bearer token and cached. */
export function useReceiptFile(id: string, enabled = true) {
  const query = useQuery({
    queryKey: receiptKeys.file(id),
    queryFn: () => opsApi.downloadReceiptFile(id),
    staleTime: Number.POSITIVE_INFINITY,
    enabled,
  });
  const [url, setUrl] = useState<string>();
  useEffect(() => {
    if (!query.data) {
      setUrl(undefined);
      return;
    }
    const objectUrl = URL.createObjectURL(query.data);
    setUrl(objectUrl);
    return () => URL.revokeObjectURL(objectUrl);
  }, [query.data]);
  const retry = () => {
    void query.refetch();
  };
  return { url, loading: query.isLoading, failed: query.isError, retry };
}
