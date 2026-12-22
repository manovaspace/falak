"use client";

import type {
  RecordPeopleAdvanceData,
  SetPeoplePayslipAdvanceSettlementData,
} from "@falak/core/api/generated";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { queryRoots } from "../../../shared/query-keys";
import { payslipKeys } from "./payslips";

/** Read unsettled advance balance for the employee linked to a party. */
export function useAdvanceSummary(partyId: string, enabled = true) {
  return useQuery({
    queryKey: [...queryRoots.people, "advance-summary", partyId],
    queryFn: () => opsApi.getPeopleAdvanceSummary(partyId),
    enabled: Boolean(partyId) && enabled,
  });
}

/** Record a staff advance against a linked employee's party. */
export function useRecordAdvance(partyId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: RecordPeopleAdvanceData["body"]) =>
      opsApi.recordPeopleAdvance(body),
    onSuccess: async () => {
      await Promise.all([
        qc.invalidateQueries({ queryKey: queryRoots.currentAccounts }),
        qc.invalidateQueries({ queryKey: queryRoots.people }),
        qc.invalidateQueries({
          queryKey: [...queryRoots.parties, "current-account", partyId],
        }),
      ]);
    },
  });
}

/** Set or clear (0) the advance settlement on a draft payslip. */
export function useSetPayslipAdvanceSettlement(
  payslipId: string,
  period: string,
) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: SetPeoplePayslipAdvanceSettlementData["body"]) =>
      opsApi.setPeoplePayslipAdvanceSettlement(payslipId, body),
    onSuccess: async (updated) => {
      qc.setQueryData(payslipKeys.detail(payslipId), updated);
      await qc.invalidateQueries({ queryKey: payslipKeys.list(period) });
    },
  });
}
