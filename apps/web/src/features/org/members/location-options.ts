import { useQuery } from "@tanstack/react-query";
import { inventoryKeys } from "../../../lib/data/inventory";
import { opsApi } from "../../../shared/api";

export type LocationOption = { id: string; name: Record<"fa" | "en", string> };

/** Location names for the scope picker; the picker still works while it loads. */
export function useLocationOptions(enabled: boolean) {
  const query = useQuery({
    queryKey: [...inventoryKeys.locations, "scope-options"],
    queryFn: () => opsApi.listLocations({ page: 1, page_size: 100 }),
    enabled,
  });
  const locations: LocationOption[] = (query.data?.items ?? []).map(
    (location) => ({
      id: location.id,
      name: { fa: location.name_fa, en: location.name_en },
    }),
  );
  return { locations, isPending: query.isPending, isError: query.isError };
}
