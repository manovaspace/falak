"use client";

import { useQuery } from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { salesKeys } from "./keys";

/** A person party a tip can be split to. */
export type PersonOption = {
  id: string;
  displayName: string;
  isActive: boolean;
};

/** Active person parties for the tip split picker (needs parties.read or parties.names.read). */
export function usePersonOptions(enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.people(),
    queryFn: async (): Promise<PersonOption[]> => {
      const page = await opsApi.lookupParties({
        type: "person",
        limit: 200,
      });
      return (page.items ?? []).map((party) => ({
        id: party.id,
        displayName: party.name,
        isActive: party.status === "active",
      }));
    },
    enabled,
  });
}
