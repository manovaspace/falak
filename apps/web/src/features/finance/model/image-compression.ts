export const RECEIPT_MAX_EDGE_PX = 1920;
export const RECEIPT_JPEG_QUALITY = 0.8;
export const PNG_REENCODE_THRESHOLD_BYTES = 1024 * 1024;

function toJpegFilename(name: string): string {
  const dot = name.lastIndexOf(".");
  const base = dot > 0 ? name.slice(0, dot) : name;
  return `${base}.jpg`;
}

/**
 * Compresses large JPEG/PNG receipt images on the client before upload.
 * Leaves PDFs and small PNGs (< 1 MiB) untouched, and falls back to the
 * original file if canvas/createImageBitmap is unavailable or does not shrink it.
 */
export async function compressReceiptFile(file: File): Promise<File> {
  if (file.type !== "image/jpeg" && file.type !== "image/png") {
    return file;
  }
  if (file.type === "image/png" && file.size < PNG_REENCODE_THRESHOLD_BYTES) {
    return file;
  }
  if (
    typeof createImageBitmap !== "function" ||
    typeof document === "undefined"
  ) {
    return file;
  }

  let bitmap: ImageBitmap | null = null;
  try {
    bitmap = await createImageBitmap(file);
    const maxDim = Math.max(bitmap.width, bitmap.height);
    if (maxDim === 0) return file;

    const scale =
      maxDim > RECEIPT_MAX_EDGE_PX ? RECEIPT_MAX_EDGE_PX / maxDim : 1;
    const width = Math.max(1, Math.round(bitmap.width * scale));
    const height = Math.max(1, Math.round(bitmap.height * scale));

    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");
    if (!ctx) return file;

    ctx.drawImage(bitmap, 0, 0, width, height);
    const blob = await new Promise<Blob | null>((resolve) =>
      canvas.toBlob(resolve, "image/jpeg", RECEIPT_JPEG_QUALITY),
    );
    if (!blob || blob.size >= file.size) {
      return file;
    }

    return new File([blob], toJpegFilename(file.name), {
      type: "image/jpeg",
      lastModified: file.lastModified,
    });
  } catch {
    return file;
  } finally {
    bitmap?.close?.();
  }
}
