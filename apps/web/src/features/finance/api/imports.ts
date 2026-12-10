"use client";

import type { ImportBankStatementInput } from "@falak/core";
import type {
  ImportBatchResult,
  ImportLineReview,
  ListImportBatchesData,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { importKeys } from "./keys";

export function useImportBatches(
  query: NonNullable<ListImportBatchesData["query"]> = {},
) {
  const can = useCan();
  const enabled = can("imports.read");
  return useQuery({
    queryKey: importKeys.list(query),
    queryFn: () => opsApi.listImportBatches({ page_size: 50, ...query }),
    enabled,
  });
}

export function importBatchDetailQueryOptions(id: string) {
  return {
    queryKey: importKeys.detail(id),
    queryFn: () => opsApi.getImportBatch(id),
  };
}

export function useImportBatchDetail(id: string, enabled = true) {
  const can = useCan();
  return useQuery({
    ...importBatchDetailQueryOptions(id),
    enabled: enabled && Boolean(id) && can("imports.read"),
  });
}

export function useImportBankStatement() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: ImportBankStatementInput) =>
      opsApi.importBankStatement(body),
    onSuccess: (result: ImportBatchResult) => {
      void client.invalidateQueries({ queryKey: importKeys.all });
      client.setQueryData(importKeys.detail(result.batch.id), result.batch);
    },
  });
}

export function useReviewImportLine() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      batchId,
      lineId,
      body,
    }: {
      batchId: string;
      lineId: string;
      body: ImportLineReview;
    }) => opsApi.reviewImportLine(batchId, lineId, body),
    onSuccess: (_line, variables) => {
      void client.invalidateQueries({ queryKey: importKeys.all });
      void client.invalidateQueries({
        queryKey: importKeys.detail(variables.batchId),
      });
    },
  });
}
