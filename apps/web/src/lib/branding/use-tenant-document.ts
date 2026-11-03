"use client";

import { useEffect, useLayoutEffect } from "react";
import { applyDocumentIcon, applyDocumentTitle } from "./document";
import {
  applyBrandingTheme,
  cacheBrandingTheme,
  clearCachedBranding,
  themeForBranding,
} from "./theme";

/** Apply the tenant name to the document title and the tenant icon to favicons. */
export function useTenantDocumentIdentity(
  name: string,
  tagline: string,
  iconUrl: string | null,
): void {
  useEffect(() => {
    applyDocumentTitle(name, tagline);
  }, [name, tagline]);

  useEffect(() => {
    applyDocumentIcon(iconUrl);
    return () => applyDocumentIcon(null);
  }, [iconUrl]);
}

/**
 * Apply the derived brand variables for the active tenant before paint. The
 * cached stylesheet from the previous visit already ran in the document head;
 * this keeps it in step with the session and clears it when branding is unset.
 */
export function useTenantBrandingTheme(
  branding: {
    display_name: string | null;
    primary: string | null;
    accent: string | null;
  } | null,
  orgId: string | null,
  ready: boolean,
): void {
  useLayoutEffect(() => {
    if (!ready) return;
    const theme = themeForBranding(branding);
    applyBrandingTheme(theme);
    if (!orgId) return;
    if (!theme || !branding?.primary) {
      // No tenant palette means the platform default; clear every cached
      // stylesheet so the next boot cannot paint another org's colors.
      clearCachedBranding();
      return;
    }
    cacheBrandingTheme(orgId, theme, {
      display_name: branding.display_name,
      primary: branding.primary,
      accent: branding.accent,
    });
  }, [branding, orgId, ready]);
}
