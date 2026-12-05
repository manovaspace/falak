import { clearBrandingImages } from "./branding/images";
import { clearCachedBranding } from "./branding/theme";
import { queryClient } from "./data/query-client";

/**
 * Drops everything the signed-out user could still see: every cached query
 * payload and the tenant branding. Shell and /me sign-out both call it.
 */
export function clearSessionCache(): void {
  queryClient.clear();
  clearBrandingImages();
  clearCachedBranding();
}
