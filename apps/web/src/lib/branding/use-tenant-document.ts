"use client";

import { useEffect, useLayoutEffect } from "react";
import { useSessionBranding } from "../auth";
import { useI18n } from "../i18n";
import {
  applyDocumentIcon,
  applyDocumentTitle,
  tenantDisplayName,
} from "./document";
import {
  applyBrandingTheme,
  cacheBrandingTheme,
  clearCachedBranding,
  themeForBranding,
} from "./theme";

/**
 * Apply the page and tenant name to the document title and the tenant icon to
 * favicons. A null page title leaves only the tenant name.
 */
export function useTenantDocumentIdentity(
  name: string,
  pageTitle: string | null,
  iconUrl: string | null,
): void {
  useEffect(() => {
    applyDocumentTitle(name, pageTitle);
  }, [name, pageTitle]);

  useEffect(() => {
    applyDocumentIcon(iconUrl);
    return () => applyDocumentIcon(null);
  }, [iconUrl]);
}

/**
 * Title the document for a screen that renders outside the shell (sign-in and
 * the access gates), under the session's tenant name when one is known.
 */
export function useDocumentPageTitle(pageTitle: string): void {
  const { t } = useI18n();
  const name = tenantDisplayName(useSessionBranding(), t("appName"));
  useEffect(() => {
    applyDocumentTitle(name, pageTitle);
  }, [name, pageTitle]);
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
