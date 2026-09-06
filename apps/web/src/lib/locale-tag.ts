import type { Locale } from "@/i18n";

/** Map Fryto locale codes to BCP 47 tags for Intl / DataValue. */
export function localeToBcp47(locale: Locale): string {
  return locale === "fa" ? "fa-IR" : "en-US";
}
