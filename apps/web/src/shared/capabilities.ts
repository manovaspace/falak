import type { QueryClient } from "@tanstack/react-query";
import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import { useAuthState } from "../lib/auth";
import { type CapabilityManifest, canFor } from "../lib/capabilities";
import { capabilityVersionChanged } from "../lib/capabilities-version";
import { opsApi } from "./api";
import { queryRoots } from "./query-keys";

/** One manifest per organization: switching the organization changes the key. */
export function capabilitiesKey(orgId: string) {
  return [...queryRoots.capabilities, orgId] as const;
}

/**
 * Marks each cached manifest whose version differs from the version an API
 * response just reported. Active manifests refetch at once; inactive ones
 * refetch when next observed. A manifest that is already being fetched is
 * left alone: the response that reports the new version is often the fetch
 * itself, and cancelling it would start the same fetch again.
 */
export function refetchStaleCapabilities(
  client: QueryClient,
  observed: string,
): void {
  for (const [key, manifest] of client.getQueriesData<CapabilityManifest>({
    queryKey: queryRoots.capabilities,
  })) {
    if (!manifest || !capabilityVersionChanged(manifest.version, observed)) {
      continue;
    }
    if (client.isFetching({ queryKey: key }) > 0) continue;
    void client.invalidateQueries(
      { queryKey: key, exact: true },
      { cancelRefetch: false },
    );
  }
}

/**
 * The signed-in account's capability manifest for the active organization,
 * with the `can` check bound to it. Until the manifest arrives every check is
 * false, so the shell waits for it before it renders a route.
 */
export function useCapabilities() {
  const auth = useAuthState();
  const orgId =
    auth.status === "authenticated" ? (auth.session.org?.id ?? null) : null;
  const sessionManifest =
    auth.status === "authenticated" &&
    orgId !== null &&
    auth.session.capabilities?.org_id === orgId
      ? auth.session.capabilities
      : undefined;
  const query = useQuery({
    queryKey: capabilitiesKey(orgId ?? ""),
    queryFn: () => opsApi.getMyCapabilities(),
    enabled: orgId !== null,
    // Hydrate from `/auth/session` when available (decision #1441: 6A) to
    // avoid a separate cold-boot `/me/capabilities` roundtrip.
    initialData: sessionManifest,
    // The version header is the freshness signal, so the manifest is not
    // refetched on every window focus.
    staleTime: Number.POSITIVE_INFINITY,
    refetchOnWindowFocus: false,
  });
  const manifest = query.data ?? null;
  const can = useMemo(() => canFor(manifest), [manifest]);
  return {
    manifest,
    can,
    // With no organization there is no manifest to wait for; every check stays false.
    ready: orgId === null || manifest !== null,
    // A failed refetch keeps the manifest in hand, so only a missing one fails.
    failed: orgId !== null && manifest === null && query.isError,
  };
}

/** The `can` check for the active organization. */
export function useCan() {
  return useCapabilities().can;
}
