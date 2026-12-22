"use client";

import type {
  AddChequeAttachmentData,
  Cheque,
  ChequeAttachment,
  ChequeCreate,
  ChequeDirection,
  ChequeDraftUpdateInput,
  ChequeFollowUpInput,
  ChequeReverseBounceInput,
  ChequeStatus,
  ChequeTransitionInput,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../../shared/api";
import { queryRoots } from "../../../../shared/query-keys";
import { moneyAccountKeys } from "../../api/keys";
import {
  CHEQUE_PAGE_SIZE,
  listQuery,
  type RegisterFilters,
} from "../model/register-query";
import { chequeKeys } from "./keys";

/**
 * The register list, page by page for scroll-to-load. The key holds the
 * filters, never the page; a filter change starts again from page one.
 */
export function useChequeRegister(filters: RegisterFilters, enabled = true) {
  const query = useInfiniteQuery({
    queryKey: chequeKeys.list(filters),
    enabled,
    queryFn: ({ pageParam }) =>
      opsApi.listCheques(listQuery(filters, pageParam, CHEQUE_PAGE_SIZE)),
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

/** One cheque with its attachments and the actions the caller may run. */
export function useCheque(id: string | null) {
  return useQuery({
    queryKey: chequeKeys.detail(id ?? ""),
    queryFn: () => opsApi.getCheque(id ?? ""),
    enabled: Boolean(id),
  });
}

/** Lists eligible cheques for the payment-sheet cheque picker. */
export function useChequesForPicker(
  direction: ChequeDirection,
  status: ChequeStatus,
  enabled: boolean,
) {
  return useQuery({
    queryKey: chequeKeys.picker(direction, status),
    queryFn: () => opsApi.listCheques({ direction, status, page_size: 50 }),
    enabled,
  });
}

/** The append-only lifecycle events of one cheque, in time order. */
export function useChequeEvents(id: string | null) {
  return useQuery({
    queryKey: chequeKeys.events(id ?? ""),
    queryFn: () => opsApi.listChequeEvents(id ?? ""),
    enabled: Boolean(id),
    select: (data) => data.items,
  });
}

/** Records a received cheque. Every cheque list and detail refreshes after it. */
export function useCreateReceivedCheque() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: ChequeCreate) => opsApi.createCheque(body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.cheques });
    },
  });
}

function invalidateChequeLedger(client: ReturnType<typeof useQueryClient>) {
  void client.invalidateQueries({ queryKey: queryRoots.cheques });
  void client.invalidateQueries({ queryKey: queryRoots.transactions });
  void client.invalidateQueries({ queryKey: queryRoots.financePayments });
  void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
}

/** Transitions a cheque status and invalidates related finance/discrepancy queries. */
export function useTransitionCheque(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: ChequeTransitionInput) =>
      opsApi.transitionCheque(id, body),
    onSuccess: () => invalidateChequeLedger(client),
  });
}

/** Owner-only reverse bounce from cleared to bounced. */
export function useReverseBounceCheque(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: ChequeReverseBounceInput) =>
      opsApi.reverseBounceCheque(id, body),
    onSuccess: () => invalidateChequeLedger(client),
  });
}

/** Updates mutable fields on a drafted or received payment cheque. */
export function useUpdateChequeDraft(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: ChequeDraftUpdateInput) =>
      opsApi.updateChequeDraft(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.cheques });
    },
  });
}

/** Updates bounce follow-up note, date, or non-payment certificate without a status change. */
export function useUpdateChequeFollowUp(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: ChequeFollowUpInput) =>
      opsApi.updateChequeFollowUp(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: queryRoots.cheques });
    },
  });
}

/** Uploads an attachment (such as a non-payment certificate) to a cheque. */
export function useUploadChequeAttachment(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: AddChequeAttachmentData["body"]) =>
      opsApi.addChequeAttachment(id, body),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: chequeKeys.detail(id) });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
}

/** Deletes an attachment from a cheque. */
export function useDeleteChequeAttachment(id: string) {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (attachmentId: string) =>
      opsApi.deleteChequeAttachment(id, attachmentId),
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: chequeKeys.detail(id) });
      void client.invalidateQueries({ queryKey: queryRoots.planStatus });
    },
  });
}

/** Saves one attachment file through the authenticated API, as a download. */
export async function saveChequeAttachment(
  cheque: Pick<Cheque, "id">,
  attachment: Pick<ChequeAttachment, "id" | "original_filename">,
): Promise<void> {
  const blob = await opsApi.downloadChequeAttachmentFile(
    cheque.id,
    attachment.id,
  );
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = attachment.original_filename || "attachment";
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
