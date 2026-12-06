"use client";

import type {
  FinancePayment,
  FinancePaymentCreate,
  ListFinancePaymentsData,
  PaymentAllocateInput,
  SpreadPaymentInput,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import { usePermissions } from "../auth";
import { canReadPayments } from "../payment-rules";
import { expenseKeys } from "./expenses";
import { moneyAccountKeys } from "./money-accounts";

export const financePaymentKeys = {
  all: queryRoots.financePayments,
  list: (query: NonNullable<ListFinancePaymentsData["query"]>) =>
    [...queryRoots.financePayments, "list", query] as const,
  detail: (id: string) =>
    [...queryRoots.financePayments, "detail", id] as const,
  partyDetails: (partyId: string) =>
    [...queryRoots.financePayments, "party-details", partyId] as const,
};

export function useFinancePayments(
  query: NonNullable<ListFinancePaymentsData["query"]> = {},
) {
  const permissions = usePermissions();
  const enabled = canReadPayments(permissions);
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
  const permissions = usePermissions();
  return useQuery({
    ...financePaymentDetailQueryOptions(id),
    enabled: enabled && Boolean(id) && canReadPayments(permissions),
  });
}

export function usePartyPaymentDetails(partyId: string, enabled = true) {
  const permissions = usePermissions();
  return useQuery({
    queryKey: financePaymentKeys.partyDetails(partyId),
    queryFn: () => opsApi.listPartyPaymentDetails(partyId, false),
    enabled:
      enabled &&
      Boolean(partyId) &&
      (permissions.has("parties.read") || canReadPayments(permissions)),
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
      void client.invalidateQueries({ queryKey: financePaymentKeys.all });
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      client.setQueryData(financePaymentKeys.detail(payment.id), payment);
    },
  });
}

export function useAllocateFinancePayment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, body }: { id: string; body: PaymentAllocateInput }) =>
      opsApi.allocateFinancePayment(id, body),
    onSuccess: (payment: FinancePayment) => {
      void client.invalidateQueries({ queryKey: financePaymentKeys.all });
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      client.setQueryData(financePaymentKeys.detail(payment.id), payment);
    },
  });
}

export function useVoidFinancePayment() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) =>
      opsApi.voidFinancePayment(id, { reason }),
    onSuccess: (payment: FinancePayment) => {
      void client.invalidateQueries({ queryKey: financePaymentKeys.all });
      void client.invalidateQueries({ queryKey: expenseKeys.all });
      void client.invalidateQueries({ queryKey: moneyAccountKeys.all });
      client.setQueryData(financePaymentKeys.detail(payment.id), payment);
    },
  });
}
