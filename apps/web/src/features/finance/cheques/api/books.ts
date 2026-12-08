"use client";

import type {
  ChequeBookCloseInput,
  ChequeBookCreate,
  ChequeBookStatus,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../../shared/api";
import { queryRoots } from "../../../../shared/query-keys";
import { chequeKeys } from "./keys";

export const CHEQUE_BOOK_PAGE_SIZE = 30;

export function useChequeBooks(
  filters: { moneyAccountId?: string; status?: ChequeBookStatus | "" },
  enabled = true,
) {
  const query = useInfiniteQuery({
    queryKey: chequeKeys.booksList(filters),
    enabled,
    queryFn: ({ pageParam }) =>
      opsApi.listChequeBooks({
        page: pageParam,
        page_size: CHEQUE_BOOK_PAGE_SIZE,
        money_account_id: filters.moneyAccountId || undefined,
        status: (filters.status || undefined) as ChequeBookStatus | undefined,
      }),
    initialPageParam: 1,
    getNextPageParam: (last) =>
      last.page * last.page_size < last.total ? last.page + 1 : undefined,
  });
  const pages = query.data?.pages;
  const items = pages?.flatMap((p) => p.items) ?? [];
  return {
    items,
    total: pages?.at(-1)?.total ?? 0,
    query,
    hasMore: query.hasNextPage,
    loadMore: () => {
      if (query.hasNextPage && !query.isFetchingNextPage) {
        void query.fetchNextPage();
      }
    },
  };
}

export function useChequeBookDetail(id: string | null) {
  return useQuery({
    queryKey: chequeKeys.bookDetail(id ?? ""),
    queryFn: () => opsApi.getChequeBook(id ?? ""),
    enabled: Boolean(id),
  });
}

export function useCreateChequeBook() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: ChequeBookCreate) => opsApi.createChequeBook(input),
    onSuccess: () => client.invalidateQueries({ queryKey: queryRoots.cheques }),
  });
}

export function useFinishChequeBook(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body?: ChequeBookCloseInput) =>
      opsApi.finishChequeBook(id, body),
    onSuccess: () => client.invalidateQueries({ queryKey: queryRoots.cheques }),
  });
}

export function useCancelChequeBook(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body?: ChequeBookCloseInput) =>
      opsApi.cancelChequeBook(id, body),
    onSuccess: () => client.invalidateQueries({ queryKey: queryRoots.cheques }),
  });
}
