"use client";

import type { CreditAllocationCreateRequest } from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { TransactionId } from "../../../lib/list";
import { minorUnitsToToman } from "../../../lib/payment-rules";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { transactionKeys } from "./keys";
import { invalidateTransactionRecord } from "./transactions";

export const creditAllocationKeys = {
  byEntry: (entryId: string) =>
    [
      ...transactionKeys.detail(entryId as TransactionId),
      "credit-allocations",
    ] as const,
  installments: (entryId: string) =>
    [
      ...transactionKeys.detail(entryId as TransactionId),
      "installments",
    ] as const,
  openBills: (counterpartyPartyId: string) =>
    [...queryRoots.transactions, "open-bills", counterpartyPartyId] as const,
};

/** Fetches an entry's installment schedule when not already present on the UI model. */
export function useEntryInstallments(entryId: string, enabled = true) {
  return useQuery({
    queryKey: creditAllocationKeys.installments(entryId),
    queryFn: async () => {
      const entry = await opsApi.getEntry(entryId);
      return entry.installments ?? [];
    },
    enabled: Boolean(entryId) && enabled,
  });
}

/** Lists credit allocations linked to an entry (as credit or target bill). */
export function useEntryCreditAllocations(entryId: string, enabled = true) {
  return useQuery({
    queryKey: creditAllocationKeys.byEntry(entryId),
    queryFn: () => opsApi.listEntryCreditAllocations(entryId),
    enabled: Boolean(entryId) && enabled,
  });
}

/** Lists open `out` bills for a counterparty so a credit entry can be allocated to one. */
export function useOpenCounterpartyBills(
  counterpartyPartyId: string | undefined,
  enabled = true,
) {
  return useQuery({
    queryKey: creditAllocationKeys.openBills(counterpartyPartyId ?? ""),
    queryFn: async () => {
      const res = await opsApi.listEntries({
        type: "out",
        counterparty_party_id: counterpartyPartyId,
        page: 1,
        page_size: 100,
      });
      return res.items.filter(
        (entry) =>
          entry.record_status !== "void" &&
          minorUnitsToToman(entry.amount_remaining_units) > 0,
      );
    },
    enabled: Boolean(counterpartyPartyId) && enabled,
  });
}

/** Allocates an open `in` credit/refund entry to an open `out` bill of the same counterparty. */
export function useCreateEntryCreditAllocation() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({
      creditEntryId,
      body,
    }: {
      creditEntryId: string;
      body: CreditAllocationCreateRequest;
    }) => opsApi.createEntryCreditAllocation(creditEntryId, body),
    onSuccess: (_data, { creditEntryId, body }) => {
      invalidateTransactionRecord(client, creditEntryId);
      invalidateTransactionRecord(client, body.target_entry_id);
      void client.invalidateQueries({
        queryKey: creditAllocationKeys.byEntry(creditEntryId),
      });
      void client.invalidateQueries({
        queryKey: creditAllocationKeys.byEntry(body.target_entry_id),
      });
      void client.invalidateQueries({ queryKey: queryRoots.parties });
    },
  });
}
