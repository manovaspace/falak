"use client";

import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useMemo, useState } from "react";
import { opsApi } from "../api";
import { usePermissions } from "../auth";
import type {
  PaymentMethod,
  Receipt,
  ReceiptDraft,
  ReceiptPayment,
} from "../store";
import { paymentToUi, receiptDraftToBody, receiptToUi } from "./mappers";

const PAGE_SIZE = 100;
// Receipts are loaded newest-first up to this many pages; search and export
// move server-side if volume grows.
const MAX_PAGES = 5;

export const receiptKeys = {
  all: ["receipts"] as const,
  list: ["receipts", "list"] as const,
  detail: (id: string) => ["receipts", "detail", id] as const,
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

/**
 * One receipt with its payment ledger. List rows omit the ledger, so the
 * timeline reads from here; roles without `receipts.read` never fire it.
 */
export function useReceiptDetail(id: string | undefined, enabled = true) {
  const permissions = usePermissions();
  const allowed = Boolean(id) && enabled && permissions.has("receipts.read");
  const query = useQuery({
    queryKey: receiptKeys.detail(id ?? ""),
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
  // Payment writes refresh the list and this receipt, not the image blob.
  const invalidateLedger = (receiptId: string) => {
    void client.invalidateQueries({ queryKey: receiptKeys.list });
    void client.invalidateQueries({ queryKey: receiptKeys.detail(receiptId) });
  };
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
