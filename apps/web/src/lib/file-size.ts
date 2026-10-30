import type { Locale } from "./i18n";

/**
 * Human-readable file size. Persian output uses Persian numerals and units so
 * receipts read the same way as every other number in the app.
 */
export function formatFileSize(
  bytes: number,
  locale: Locale,
  localizeDigits: (value: string) => string,
): string {
  if (locale === "fa") {
    if (bytes < 1024) return `${localizeDigits(String(bytes))} بایت`;
    if (bytes < 1024 * 1024) {
      return `${localizeDigits(String(Math.round(bytes / 1024)))} کیلوبایت`;
    }
    return `${localizeDigits((bytes / (1024 * 1024)).toFixed(1))} مگابایت`;
  }
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
