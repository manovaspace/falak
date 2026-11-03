export type BrandingAssetKind = "logo" | "icon";

export type ObjectUrlFactory = {
  create: (blob: Blob) => string;
  revoke: (url: string) => void;
};

export type BrandingImageCache = {
  get: (key: string) => string | null;
  set: (key: string, blob: Blob) => string;
  delete: (key: string) => void;
  clear: () => void;
  /** Test/telemetry helper: the number of live object URLs. */
  size: () => number;
};

/** Build the object-URL cache with injectable URL primitives for tests. */
export function createBrandingImageCache(
  factory: ObjectUrlFactory,
): BrandingImageCache {
  const urls = new Map<string, { url: string; blob: Blob }>();

  return {
    get(key) {
      return urls.get(key)?.url ?? null;
    },
    set(key, blob) {
      const previous = urls.get(key);
      // Reusing the same Blob keeps every consumer on one object URL.
      if (previous && previous.blob === blob) return previous.url;
      if (previous) factory.revoke(previous.url);
      const url = factory.create(blob);
      urls.set(key, { url, blob });
      return url;
    },
    delete(key) {
      const previous = urls.get(key);
      if (previous) factory.revoke(previous.url);
      urls.delete(key);
    },
    clear() {
      for (const entry of urls.values()) factory.revoke(entry.url);
      urls.clear();
    },
    size() {
      return urls.size;
    },
  };
}

const browserFactory: ObjectUrlFactory = {
  create(blob) {
    if (
      typeof URL === "undefined" ||
      typeof URL.createObjectURL !== "function"
    ) {
      return "";
    }
    return URL.createObjectURL(blob);
  },
  revoke(url) {
    if (!url) return;
    if (
      typeof URL === "undefined" ||
      typeof URL.revokeObjectURL !== "function"
    ) {
      return;
    }
    URL.revokeObjectURL(url);
  },
};

let brandImages = createBrandingImageCache(browserFactory);

export function brandingImageKey(
  orgId: string | null,
  kind: BrandingAssetKind,
): string {
  return `${orgId ?? "unknown"}:${kind}`;
}

export function getBrandingImage(
  orgId: string | null,
  kind: BrandingAssetKind,
): string | null {
  return brandImages.get(brandingImageKey(orgId, kind));
}

export function setBrandingImage(
  orgId: string | null,
  kind: BrandingAssetKind,
  blob: Blob,
): string {
  return brandImages.set(brandingImageKey(orgId, kind), blob);
}

export function clearBrandingImage(
  orgId: string | null,
  kind: BrandingAssetKind,
): void {
  brandImages.delete(brandingImageKey(orgId, kind));
}

/** Revokes every tenant image URL; call on org switch or sign-out. */
export function clearBrandingImages(): void {
  brandImages.clear();
}

/** Test-only: install a fresh cache with a deterministic URL factory. */
export function resetBrandingImagesForTests(
  factory: ObjectUrlFactory = browserFactory,
): BrandingImageCache {
  brandImages.clear();
  brandImages = createBrandingImageCache(factory);
  return brandImages;
}

function assetPath(kind: BrandingAssetKind): string {
  return kind === "logo" ? "/branding/logo" : "/branding/icon";
}

/**
 * Fetch one tenant image through the authenticated adapter. A browser <img>
 * cannot send the bearer token, so the bytes become a Blob and then an object
 * URL owned by the cache.
 */
export async function loadBrandingImage(
  kind: BrandingAssetKind,
  request: (path: string, init?: RequestInit) => Promise<Response>,
): Promise<Blob | null> {
  const response = await request(assetPath(kind), {
    headers: { Accept: "image/*" },
  });
  if (!response.ok) return null;
  return response.blob();
}
