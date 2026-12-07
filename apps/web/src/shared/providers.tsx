"use client";

import { QueryClientProvider } from "@tanstack/react-query";
import { type ReactNode, useEffect } from "react";
import { subscribeCapabilitiesVersion } from "../lib/capabilities-version";
import { refetchStaleCapabilities } from "./capabilities";
import { queryClient } from "./query-client";

export function Providers({ children }: { children: ReactNode }) {
  // Any API response that reports a new capability version refetches the manifest.
  useEffect(
    () =>
      subscribeCapabilitiesVersion((version) =>
        refetchStaleCapabilities(queryClient, version),
      ),
    [],
  );
  return (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
}
