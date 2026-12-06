import { type QueryClient, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";

type PrefetchOptions = Parameters<QueryClient["prefetchQuery"]>[0];

/**
 * Warms the query a row is about to open (pointer hover or press), so its
 * sheet has data on the first frame. Screens call this with a feature's query
 * options instead of reaching for the query client.
 */
export function usePrefetch(): (options: PrefetchOptions) => void {
  const client = useQueryClient();
  return useCallback(
    (options: PrefetchOptions) => {
      void client.prefetchQuery(options);
    },
    [client],
  );
}
