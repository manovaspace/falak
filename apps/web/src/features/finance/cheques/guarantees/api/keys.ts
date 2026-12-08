import type {
  GuaranteeReason,
  GuaranteeStatus,
} from "@falak/core/api/generated";
import { queryRoots } from "../../../../../shared/query-keys";

export type GuaranteeFilters = {
  reason: GuaranteeReason | "";
  status: GuaranteeStatus | "";
  overdue: boolean;
  partyId: string;
};

export const guaranteeKeys = {
  lists: () => [...queryRoots.guarantees, "list"] as const,
  list: (filters: GuaranteeFilters) =>
    [...queryRoots.guarantees, "list", filters] as const,
  detail: (id: string) => [...queryRoots.guarantees, "detail", id] as const,
};
