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
import type { CapabilityManifest } from "./capabilities";

export type ActiveSiteOption = {
  id: string;
  name: string;
  active: boolean;
};

export type ActiveSiteContextValue = {
  activeSiteId: string;
  activeSite: ActiveSiteOption | null;
  sites: readonly ActiveSiteOption[];
  setActiveSiteId: (siteId: string) => void;
};

const EMPTY_ACTIVE_SITE: ActiveSiteContextValue = {
  activeSiteId: "",
  activeSite: null,
  sites: [],
  setActiveSiteId: () => {},
};

const ActiveSiteContext =
  createContext<ActiveSiteContextValue>(EMPTY_ACTIVE_SITE);

export function activeSiteStorageKey(
  orgId: string | null,
  subject: string | null,
): string | null {
  if (!orgId) return null;
  return subject
    ? `falak-active-site:${orgId}:${subject}`
    : `falak-active-site:${orgId}`;
}

function hasAnySiteAccess(
  manifest: CapabilityManifest | null | undefined,
  siteId: string,
): boolean {
  if (!manifest) return false;
  for (const grant of Object.values(manifest.permissions)) {
    if (!grant) continue;
    if (grant.scope === "org") return true;
    if (grant.scope === "sites" && (grant.sites ?? []).includes(siteId)) {
      return true;
    }
  }
  return false;
}

/**
 * Active sites the viewer may switch between in the shell header.
 * Returns an empty list for single-site tenants, callers without
 * `structure.sites.read`, or callers whose grants cover at most one site.
 */
export function allowedActiveSites(
  sites: readonly ActiveSiteOption[],
  manifest: CapabilityManifest | null | undefined,
  canReadSites: boolean,
): ActiveSiteOption[] {
  if (!canReadSites) return [];
  const active = sites.filter((site) => site.active);
  if (active.length <= 1) return [];
  const allowed = manifest
    ? active.filter((site) => hasAnySiteAccess(manifest, site.id))
    : active;
  return allowed.length <= 1 ? [] : allowed;
}

export function resolveActiveSiteId(
  candidate: string | null | undefined,
  allowedSites: readonly ActiveSiteOption[],
): string {
  if (!candidate) return "";
  return allowedSites.some((site) => site.id === candidate) ? candidate : "";
}

function readStoredActiveSite(key: string | null): string {
  if (!key || typeof window === "undefined") return "";
  try {
    return window.localStorage.getItem(key) ?? "";
  } catch {
    return "";
  }
}

function writeStoredActiveSite(key: string | null, siteId: string): void {
  if (!key || typeof window === "undefined") return;
  try {
    if (siteId) {
      window.localStorage.setItem(key, siteId);
    } else {
      window.localStorage.removeItem(key);
    }
  } catch {
    // Ignore storage quota / private-mode errors.
  }
}

export type ActiveSiteProviderProps = {
  orgId: string | null;
  subject: string | null;
  sites: readonly ActiveSiteOption[];
  manifest: CapabilityManifest | null | undefined;
  canReadSites: boolean;
  children: ReactNode;
};

export function ActiveSiteProvider({
  orgId,
  subject,
  sites,
  manifest,
  canReadSites,
  children,
}: ActiveSiteProviderProps) {
  const storageKey = activeSiteStorageKey(orgId, subject);
  const selectable = useMemo(
    () => allowedActiveSites(sites, manifest, canReadSites),
    [sites, manifest, canReadSites],
  );
  const [rawSiteId, setRawSiteId] = useState<string>(() =>
    readStoredActiveSite(storageKey),
  );

  useEffect(() => {
    setRawSiteId(readStoredActiveSite(storageKey));
  }, [storageKey]);

  const activeSiteId = useMemo(
    () => resolveActiveSiteId(rawSiteId, selectable),
    [rawSiteId, selectable],
  );

  const activeSite = useMemo(
    () => selectable.find((site) => site.id === activeSiteId) ?? null,
    [selectable, activeSiteId],
  );

  const setActiveSiteId = useCallback(
    (next: string) => {
      const resolved = resolveActiveSiteId(next, selectable);
      setRawSiteId(resolved);
      writeStoredActiveSite(storageKey, resolved);
    },
    [selectable, storageKey],
  );

  const value = useMemo<ActiveSiteContextValue>(
    () => ({
      activeSiteId,
      activeSite,
      sites: selectable,
      setActiveSiteId,
    }),
    [activeSiteId, activeSite, selectable, setActiveSiteId],
  );

  return (
    <ActiveSiteContext.Provider value={value}>
      {children}
    </ActiveSiteContext.Provider>
  );
}

export function useActiveSite(): ActiveSiteContextValue {
  return useContext(ActiveSiteContext);
}
