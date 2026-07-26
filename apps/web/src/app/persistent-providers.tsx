"use client";

import type { OrbitTokensRaw } from "@manovaspace/tokens";
import {
  ThemeColorSync,
  ThemeProvider,
  Toaster,
  TokenProvider,
} from "@manovaspace/ui";
import type { ReactNode } from "react";

import { AuthProvider } from "@/components/auth/auth-provider";
import { PersonaGate } from "@/components/auth/persona-gate";
import { LocaleProvider } from "@/components/i18n/locale-provider";
import { OpsChromeProvider } from "@/components/ops/ops-chrome";
import { OpsProvider } from "@/components/ops/ops-provider";
import { PeopleProvider } from "@/components/people/people-provider";

export function PersistentProviders({
  children,
  initialTokens,
}: {
  children: ReactNode;
  initialTokens?: OrbitTokensRaw;
}) {
  return (
    <TokenProvider initialTokens={initialTokens} overridePath="/theme.json">
      <ThemeProvider defaultTheme="light">
        <ThemeColorSync />
        <Toaster />
        <LocaleProvider>
          <AuthProvider>
            <PersonaGate>
              <OpsProvider>
                <PeopleProvider>
                  <OpsChromeProvider>{children}</OpsChromeProvider>
                </PeopleProvider>
              </OpsProvider>
            </PersonaGate>
          </AuthProvider>
        </LocaleProvider>
      </ThemeProvider>
    </TokenProvider>
  );
}
