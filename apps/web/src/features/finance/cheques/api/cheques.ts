"use client";

import type {
  Cheque,
  ChequeAttachment,
  ChequeCreate,
} from "@falak/core/api/generated";
import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../../shared/api";
import { queryRoots } from "../../../../shared/query-keys";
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
