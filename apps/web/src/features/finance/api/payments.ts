"use client";

import type {
  FinancePayment,
  FinancePaymentCreate,
  ListFinancePaymentsData,
  PaymentAllocateInput,
  SpreadPaymentInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { canReadPayments } from "../../../lib/payment-rules";
import { opsApi } from "../../../shared/api";
import { useCan } from "../../../shared/capabilities";
import { queryRoots } from "../../../shared/query-keys";
import {
  financePaymentKeys,
  moneyAccountKeys,
  providerKeys,
  transactionKeys,
} from "./keys";
import { partyBalanceKeys } from "./party-balances";

function invalidatePaymentDependents(
  client: ReturnType<typeof useQueryClient>,
  payment: FinancePayment,
) {
  void client.invalidateQueries({ queryKey: financePaymentKeys.all });
  void client.invalidateQueries({ queryKey: transactionKeys.all });
  void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
  void client.invalidateQueries({ queryKey: providerKeys.all });
  void client.invalidateQueries({ queryKey: partyBalanceKeys.all });
  void client.invalidateQueries({ queryKey: queryRoots.currentAccounts });
  client.setQueryData(financePaymentKeys.detail(payment.id), payment);
}

export function useFinancePayments(
  query: NonNullable<ListFinancePaymentsData["query"]> = {},
) {
  const can = useCan();
  const enabled = canReadPayments(can);
  return useQuery({
    queryKey: financePaymentKeys.list(query),
    queryFn: () => opsApi.listFinancePayments({ page_size: 100, ...query }),
    enabled,
  });
}

export function financePaymentDetailQueryOptions(id: string) {
  return {
    queryKey: financePaymentKeys.detail(id),
    queryFn: () => opsApi.getFinancePayment(id),
  };
}

export function useFinancePaymentDetail(id: string, enabled = true) {
  const can = useCan();
  return useQuery({
    ...financePaymentDetailQueryOptions(id),
    enabled: enabled && Boolean(id) && canReadPayments(can),
  });
}

export function usePartyPaymentDetails(partyId: string, enabled = true) {
  const can = useCan();
  return useQuery({
    queryKey: financePaymentKeys.partyDetails(partyId),
    queryFn: () => opsApi.listPartyPaymentDetails(partyId, false),
    enabled:
      enabled &&
      Boolean(partyId) &&
      (can("parties.read") || canReadPayments(can)),
  });
}

export function useSpreadFinancePayment() {
  return useMutation({
    mutationFn: (body: SpreadPaymentInput) => opsApi.spreadFinancePayment(body),
  });
}

export function useRecordFinancePayment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (body: FinancePaymentCreate) =>
      opsApi.recordFinancePayment(body),
    onSuccess: (payment: FinancePayment) => {
      invalidatePaymentDependents(client, payment);
    },
  });
}

export function useAllocateFinancePayment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: PaymentAllocateInput }) =>
      opsApi.allocateFinancePayment(id, body),
    onSuccess: (payment: FinancePayment) => {
      invalidatePaymentDependents(client, payment);
    },
  });
}

export function useVoidFinancePayment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) =>
      opsApi.voidFinancePayment(id, { reason }),
    onSuccess: (payment: FinancePayment) => {
      invalidatePaymentDependents(client, payment);
    },
  });
}
