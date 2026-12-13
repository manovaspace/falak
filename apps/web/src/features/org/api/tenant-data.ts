"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import {
  fetchTenantDataStatus,
  postTenantDataAction,
  type TenantDataActionInput,
  type TenantDataResult,
  type TenantDataStatus,
} from "../../../lib/tenant-data-client";
import { queryRoots } from "../../../shared/query-keys";

export type { TenantDataActionInput, TenantDataResult, TenantDataStatus };

export function useTenantDataStatus(enabled: boolean) {
  return useQuery({
    queryKey: [...queryRoots.tenantData, "status"],
    enabled,
    queryFn: fetchTenantDataStatus,
  });
}

export function useTenantDataAction(
  onSuccess?: (res: TenantDataResult) => void,
  onError?: (err: Error) => void,
) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: postTenantDataAction,
    onSuccess: (res) => {
      void queryClient.invalidateQueries();
      onSuccess?.(res);
    },
    onError: (err: Error) => {
      onError?.(err);
    },
  });
}
