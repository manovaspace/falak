"use client";

import type {
  GuaranteeCreate,
  GuaranteeTransitionInput,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../../../shared/api";
import { queryRoots } from "../../../../../shared/query-keys";
import { moneyAccountKeys } from "../../../api/keys";
import { type GuaranteeFilters, guaranteeKeys } from "./keys";

const PAGE_SIZE = 30;

export function useGuarantees(filters: GuaranteeFilters, enabled = true) {
  const query = useInfiniteQuery({
    queryKey: guaranteeKeys.list(filters),
    enabled,
    queryFn: ({ pageParam }) =>
      opsApi.listGuarantees({
        page: pageParam,
        page_size: PAGE_SIZE,
        ...(filters.reason ? { reason: filters.reason } : {}),
        ...(filters.status ? { status: filters.status } : {}),
        ...(filters.overdue ? { overdue: true } : {}),
        ...(filters.partyId ? { party_id: filters.partyId } : {}),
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

export function useGuaranteeDetail(id: string | null) {
  return useQuery({
    queryKey: guaranteeKeys.detail(id ?? ""),
    queryFn: () => opsApi.getGuarantee(id ?? ""),
    enabled: Boolean(id),
  });
}

export function useCreateGuarantee() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: GuaranteeCreate) => opsApi.createGuarantee(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.guarantees });
    },
  });
}

/** Transition request extended with enforce-only fields already supported by the API (#1239). */
export type GuaranteeTransitionRequest = GuaranteeTransitionInput & {
  money_account_id?: string | null;
  category_id?: string | null;
};

export function useTransitionGuarantee(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: GuaranteeTransitionRequest) =>
      opsApi.transitionGuarantee(id, body as GuaranteeTransitionInput),
    onSuccess: (_data, vars) => {
      void client.invalidateQueries({ queryKey: queryRoots.guarantees });
      if (vars.kind === "enforce") {
        void client.invalidateQueries({ queryKey: queryRoots.transactions });
        void client.invalidateQueries({ queryKey: queryRoots.financePayments });
        void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      }
    },
  });
}
