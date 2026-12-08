"use client";

import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";

export const peopleKeys = {
  party: (partyId: string) => [...queryRoots.people, "party", partyId] as const,
  account: (partyId: string) =>
    [...queryRoots.people, "account", partyId] as const,
  payslips: (period: string) =>
    [...queryRoots.people, "payslips", period] as const,
  workLogs: (period: string) =>
    [...queryRoots.people, "work-logs", period] as const,
  rates: (engagementId: string) =>
    [...queryRoots.people, "rates", engagementId] as const,
};

export function useEmployeeParty(
  partyId: string | null | undefined,
  enabled = true,
) {
  return useQuery({
    queryKey: peopleKeys.party(partyId ?? ""),
    queryFn: () => opsApi.getParty(partyId ?? ""),
    enabled: enabled && Boolean(partyId),
  });
}

export function useEmployeeAccount(
  partyId: string | null | undefined,
  enabled = true,
) {
  return useQuery({
    queryKey: peopleKeys.account(partyId ?? ""),
    queryFn: () => opsApi.getCurrentAccount(partyId ?? ""),
    enabled: enabled && Boolean(partyId),
  });
}

export function useEmployeePayslips(period: string, enabled = true) {
  return useQuery({
    queryKey: peopleKeys.payslips(period),
    queryFn: () => opsApi.listPeoplePayslips(period),
    enabled: enabled && Boolean(period),
  });
}

export function useEmployeeWorkLogs(period: string, enabled = true) {
  return useQuery({
    queryKey: peopleKeys.workLogs(period),
    queryFn: () => opsApi.listPeopleWorkLogs(period),
    enabled: enabled && Boolean(period),
  });
}

export function useEmployeeEngagementRate(
  engagementId: string | null | undefined,
  enabled = true,
) {
  return useQuery({
    queryKey: peopleKeys.rates(engagementId ?? ""),
    queryFn: () => opsApi.getPeopleEngagementRates(engagementId ?? ""),
    enabled: enabled && Boolean(engagementId),
  });
}
