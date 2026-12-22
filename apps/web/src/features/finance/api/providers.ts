"use client";

import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../../shared/api";
import { toLatinNumerals } from "../../../shared/numerals";
import { queryRoots } from "../../../shared/query-keys";
import {
  type Provider,
  type ProviderInput,
  type ProviderPatch,
  providerDetailToUi,
  providerToUi,
} from "../model/providers";
import { providerKeys } from "./keys";

/** Providers, optionally filtered by `q` on the server; inactive ones only with `includeInactive`. */
export function useProviders(
  options: { q?: string; includeInactive?: boolean; enabled?: boolean } = {},
) {
  const search = options.q?.trim() ?? "";
  const includeInactive = options.includeInactive ?? false;
  return useQuery({
    queryKey: providerKeys.list(search, includeInactive),
    queryFn: async () => {
      const rows = await opsApi.listProviders({
        include_inactive: includeInactive,
        ...(search ? { q: search } : {}),
      });
      return rows.map(providerToUi);
    },
    placeholderData: keepPreviousData,
    enabled: options.enabled ?? true,
  });
}

/** Query options of one provider with its transaction summary; shared by the hook and prefetch. */
export function providerDetailQueryOptions(id: string) {
  return {
    queryKey: providerKeys.detail(id),
    queryFn: async () => providerDetailToUi(await opsApi.getProvider(id)),
  };
}

/** One provider with its transaction summary; inactive providers are included. */
export function useProviderDetail(id: string, enabled = true) {
  return useQuery({
    ...providerDetailQueryOptions(id),
    enabled: enabled && id !== "",
  });
}

/** Creates a provider; the new row joins the unfiltered active list at once. */
export function useCreateProvider() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: ProviderInput) => {
      const description = input.description?.trim();
      const phone = input.phone
        ? toLatinNumerals(input.phone).trim()
        : undefined;
      const created = await opsApi.createProvider({
        name: input.name.trim(),
        ...(description ? { description } : {}),
        ...(phone ? { phone } : {}),
      });
      return providerToUi(created);
    },
    onSuccess: (created) => {
      client.setQueryData<Provider[]>(
        providerKeys.list("", false),
        (old) =>
          old && [created, ...old.filter((row) => row.id !== created.id)],
      );
      void client.invalidateQueries({ queryKey: providerKeys.all });
    },
  });
}

/** Edits a provider or toggles `isActive`; refreshes its lists, detail, transactions, and party lookups. */
export function useUpdateProvider() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: async (input: { id: string; patch: ProviderPatch }) => {
      const { patch } = input;
      const phone =
        patch.phone !== undefined
          ? toLatinNumerals(patch.phone).trim()
          : undefined;
      const updated = await opsApi.updateProvider(input.id, {
        ...(patch.name !== undefined ? { name: patch.name.trim() } : {}),
        ...(patch.description !== undefined
          ? { description: patch.description.trim() || null }
          : {}),
        ...(phone !== undefined ? { phone: phone || null } : {}),
        ...(patch.isActive !== undefined ? { is_active: patch.isActive } : {}),
      });
      return providerToUi(updated);
    },
    onSuccess: () => {
      void client.invalidateQueries({ queryKey: providerKeys.all });
      void client.invalidateQueries({ queryKey: queryRoots.transactions });
      void client.invalidateQueries({ queryKey: queryRoots.parties });
    },
  });
}
