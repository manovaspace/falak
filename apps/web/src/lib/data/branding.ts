"use client";

import { apiErrorCode } from "@falak/core";
import type { Branding } from "@falak/core/api/generated";
import {
  type QueryClient,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";
import { useEffect, useLayoutEffect, useState } from "react";
import { OpsApiError, opsApi } from "../api";
import { useAuthState } from "../auth";
import { authenticatedRequest, setSessionBranding } from "../auth-client";
import {
  clearBrandingImage,
  getBrandingImage,
  loadBrandingImage,
  setBrandingImage,
} from "../branding/images";
import {
  brandForeground,
  DEFAULT_BRAND_PRIMARY,
  normalizeBrandColor,
} from "../branding/palette";
import type { MessageKey } from "../i18n";

export const brandingKeys = {
  all: ["branding"] as const,
  current: ["branding", "current"] as const,
};

export type BrandingInput = {
  display_name: string | null;
  primary: string;
  accent: string | null;
};

const useIsomorphicLayoutEffect =
  typeof window === "undefined" ? useEffect : useLayoutEffect;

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
  // Code first; text fallback for APIs deployed before codes (remove after the next demo deploy).
  const byCode = code ? BRANDING_CODE_KEYS.get(code) : undefined;
  if (byCode) return byCode;
  if (error instanceof OpsApiError) {
    const text = error.message.trim();
    if (text === "color_low_contrast") return "brandColorLowContrast";
    if (text === "invalid_color") return "brandInvalidColor";
    if (text === "asset_too_large") return "brandAssetTooLarge";
    if (text === "icon_not_square") return "brandIconNotSquare";
    if (
      text === "unsupported_asset_type" ||
      text === "invalid_svg" ||
      text === "invalid_image" ||
      text === "invalid_asset_kind"
    ) {
      return "brandAssetType";
    }
    if (error.status === 403) return "brandErrorForbidden";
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

function writeBranding(client: QueryClient, branding: Branding) {
  client.setQueryData(brandingKeys.current, branding);
  setSessionBranding(branding);
}

/** The active organization's branding; `GET /branding` is the source of truth. */
export function useBranding(enabled: boolean) {
  const { session } = useAuthState();
  return useQuery({
    queryKey: brandingKeys.current,
    queryFn: () => opsApi.getBranding(),
    enabled,
    // The session value paints immediately; this query is still the source of
    // truth and refetches when the screen opens.
    initialData: session?.branding ?? undefined,
    staleTime: 0,
  });
}

export type BrandingImageUrls = {
  logo: string | null;
  icon: string | null;
};

/**
 * The tenant logo and icon as object URLs. A browser <img> cannot attach the
 * bearer token, so both are fetched through the authenticated adapter and
 * cached by org and kind; the cache is cleared on org switch and sign-out.
 */
export function useBrandingImages(
  branding: Branding | null | undefined,
  orgId: string | null,
): BrandingImageUrls {
  const [urls, setUrls] = useState<BrandingImageUrls>(() => ({
    logo: getBrandingImage(orgId, "logo"),
    icon: getBrandingImage(orgId, "icon"),
  }));

  useIsomorphicLayoutEffect(() => {
    let cancelled = false;
    const next: BrandingImageUrls = { logo: null, icon: null };

    const load = (kind: "logo" | "icon", present: boolean) => {
      if (!present) {
        next[kind] = null;
        return;
      }
      const cached = getBrandingImage(orgId, kind);
      if (cached) {
        next[kind] = cached;
        return;
      }
      void loadBrandingImage(kind, authenticatedRequest).then((blob) => {
        if (cancelled || !blob) return;
        const url = setBrandingImage(orgId, kind, blob);
        if (!url) return;
        setUrls((current) =>
          current[kind] === url ? current : { ...current, [kind]: url },
        );
      });
    };

    load("logo", Boolean(branding?.logo_url));
    load("icon", Boolean(branding?.icon_url));
    if (!cancelled) setUrls(next);

    return () => {
      cancelled = true;
    };
  }, [branding, orgId]);

  return urls;
}

export function useSaveBranding() {
  const client = useQueryClient();
  return useMutation({
    mutationFn: (input: BrandingInput) => opsApi.updateBranding(input),
    onMutate: async (input) => {
      await client.cancelQueries({ queryKey: brandingKeys.current });
      const previous = client.getQueryData<Branding>(brandingKeys.current);
      writeBranding(client, optimisticBranding(previous, input));
      return { previous };
    },
    onError: (_error, _input, context) => {
      if (context?.previous) {
        writeBranding(client, context.previous);
      }
    },
    onSuccess: (branding) => {
      writeBranding(client, branding);
    },
    onSettled: () => {
      void client.invalidateQueries({ queryKey: brandingKeys.current });
    },
  });
}

type UploadedKind = "logo" | "icon";

function uploadBranding(kind: UploadedKind, file: File): Promise<Branding> {
  return kind === "logo"
    ? opsApi.uploadBrandingLogo(file)
    : opsApi.uploadBrandingIcon(file);
}

export function useUploadBrandingAsset(kind: UploadedKind) {
  const client = useQueryClient();
  const { session } = useAuthState();
  const orgId = session?.org?.id ?? null;
  return useMutation({
    mutationFn: (file: File) => uploadBranding(kind, file),
    onSuccess: (branding) => {
      clearBrandingImage(orgId, kind);
      writeBranding(client, branding);
    },
  });
}

export function useDeleteBrandingAsset(kind: UploadedKind) {
  const client = useQueryClient();
  const { session } = useAuthState();
  const orgId = session?.org?.id ?? null;
  return useMutation({
    mutationFn: () =>
      kind === "logo"
        ? opsApi.deleteBrandingLogo()
        : opsApi.deleteBrandingIcon(),
    onSuccess: (branding) => {
      clearBrandingImage(orgId, kind);
      writeBranding(client, branding);
    },
  });
}
