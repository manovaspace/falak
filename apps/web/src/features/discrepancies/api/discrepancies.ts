"use client";

import type {
  Discrepancy,
  DiscrepancyDismissInput,
  DiscrepancyKind,
  DiscrepancyPage,
  DiscrepancyUpdateInput,
} from "@falak/core/api/generated";
import {
  useMutation,
  useQueries,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import type { InboxListQuery } from "../model/inbox-query";
import {
  type ResolutionChoice,
  type ResolveRequest,
  toRequest,
} from "../model/resolve-form";
import { discrepancyKeys } from "./keys";
import type {
  DiscrepancyRecord,
  DiscrepancyRecordPage,
  DiscrepancyRefSummary,
} from "./types";

/** The generated `ref_summaries` type is wrong; the cast is confined to this function. */
function toRecord(record: Discrepancy): DiscrepancyRecord {
  return {
    ...record,
    ref_summaries: record.ref_summaries as unknown as
      | DiscrepancyRefSummary[]
      | undefined,
  };
}

function toRecordPage(page: DiscrepancyPage): DiscrepancyRecordPage {
  return { ...page, items: page.items.map(toRecord) };
}

export type ResolveBody = Extract<
  ResolveRequest,
  { endpoint: "resolve" }
>["body"];

export type DismissBody = DiscrepancyDismissInput;

/**
 * One query per loaded page. Each page keeps its own key under `lists()`, so
 * invalidating after a write refetches every loaded page, not only the last.
 */
export function useDiscrepancyPages(queries: readonly InboxListQuery[]) {
  const can = useCan();
  return useQueries({
    queries: queries.map((query) => ({
      queryKey: discrepancyKeys.list(query),
      queryFn: () => opsApi.listDiscrepancies(query).then(toRecordPage),
      enabled: can("discrepancies.read"),
    })),
  });
}

export function useDiscrepancy(id: string, enabled = true) {
  const can = useCan();
  return useQuery({
    queryKey: discrepancyKeys.detail(id),
    queryFn: () => opsApi.getDiscrepancy(id).then(toRecord),
    enabled: enabled && Boolean(id) && can("discrepancies.read"),
  });
}

export function useDiscrepancyHistory(id: string, enabled = true) {
  const can = useCan();
  return useQuery({
    queryKey: discrepancyKeys.history(id),
    queryFn: () => opsApi.listDiscrepancyHistory(id),
    enabled: enabled && Boolean(id) && can("discrepancies.read"),
  });
}

export function useDiscrepancySummary() {
  const can = useCan();
  return useQuery({
    queryKey: discrepancyKeys.summary(),
    queryFn: () => opsApi.getDiscrepanciesSummary(),
    enabled: can("discrepancies.read"),
  });
}

/** Assignee and due-date edits. Both are written to the history. */
export function useUpdateDiscrepancy() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: DiscrepancyUpdateInput }) =>
      opsApi.updateDiscrepancy(id, body).then(toRecord),
    onSuccess: (record) => {
      client.setQueryData(discrepancyKeys.detail(record.id), record);
      void client.invalidateQueries({ queryKey: discrepancyKeys.lists() });
      void client.invalidateQueries({ queryKey: discrepancyKeys.summary() });
      void client.invalidateQueries({
        queryKey: discrepancyKeys.history(record.id),
      });
    },
  });
}

export type ResolveDiscrepancyInput = {
  id: string;
  choice: ResolutionChoice;
  kind: DiscrepancyKind;
  note: string;
};

/** Resolve, or dismiss for the `dismissed` choice. The request is built by `toRequest`. */
export function useResolveDiscrepancy() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, choice, kind, note }: ResolveDiscrepancyInput) => {
      const request = toRequest(choice, kind, note);
      return request.endpoint === "dismiss"
        ? opsApi.dismissDiscrepancy(id, request.body).then(toRecord)
        : opsApi.resolveDiscrepancy(id, request.body).then(toRecord);
    },
    onSuccess: (record) => {
      client.setQueryData(discrepancyKeys.detail(record.id), record);
      void client.invalidateQueries({ queryKey: discrepancyKeys.lists() });
      void client.invalidateQueries({ queryKey: discrepancyKeys.summary() });
      void client.invalidateQueries({
        queryKey: discrepancyKeys.history(record.id),
      });
    },
  });
}
