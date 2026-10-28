import { QueryClient } from "@tanstack/react-query";
import { OpsApiError } from "../api";

/** Shared client so sign-out can drop every cached inventory payload. */
export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 15_000,
      refetchOnWindowFocus: true,
      retry: (failureCount, error) =>
        !(error instanceof OpsApiError && error.status < 500) &&
        failureCount < 2,
    },
  },
});
