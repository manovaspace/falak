"use client";

import type {
  RecordPeopleEngagementRateData,
  RecordPeopleWorkLogData,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";

export const workLogKeys = {
  all: queryRoots.people,
  list: (period: string) =>
    [...queryRoots.people, "work-logs", period] as const,
  sites: () => [...queryRoots.people, "work-log-sites"] as const,
  staffLookup: (siteId: string, engagementType: "hourly" | "daily") =>
    [...queryRoots.people, "staff-lookup", siteId, engagementType] as const,
  rates: (engagementId: string) =>
    [...queryRoots.people, "engagement-rates", engagementId] as const,
};

/** List hourly and daily work logs for a Jalali YYYY-MM period (site-scoped, no money). */
export function useWorkLogs(period: string, enabled = true) {
  return useQuery({
    queryKey: workLogKeys.list(period),
    queryFn: () => opsApi.listPeopleWorkLogs(period),
    enabled: enabled && Boolean(period),
  });
}

/** List sites the caller can see. */
export function useWorkLogSites(enabled = true) {
  return useQuery({
    queryKey: workLogKeys.sites(),
    queryFn: () => opsApi.listSites(),
    enabled,
  });
}

/** Lookup hourly or daily active engagements at a site (names only). */
export function useHourlyDailyStaffLookup(
  siteId: string,
  engagementType: "hourly" | "daily",
  enabled = true,
) {
  return useQuery({
    queryKey: workLogKeys.staffLookup(siteId, engagementType),
    queryFn: () =>
      opsApi.lookupParties({
        ...(siteId ? { site_id: siteId } : {}),
        engagement_type: engagementType,
        limit: 50,
      }),
    enabled,
  });
}

/** Read a party's engagements to resolve the hourly/daily engagement_id at a site. */
export function useWorkLogPartyDetail(partyId: string) {
  return useQuery({
    queryKey: [...queryRoots.parties, "detail-for-worklog", partyId] as const,
    queryFn: () => opsApi.getParty(partyId),
    enabled: Boolean(partyId),
  });
}

/** Record an hourly or daily work log. */
export function useRecordWorkLog(period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: RecordPeopleWorkLogData["body"]) =>
      opsApi.recordPeopleWorkLog(body),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: workLogKeys.list(period) });
    },
  });
}

/** Void a work log with a required reason so the day can be re-recorded. */
export function useVoidWorkLog(period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: ({ id, reason }: { id: string; reason: string }) =>
      opsApi.voidPeopleWorkLog(id, reason),
    onSuccess: async () => {
      await qc.invalidateQueries({ queryKey: workLogKeys.list(period) });
    },
  });
}

/** Read the rate in effect and rate history for an engagement (requires people.payroll.read). */
export function useEngagementRates(
  engagementId: string | null,
  enabled = true,
) {
  return useQuery({
    queryKey: workLogKeys.rates(engagementId ?? ""),
    queryFn: () => opsApi.getPeopleEngagementRates(engagementId!),
    enabled: enabled && Boolean(engagementId),
  });
}

/** Record a new effective-dated rate for an hourly or daily engagement. */
export function useRecordEngagementRate(engagementId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: RecordPeopleEngagementRateData["body"]) =>
      opsApi.recordPeopleEngagementRate(body),
    onSuccess: async () => {
      await qc.invalidateQueries({
        queryKey: workLogKeys.rates(engagementId),
      });
    },
  });
}
