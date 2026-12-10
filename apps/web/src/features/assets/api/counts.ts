"use client";

import type { AssetCountLineInput } from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { assetKeys } from "./keys";

export function useAssetCounts(siteId?: string, enabled = true) {
  return useQuery({
    queryKey: assetKeys.counts(siteId),
    queryFn: () => opsApi.listAssetCounts(siteId || undefined),
    enabled,
  });
}

export function useAssetCount(id: string | null, enabled = true) {
  return useQuery({
    queryKey: assetKeys.countDetail(id ?? ""),
    queryFn: () => opsApi.getAssetCount(id ?? ""),
    enabled: enabled && Boolean(id),
  });
}

export function useOpenAssetCount() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (siteId: string) => opsApi.openAssetCount(siteId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useRecordAssetCountLine(countId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AssetCountLineInput) =>
      opsApi.recordAssetCountLine(countId, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
    },
  });
}

export function useCloseAssetCount(countId: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: () => opsApi.closeAssetCount(countId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.assets });
      void client.invalidateQueries({ queryKey: queryRoots.discrepancies });
    },
  });
}
