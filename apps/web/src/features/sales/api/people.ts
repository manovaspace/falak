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

/** Active person parties for the tip split picker (needs parties.read). */
export function usePersonOptions(enabled: boolean) {
  return useQuery({
    queryKey: salesKeys.people(),
    queryFn: async (): Promise<PersonOption[]> => {
      const page = await opsApi.listParties({
        include_inactive: false,
        page_size: 100,
      });
      return (page.items ?? [])
        .filter((party) => party.kind === "person")
        .map((party) => ({
          id: party.id,
          displayName: party.display_name,
          isActive: party.is_active,
        }));
    },
    enabled,
  });
}
