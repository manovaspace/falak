import type { MessageKey } from "../i18n";
import type { BrandingAssetKind } from "./images";

export const MAX_LOGO_BYTES = 512 * 1024;
export const MAX_ICON_BYTES = 128 * 1024;
export const ACCEPTED_BRANDING_MIME = [
  "image/png",
  "image/webp",
  "image/svg+xml",
] as const;
export const BRANDING_FILE_ACCEPT = ACCEPTED_BRANDING_MIME.join(",");

export type BrandingFileError =
  | "brandAssetType"
  | "brandAssetTooLarge"
  | "brandIconNotSquare";

export function brandingFileLimit(kind: BrandingAssetKind): number {
  return kind === "icon" ? MAX_ICON_BYTES : MAX_LOGO_BYTES;
}

function hasAcceptedExtension(name: string): boolean {
  return /\.(png|webp|svg)$/i.test(name);
}

function hasAcceptedMime(file: { type: string }): boolean {
  if (!file.type) return false;
  return (ACCEPTED_BRANDING_MIME as readonly string[]).includes(
    file.type.toLowerCase(),
  );
}

/** Mirror the API's type and size checks before uploading. */
export function validateBrandingFile(
  kind: BrandingAssetKind,
  file: Pick<File, "name" | "size" | "type">,
): BrandingFileError | null {
  if (!hasAcceptedMime(file) && !hasAcceptedExtension(file.name)) {
    return "brandAssetType";
  }
  if (file.size > brandingFileLimit(kind)) return "brandAssetTooLarge";
  return null;
}

export function brandingFileErrorKey(
  error: BrandingFileError | null,
): MessageKey | null {
  return error;
}

/**
 * Raster icons must be square; the API enforces this and a client check gives
 * immediate feedback. SVG icons are scalable and skipped.
 */
export async function isSquareRasterIcon(file: File): Promise<boolean> {
  if (file.type === "image/svg+xml" || /\.svg$/i.test(file.name)) return true;
  const dimensions = await readImageDimensions(file);
  if (!dimensions) return false;
  return dimensions.width === dimensions.height;
}

async function readImageDimensions(
  file: File,
): Promise<{ width: number; height: number } | null> {
  if (typeof createImageBitmap === "function") {
    try {
      const bitmap = await createImageBitmap(file);
      const size = { width: bitmap.width, height: bitmap.height };
      bitmap.close();
      return size;
    } catch {
      return null;
    }
  }
  if (typeof Image === "undefined" || typeof URL === "undefined") return null;
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file);
    const image = new Image();
    image.onload = () => {
      URL.revokeObjectURL(url);
      resolve({ width: image.naturalWidth, height: image.naturalHeight });
    };
    image.onerror = () => {
      URL.revokeObjectURL(url);
      resolve(null);
    };
    image.src = url;
  });
}
