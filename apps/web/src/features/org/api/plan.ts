"use client";

import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { planKeys } from "./keys";

export function usePlanStatus() {
  return useQuery({
    queryKey: planKeys.status,
    queryFn: () => opsApi.getPlanStatus(),
    staleTime: 60 * 1000, // one minute: usage moves with every transaction and item
  });
}
