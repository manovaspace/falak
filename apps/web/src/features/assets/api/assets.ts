"use client";

import type {
  AssetClassInput,
  AssetCreateInput,
  AssetStatusInput,
  CompleteAssetDraftInput,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { ASSET_PAGE_SIZE } from "../model/assets";
import type { AssetClassPatchPayload, AssetPatchPayload } from "../model/patch";
import { type AssetListKeyFilters, assetKeys } from "./keys";

export function useAssetsList(filters: AssetListKeyFilters, enabled = true) {
  const query = useInfiniteQuery({
    queryKey: assetKeys.list(filters),
    enabled,
    queryFn: ({ pageParam }) =>
      opsApi.listAssets({
        page: pageParam,
        page_size: ASSET_PAGE_SIZE,
        ...(filters.siteId ? { site_id: filters.siteId } : {}),
        ...(filters.classId ? { class_id: filters.classId } : {}),
        ...(filters.status
          ? {
              status: filters.status as NonNullable<
                Parameters<typeof opsApi.listAssets>[0]
              >["status"],
            }
          : {}),
      }),
    initialPageParam: 1,
    getNextPageParam: (last) =>
      last.page * last.page_size < last.total ? last.page + 1 : undefined,
  });
  const pages = query.data?.pages;
  const items = pages?.flatMap((page) => page.items) ?? [];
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

export function useAsset(id: string | null, enabled = true) {
  return useQuery({
    queryKey: assetKeys.detail(id ?? ""),
    queryFn: () => opsApi.getAsset(id ?? ""),
    enabled: enabled && Boolean(id),
  });
}

export function useAssetLinks(id: string | null, enabled = true) {
  return useQuery({
    queryKey: assetKeys.links(id ?? ""),
    queryFn: () => opsApi.listAssetLinks(id ?? ""),
    enabled: enabled && Boolean(id),
    select: (res) => res.items,
  });
}

export function useAssetEvents(id: string | null, enabled = true) {
  return useQuery({
    queryKey: assetKeys.events(id ?? ""),
    queryFn: () => opsApi.listAssetEvents(id ?? ""),
    enabled: enabled && Boolean(id),
  });
}

export function useAssetRevisions(id: string | null, enabled = true) {
  return useQuery({
    queryKey: assetKeys.revisions(id ?? ""),
    queryFn: () => opsApi.listAssetRevisions(id ?? ""),
    enabled: enabled && Boolean(id),
  });
}

export function useScanAsset() {
  return useMutation({
    mutationFn: (code: string) => opsApi.scanAsset(code),
  });
}

export function useCreateAsset() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AssetCreateInput) => opsApi.createAsset(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useUpdateAsset(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AssetPatchPayload) => opsApi.updateAsset(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useMoveAsset(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: {
      to_site_id?: string;
      location_label?: string | null;
      custodian_party_id?: string | null;
      expected_version?: number;
      note?: string;
    }) => opsApi.moveAsset(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useChangeAssetStatus(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AssetStatusInput) => opsApi.changeAssetStatus(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
      void client.invalidateQueries({ queryKey: queryRoots.transactions });
    },
  });
}

export function useAssetClasses(includeInactive = false, enabled = true) {
  return useQuery({
    queryKey: assetKeys.classes(includeInactive),
    queryFn: () => opsApi.listAssetClasses(includeInactive),
    enabled,
  });
}

export function useCreateAssetClass() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AssetClassInput) => opsApi.createAssetClass(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useUpdateAssetClass() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: AssetClassPatchPayload }) =>
      opsApi.updateAssetClass(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useAssetDrafts(enabled = true) {
  return useQuery({
    queryKey: assetKeys.drafts(),
    queryFn: () => opsApi.listAssetDrafts(),
    enabled,
    select: (res) => res.items,
  });
}

export function useCompleteAssetDraft() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: CompleteAssetDraftInput }) =>
      opsApi.completeAssetDraft(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useDismissAssetDraft() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => opsApi.dismissAssetDraft(id),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useAssetReminders(withinDays = 30, enabled = true) {
  return useQuery({
    queryKey: assetKeys.reminders(withinDays),
    queryFn: () => opsApi.listAssetReminders(withinDays),
    enabled,
    select: (res) => res.items,
  });
}
