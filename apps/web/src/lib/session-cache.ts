import { queryClient } from "../shared/query-client";
import { clearBrandingImages } from "./branding/images";
import { clearCachedBranding } from "./branding/theme";

/**
 * Drops everything the signed-out user could still see: every cached query
 * payload and the tenant branding. Shell and /me sign-out both call it.
 */
export function clearSessionCache(): void {
  queryClient.clear();
  clearBrandingImages();
  clearCachedBranding();
}
