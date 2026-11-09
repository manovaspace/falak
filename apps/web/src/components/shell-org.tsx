"use client";

import { createContext, type ReactNode, useContext, useMemo } from "react";
import type { Org } from "../lib/orgs";

/** The organization the signed-in account is working in, and the switch the Me page offers. */
export type ShellOrg = {
  org: Org | null;
  orgs: readonly Org[];
  onSwitchOrg?: (
    orgId: string,
  ) => boolean | undefined | Promise<boolean | undefined>;
};

const ShellOrgContext = createContext<ShellOrg>({ org: null, orgs: [] });

export function ShellOrgProvider({
  org,
  orgs,
  onSwitchOrg,
  children,
}: ShellOrg & { children: ReactNode }) {
  const value = useMemo(
    () => ({ org, orgs, onSwitchOrg }),
    [org, orgs, onSwitchOrg],
  );
  return (
    <ShellOrgContext.Provider value={value}>
      {children}
    </ShellOrgContext.Provider>
  );
}

export function useShellOrg(): ShellOrg {
  return useContext(ShellOrgContext);
}
