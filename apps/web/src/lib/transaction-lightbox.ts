/** What the transaction lightbox shows: a spinner, the picture, or a retryable error. */
export type LightboxView =
  | { kind: "loading" }
  | { kind: "ready"; url: string }
  | { kind: "error" };

/**
 * Picks the lightbox view. A failed download or a picture the browser cannot
 * decode is an error, so a failure never leaves the spinner running. The
 * picture is ready only once it has loaded; until then the view is loading.
 */
export function lightboxView(input: {
  url?: string;
  failed: boolean;
  imageLoaded: boolean;
  imageBroken: boolean;
}): LightboxView {
  if (input.failed || input.imageBroken) return { kind: "error" };
  if (input.url && input.imageLoaded) return { kind: "ready", url: input.url };
  return { kind: "loading" };
}
