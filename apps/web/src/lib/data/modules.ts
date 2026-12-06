"use client";

import type { ModuleEntry, ModuleLauncher } from "@falak/core/api/generated";
import {
  type QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { opsApi } from "../../shared/api";
import { queryRoots } from "../../shared/query-keys";
import { refresh } from "../auth-client";

export type { ModuleEntry, ModuleLauncher };

export type ModuleKey = ModuleEntry["key"];

export const MODULES_QUERY_KEY = queryRoots.modules;

/** Every module with its state for the active organization, for the plan page. */
export function useModuleLauncher() {
  return useQuery({
    queryKey: MODULES_QUERY_KEY,
    queryFn: () => opsApi.listModules(),
  });
}

/**
 * After a module changes: the module list refetches, and the session is read
 * again so its enabled modules (the launcher and the shell navigation) follow.
 * `reloadSession` is injected for tests; it defaults to the auth refresh.
 */
export async function afterModuleChange(
  client: QueryClient,
  reloadSession: () => Promise<boolean> = refresh,
): Promise<void> {
  await Promise.all([
    client.invalidateQueries({ queryKey: MODULES_QUERY_KEY }),
    reloadSession(),
  ]);
}

/** Turn a module on (`enabled` true) or off. Off keeps the module's data. */
export function useSetModuleEnabled() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: ({ key, enabled }: { key: ModuleKey; enabled: boolean }) =>
      enabled ? opsApi.enableModule(key) : opsApi.disableModule(key),
    onSettled: () => afterModuleChange(client),
  });
}

/** Ask staff to add a module outside the plan. */
export function useRequestModule() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (key: ModuleKey) => opsApi.requestModule(key),
    onSettled: () => afterModuleChange(client),
  });
}
