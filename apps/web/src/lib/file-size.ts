import type { Locale, MessageKey } from "./i18n";

/**
 * Human-readable file size. Persian output uses Persian numerals and units so
 * transactions read the same way as every other number in the app.
 */
export function formatFileSize(
  bytes: number,
  locale: Locale,
  localizeDigits: (value: string) => string,
  t: (key: MessageKey) => string,
): string {
  if (locale === "fa") {
    if (bytes < 1024)
      return `${localizeDigits(String(bytes))} ${t("fileSizeBytes")}`;
    if (bytes < 1024 * 1024) {
      return `${localizeDigits(String(Math.round(bytes / 1024)))} ${t("fileSizeKilobytes")}`;
    }
    return `${localizeDigits((bytes / (1024 * 1024)).toFixed(1))} ${t("planUnitMb")}`;
  }
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
