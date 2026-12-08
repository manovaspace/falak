"use client";

import type { PayPeoplePayslipData } from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";

export const payslipKeys = {
  all: queryRoots.people,
  list: (period: string) => [...queryRoots.people, "payslips", period] as const,
  detail: (id: string) => [...queryRoots.people, "payslip", id] as const,
};

/** List server payslips for a Jalali YYYY-MM period. */
export function usePayslips(period: string, enabled = true) {
  return useQuery({
    queryKey: payslipKeys.list(period),
    queryFn: () => opsApi.listPeoplePayslips(period),
    enabled: enabled && Boolean(period),
  });
}

/** Read a single server payslip with lines, advance settlement, and finance link. */
export function usePayslipDetail(id: string | null, enabled = true) {
  return useQuery({
    queryKey: payslipKeys.detail(id ?? ""),
    queryFn: () => opsApi.getPeoplePayslip(id!),
    enabled: enabled && Boolean(id),
  });
}

/** Generate draft payslips for a Jalali YYYY-MM period. */
export function useGeneratePayslips(period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: () => opsApi.generatePeoplePayslips(period),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}

/** Update a draft payslip note with optimistic concurrency. */
export function useUpdatePayslipNote(id: string, period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { version: number; note?: string | null }) =>
      opsApi.updatePeoplePayslipNote(id, body),
    onSuccess: async (updated) => {
      qc.setQueryData(payslipKeys.detail(id), updated);
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}

/** Approve a draft payslip. */
export function useApprovePayslip(id: string, period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (version: number) => opsApi.approvePeoplePayslip(id, version),
    onSuccess: async (updated) => {
      qc.setQueryData(payslipKeys.detail(id), updated);
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}

/** Void a draft or approved payslip with a required reason. */
export function useVoidPayslip(id: string, period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { version: number; reason: string }) =>
      opsApi.voidPeoplePayslip(id, body),
    onSuccess: async (updated) => {
      qc.setQueryData(payslipKeys.detail(id), updated);
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}

/** Pay an approved payslip from a money account. */
export function usePayPayslip(id: string, period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: PayPeoplePayslipData["body"]) =>
      opsApi.payPeoplePayslip(id, body),
    onSuccess: async (updated) => {
      qc.setQueryData(payslipKeys.detail(id), updated);
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}

/** Reverse (void) the payment of a paid payslip with a required reason. */
export function useVoidPayslipPayment(id: string, period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: { version: number; reason: string }) =>
      opsApi.voidPeoplePayslipPayment(id, body),
    onSuccess: async (updated) => {
      qc.setQueryData(payslipKeys.detail(id), updated);
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}
