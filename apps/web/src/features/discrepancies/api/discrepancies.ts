"use client";

import type {
  DiscrepancyDismissInput,
  DiscrepancyKind,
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
      queryFn: () => opsApi.listDiscrepancies(query),
      enabled: can("discrepancies.read"),
    })),
  });
}

export function useDiscrepancy(id: string, enabled = true) {
  const can = useCan();
  return useQuery({
    queryKey: discrepancyKeys.detail(id),
    queryFn: () => opsApi.getDiscrepancy(id),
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

/** Active organization members for discrepancy assignee picking and actor/resolver display. */
export function useDiscrepancyMembers(enabled = true) {
  const can = useCan();
  return useQuery({
    queryKey: discrepancyKeys.members(),
    queryFn: () => opsApi.listDiscrepancyMembers(),
    enabled: enabled && can("discrepancies.read"),
    staleTime: 5 * 60_000,
  });
}

/** Assignee and due-date edits. Both are written to the history. */
export function useUpdateDiscrepancy() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: DiscrepancyUpdateInput }) =>
      opsApi.updateDiscrepancy(id, body),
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
        ? opsApi.dismissDiscrepancy(id, request.body)
        : opsApi.resolveDiscrepancy(id, request.body);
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
