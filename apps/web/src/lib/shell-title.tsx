"use client";

import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";

/**
 * A page title claimed by a mounted page. Entries are compared by identity,
 * so two claims with the same text never remove each other.
 */
type TitleClaim = { readonly title: string };

/** Adds a claim to the end of the stack; the last claim is the visible title. */
export function pushTitleClaim(
  claims: readonly TitleClaim[],
  claim: TitleClaim,
): TitleClaim[] {
  return [...claims, claim];
}

/** Removes one claim by identity and keeps the rest in order. */
export function removeTitleClaim(
  claims: readonly TitleClaim[],
  claim: TitleClaim,
): TitleClaim[] {
  return claims.filter((entry) => entry !== claim);
}

/** The title a page has claimed most recently, or null when none is mounted. */
export function currentTitleClaim(
  claims: readonly TitleClaim[],
): string | null {
  return claims[claims.length - 1]?.title ?? null;
}

/**
 * The header title: an explicit AppShell title wins, then the page's own
 * claim, then the route label from the manifests.
 */
export function resolveShellTitle(
  explicit: string | null | undefined,
  pageClaim: string | null,
  routeLabel: string,
): string {
  return explicit ?? pageClaim ?? routeLabel;
}

type ShellTitleContextValue = {
  claims: readonly TitleClaim[];
  claim: (title: string) => () => void;
};

const ShellTitleContext = createContext<ShellTitleContextValue | null>(null);

/**
 * Holds the page title claims of the shell. Mount it above AppShell and the
 * page content, so AppShell can read what the mounted page claimed.
 */
export function ShellTitleProvider({ children }: { children: ReactNode }) {
  const [claims, setClaims] = useState<readonly TitleClaim[]>([]);
  // Stable across renders, so a page's claim effect runs once per title change.
  const claim = useCallback((title: string) => {
    const entry: TitleClaim = { title };
    setClaims((previous) => pushTitleClaim(previous, entry));
    return () => setClaims((previous) => removeTitleClaim(previous, entry));
  }, []);
  const value = useMemo<ShellTitleContextValue>(
    () => ({ claims, claim }),
    [claims, claim],
  );
  return (
    <ShellTitleContext.Provider value={value}>
      {children}
    </ShellTitleContext.Provider>
  );
}

/**
 * Shows `title` in the shell header while the calling page is mounted. A null
 * or empty title claims nothing. Without a provider the hook does nothing.
 */
export function useShellTitle(title: string | null | undefined): void {
  const context = useContext(ShellTitleContext);
  const claim = context?.claim;
  useEffect(() => {
    if (!claim || !title) return;
    return claim(title);
  }, [claim, title]);
}

/** The page title claimed by the mounted page, for AppShell. Null when none. */
export function useShellTitleOverride(): string | null {
  const context = useContext(ShellTitleContext);
  return currentTitleClaim(context?.claims ?? []);
}
