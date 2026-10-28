"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { opsApi } from "../api";
import type { Receipt, ReceiptDraft } from "../store";
import { receiptDraftToBody, receiptToUi } from "./mappers";

const PAGE_SIZE = 100;
// Receipts are loaded newest-first up to this many pages; search and export
// move server-side if volume grows.
const MAX_PAGES = 5;

export const receiptKeys = {
  all: ["receipts"] as const,
  list: ["receipts", "list"] as const,
  file: (id: string) => ["receipts", "file", id] as const,
};

async function fetchAllReceipts(): Promise<Receipt[]> {
  const all: Receipt[] = [];
  for (let page = 1; page <= MAX_PAGES; page += 1) {
    const result = await opsApi.listReceipts({ page, page_size: PAGE_SIZE });
    all.push(...result.items.map(receiptToUi));
    if (all.length >= result.total || result.items.length === 0) break;
  }
  return all;
}

export type ReceiptsStatus = "disabled" | "loading" | "ready" | "error";

/** Receipts need `receipts.read`; roles without it never fire the request. */
export function useReceiptsData(enabled: boolean) {
  const query = useQuery({
    queryKey: receiptKeys.list,
    queryFn: fetchAllReceipts,
    enabled,
  });
  const status: ReceiptsStatus = !enabled
    ? "disabled"
    : query.isError
      ? "error"
      : query.isSuccess
        ? "ready"
        : "loading";
  const receipts = useMemo(() => query.data ?? [], [query.data]);
  return { receipts, status, refetch: query.refetch };
}

export function useReceiptActions() {
  const client = useQueryClient();
  const create = useMutation({
    mutationFn: (draft: ReceiptDraft) =>
      opsApi.createReceipt(receiptDraftToBody(draft)),
    onSuccess: () => client.invalidateQueries({ queryKey: receiptKeys.all }),
  });
  return {
    createReceipt: (draft: ReceiptDraft) =>
      create.mutateAsync(draft).then(receiptToUi),
  };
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
  return { url, loading: query.isLoading, failed: query.isError };
}
