"use client";

import {
  type AttentionCounts,
  type AttentionKind,
  type AttentionScope,
  type AttentionState,
  attentionLoadFailed,
  buildAttentionEntries,
  discrepancyCount,
  kindsInScope,
  pendingInviteCount,
  UNRECONCILED_DAYS,
} from "../../lib/attention";
import { useModules } from "../../lib/auth";
import { useCan } from "../../shared/capabilities";
import { useDiscrepancySummary } from "../discrepancies";
import { useMoneyAccounts, useUnpaidTransactionQuery } from "../finance";
import { useStockAlerts } from "../inventory";
import { useMemberInvites } from "../org";
import { useDayCloseSummary } from "../sales";

/**
 * The needs-attention rows of one scope. Each summary is requested only when
 * the caller may see its row, so a hidden row costs no request. The counts
 * come from the same queries and keys the linked screens use.
 */
export function useAttention(scope: AttentionScope): AttentionState {
  const can = useCan();
  const modules = useModules();
  const kinds = kindsInScope(scope, can, modules);
  const shown = (kind: AttentionKind) => kinds.includes(kind);

  const discrepancies = useDiscrepancySummary();
  const accounts = useMoneyAccounts({
    includeInactive: true,
    staleDays: UNRECONCILED_DAYS,
    enabled: shown("unreconciledAccounts"),
  });
  const dayCloses = useDayCloseSummary(shown("unclosedDayCloses"));
  const unpaid = useUnpaidTransactionQuery(shown("unpaidTransactions"));
  const stock = useStockAlerts(shown("outOfStock") || shown("lowStock"));
  const invites = useMemberInvites(shown("pendingInvites"));

  const counts: AttentionCounts = {
    discrepancies: discrepancyCount(discrepancies.data, scope),
    // Tip-box accounts reconcile only through day close (M2 decision 30), so
    // they are not counted as accounts waiting for a reconciliation.
    unreconciledAccounts:
      accounts.data?.filter((account) => !account.isTipBox).length ?? 0,
    unclosedDayCloses: dayCloses.data?.unclosed_previous_count ?? 0,
    unpaidTransactions: unpaid.data?.total ?? 0,
    outOfStock: stock.out,
    lowStock: stock.low,
    pendingInvites: pendingInviteCount(invites.data),
  };

  const stockFailed = stock.status === "error";
  const errored: Partial<Record<AttentionKind, boolean>> = {
    discrepancies: discrepancies.isError,
    unreconciledAccounts: accounts.isError,
    unclosedDayCloses: dayCloses.isError,
    unpaidTransactions: unpaid.isError,
    outOfStock: stockFailed,
    lowStock: stockFailed,
    pendingInvites: invites.isError,
  };

  // Retry refetches only the summaries that failed.
  const retry = () => {
    if (discrepancies.isError) void discrepancies.refetch();
    if (accounts.isError) void accounts.refetch();
    if (dayCloses.isError) void dayCloses.refetch();
    if (unpaid.isError) void unpaid.refetch();
    if (stockFailed) stock.retry();
    if (invites.isError) void invites.refetch();
  };

  return {
    entries: buildAttentionEntries({ scope, can, modules, counts }),
    loadFailed: attentionLoadFailed(kinds, errored),
    retry,
  };
}
