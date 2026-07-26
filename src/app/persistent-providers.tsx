"use client";

import type { OrbitTokensRaw } from "@manovaspace/tokens";
import { ThemeColorSync, ThemeProvider, TokenProvider } from "@manovaspace/ui";
import type { ReactNode } from "react";

import { OpsProvider } from "@/components/ops/ops-provider";

export function PersistentProviders({
  children,
  initialTokens,
}: {
  children: ReactNode;
  initialTokens?: OrbitTokensRaw;
}) {
  return (
    <TokenProvider initialTokens={initialTokens}>
      <ThemeProvider defaultTheme="light">
        <ThemeColorSync />
        <OpsProvider>{children}</OpsProvider>
      </ThemeProvider>
    </TokenProvider>
  );
}
