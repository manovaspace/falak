import { QueryClient } from "@tanstack/react-query";
import { OpsApiError } from "../api";

/** Shared client so sign-out can drop every cached inventory payload. */
export const queryClient = new QueryClient({
  defaultOptions: {
    // Stock writes must never queue silently. TanStack's default "online"
    // pauses a mutation while offline and replays it when connectivity
    // returns, which can commit a movement the operator believed had failed.
    // "always" runs the request instead, so it hits the API client's 15 s
    // budget, fails, and the wizard shows offline copy with an explicit retry.
    mutations: {
      networkMode: "always",
    },
    // Reads follow the same rule: a paused query would leave skeletons up
    // forever, while "always" lets the bounded request fail and the list show
    // its error and retry branch.
    queries: {
      networkMode: "always",
      staleTime: 15_000,
      refetchOnWindowFocus: true,
      retry: (failureCount, error) =>
        !(error instanceof OpsApiError && error.status < 500) &&
        failureCount < 2,
    },
  },
});
