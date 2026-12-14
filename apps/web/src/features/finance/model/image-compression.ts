export const RECEIPT_MAX_EDGE_PX = 1920;
export const RECEIPT_JPEG_QUALITY = 0.8;
export const PNG_REENCODE_THRESHOLD_BYTES = 1024 * 1024;

function toJpegFilename(name: string): string {
  const dot = name.lastIndexOf(".");
  const base = dot > 0 ? name.slice(0, dot) : name;
  return `${base}.jpg`;
}

const WORKER_SCRIPT = `
self.onmessage = async (e) => {
  const { file, maxEdge, quality } = e.data;
  let bitmap = null;
  try {
    bitmap = await createImageBitmap(file);
    const maxDim = Math.max(bitmap.width, bitmap.height);
    if (maxDim === 0) { self.postMessage({ blob: null }); return; }
    const scale = maxDim > maxEdge ? maxEdge / maxDim : 1;
    const width = Math.max(1, Math.round(bitmap.width * scale));
    const height = Math.max(1, Math.round(bitmap.height * scale));
    const canvas = new OffscreenCanvas(width, height);
    const ctx = canvas.getContext("2d");
    if (!ctx) { self.postMessage({ blob: null }); return; }
    ctx.drawImage(bitmap, 0, 0, width, height);
    const blob = await canvas.convertToBlob({ type: "image/jpeg", quality });
    self.postMessage({ blob });
  } catch {
    self.postMessage({ blob: null });
  } finally {
    if (bitmap && bitmap.close) bitmap.close();
  }
};
`;

async function compressInWorker(file: File): Promise<Blob | null> {
  if (
    typeof Worker === "undefined" ||
    typeof OffscreenCanvas === "undefined" ||
    typeof URL.createObjectURL !== "function"
  ) {
    return null;
  }
  const workerUrl = URL.createObjectURL(
    new Blob([WORKER_SCRIPT], { type: "text/javascript" }),
  );
  const worker = new Worker(workerUrl);
  try {
    return await new Promise<Blob | null>((resolve) => {
      worker.onmessage = (event: MessageEvent<{ blob: Blob | null }>) =>
        resolve(event.data?.blob ?? null);
      worker.onerror = () => resolve(null);
      worker.postMessage({
        file,
        maxEdge: RECEIPT_MAX_EDGE_PX,
        quality: RECEIPT_JPEG_QUALITY,
      });
    });
  } finally {
    worker.terminate();
    URL.revokeObjectURL(workerUrl);
  }
}

/**
 * Compresses large JPEG/PNG receipt images before upload using an OffscreenCanvas
 * Web Worker when available to avoid blocking the main thread (INP), falling back
 * to main-thread canvas when unavailable.
 */
export async function compressReceiptFile(file: File): Promise<File> {
  if (file.type !== "image/jpeg" && file.type !== "image/png") {
    return file;
  }
  if (file.type === "image/png" && file.size < PNG_REENCODE_THRESHOLD_BYTES) {
    return file;
  }

  const workerBlob = await compressInWorker(file);
  if (workerBlob && workerBlob.size < file.size) {
    return new File([workerBlob], toJpegFilename(file.name), {
      type: "image/jpeg",
      lastModified: file.lastModified,
    });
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
