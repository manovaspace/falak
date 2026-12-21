"use client";

import type { DayClose } from "@falak/core/api/generated";
import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import type { DayCloseDraft } from "../model/day-close-draft";
import {
  toCloseInput,
  toCreateInput,
  toUpdateInput,
} from "../model/day-close-draft";
import { salesKeys } from "./keys";

export type DayCloseListFilters = {
  siteId: string;
  from: string;
  to: string;
  status: "" | "open" | "closed";
  search: string;
};

/** Day closes of the caller's scope, 25 at a time (sales.day_close.read). */
export function useDayCloseList(filters: DayCloseListFilters) {
  return useInfiniteQuery({
    queryKey: salesKeys.dayCloseList(filters),
    queryFn: ({ pageParam }) =>
      opsApi.listDayCloses({
        page: pageParam,
        pageSize: 25,
        siteId: filters.siteId || undefined,
        from: filters.from || undefined,
        to: filters.to || undefined,
        status: filters.status || undefined,
        search: filters.search.trim() || undefined,
      }),
    initialPageParam: 1,
    getNextPageParam: (last) =>
      last.page * last.page_size < last.total ? last.page + 1 : undefined,
    placeholderData: keepPreviousData,
  });
}

export function useDayClose(id: string | null) {
  return useQuery({
    queryKey: salesKeys.dayClose(id ?? ""),
    queryFn: () => opsApi.getDayClose(id ?? ""),
    enabled: id !== null,
  });
}

export function useDayCloseRevisions(id: string | null, enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.revisions(id ?? ""),
    queryFn: () => opsApi.listDayCloseRevisions(id ?? ""),
    enabled: enabled && id !== null,
  });
}

export function useSalesChannels(enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.channels(),
    queryFn: () => opsApi.listSalesChannels(false),
    enabled,
  });
}

export function useSalesPaymentMethods(enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.paymentMethods(),
    queryFn: () => opsApi.listSalesPaymentMethods(),
    enabled,
  });
}

export function useSiteMappings(siteId: string, enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.mappings(siteId),
    queryFn: () => opsApi.listSitePaymentMethodAccounts(siteId),
    enabled: enabled && siteId !== "",
  });
}

/** Sites with their business-day cut-off, for the site picker and the cut-off hint. */
export function useSalesSites(enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.sites(),
    queryFn: () => opsApi.listSites(true),
    enabled,
  });
}

/** Unclosed previous-day counts and each site's current business date. */
export function useDayCloseSummary(enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.summary(),
    queryFn: () => opsApi.getDayCloseSummary(),
    enabled,
  });
}

/** Writes a day close: a create for a new one, an update guarded by its version otherwise. */
export function useSaveDayClose() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: {
      id: string | null;
      version: number;
      draft: DayCloseDraft;
    }): Promise<DayClose> => {
      if (input.id === null) {
        return opsApi.createDayClose(toCreateInput(input.draft));
      }
      return opsApi.updateDayClose(
        input.id,
        toUpdateInput(input.draft, input.version),
      );
    },
    onSuccess: (saved) => {
      client.setQueryData(salesKeys.dayClose(saved.id), saved);
      void client.invalidateQueries({ queryKey: salesKeys.dayCloseLists() });
    },
  });
}

/**
 * Saves the open day close, then closes it with the version that save
 * returned. The close body carries no lines, so this order keeps them posted.
 * If the create succeeds and the close is refused, `onSaved` receives the
 * saved record so the sheet does not stay stuck in "new" mode.
 */
export function useFinalizeDayClose() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: {
      id: string | null;
      version: number;
      draft: DayCloseDraft;
      differenceNote: string;
      onSaved?: (saved: DayClose) => void;
    }): Promise<DayClose> => {
      const saved =
        input.id === null
          ? await opsApi.createDayClose(toCreateInput(input.draft))
          : await opsApi.updateDayClose(
              input.id,
              toUpdateInput(input.draft, input.version),
            );
      client.setQueryData(salesKeys.dayClose(saved.id), saved);
      void client.invalidateQueries({ queryKey: salesKeys.dayCloseLists() });
      input.onSaved?.(saved);
      return opsApi.closeDayClose(
        saved.id,
        toCloseInput(input.draft, saved.version, input.differenceNote),
      );
    },
    onSuccess: (closed) => {
      client.setQueryData(salesKeys.dayClose(closed.id), closed);
      void client.invalidateQueries({ queryKey: salesKeys.dayCloseLists() });
      void client.invalidateQueries({
        queryKey: salesKeys.revisions(closed.id),
      });
    },
  });
}

/** Reopens a closed day close with its reason (sales.day_close.reopen). */
export function useReopenDayClose() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: { id: string; version: number; reason: string }) =>
      opsApi.reopenDayClose(input.id, {
        reason: input.reason,
        expected_version: input.version,
      }),
    onSuccess: (reopened) => {
      client.setQueryData(salesKeys.dayClose(reopened.id), reopened);
      void client.invalidateQueries({ queryKey: salesKeys.dayCloseLists() });
      void client.invalidateQueries({
        queryKey: salesKeys.revisions(reopened.id),
      });
    },
  });
}
