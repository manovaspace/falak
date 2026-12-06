import { apiErrorCode } from "@falak/core";
import type { Branding } from "@falak/core/api/generated";
import {
  brandForeground,
  DEFAULT_BRAND_PRIMARY,
  normalizeBrandColor,
} from "../../../lib/branding/palette";
import type { MessageKey } from "../../../lib/i18n";
import { OpsApiError } from "../../../shared/api";

export type BrandingInput = {
  display_name: string | null;
  primary: string;
  accent: string | null;
};

const BRANDING_CODE_KEYS = new Map<string, MessageKey>([
  ["color_low_contrast", "brandColorLowContrast"],
  ["invalid_color", "brandInvalidColor"],
  ["asset_too_large", "brandAssetTooLarge"],
  ["icon_not_square", "brandIconNotSquare"],
  ["unsupported_asset_type", "brandAssetType"],
  ["invalid_svg", "brandAssetType"],
  ["invalid_image", "brandAssetType"],
  ["invalid_asset_kind", "brandAssetType"],
]);

/** Error copy for a failed metadata save or upload. The raw server text stays out of the UI. */
export function brandingErrorKey(error: unknown): MessageKey {
  const code = apiErrorCode(error);
  const byCode = code ? BRANDING_CODE_KEYS.get(code) : undefined;
  if (byCode) return byCode;
  if (error instanceof OpsApiError && error.status === 403) {
    return "brandErrorForbidden";
  }
  return "brandSaveFailed";
}

export function brandingAssetRemoveErrorKey(error: unknown): MessageKey {
  if (error instanceof OpsApiError && error.status === 403) {
    return "brandErrorForbidden";
  }
  return "brandAssetRemoveFailed";
}

/** The shape shown while a metadata save is in flight. */
export function optimisticBranding(
  previous: Branding | undefined,
  input: BrandingInput,
): Branding {
  const primary =
    normalizeBrandColor(input.primary) ??
    previous?.primary ??
    DEFAULT_BRAND_PRIMARY;
  const accent = input.accent ? normalizeBrandColor(input.accent) : null;
  return {
    display_name: input.display_name?.trim() || null,
    primary,
    accent,
    primary_foreground: brandForeground(primary).color,
    logo_url: previous?.logo_url ?? null,
    icon_url: previous?.icon_url ?? null,
  };
}
