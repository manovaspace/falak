import { en, type Messages } from "./messages/en";
import { fa } from "./messages/fa";

export type Locale = "en" | "fa";

export const LOCALES: Locale[] = ["en", "fa"];

export const LOCALE_STORAGE_KEY = "fryto-ops.locale";

export const messagesByLocale: Record<Locale, Messages> = { en, fa };

type Join<K, P> = K extends string | number
  ? P extends string | number
    ? `${K}${"" extends P ? "" : "."}${P}`
    : never
  : never;

type Paths<T> = T extends string
  ? ""
  : {
      [K in keyof T & string]: T[K] extends string ? K : Join<K, Paths<T[K]>>;
    }[keyof T & string];

export type MessageKey = Paths<Messages>;

function getPath(obj: unknown, path: string): string | undefined {
  let cur: unknown = obj;
  for (const part of path.split(".")) {
    if (cur === null || typeof cur !== "object") return undefined;
    cur = (cur as Record<string, unknown>)[part];
  }
  return typeof cur === "string" ? cur : undefined;
}

export function translate(
  locale: Locale,
  key: MessageKey,
  vars?: Record<string, string | number>,
): string {
  const raw = getPath(messagesByLocale[locale], key) ?? getPath(en, key) ?? key;
  if (!vars) return raw;
  return raw.replace(/\{(\w+)\}/g, (_, name: string) =>
    vars[name] !== undefined ? String(vars[name]) : `{${name}}`,
  );
}

export function isLocale(value: string): value is Locale {
  return value === "en" || value === "fa";
}

export function localeDir(locale: Locale): "ltr" | "rtl" {
  return locale === "fa" ? "rtl" : "ltr";
}

export { CATEGORY_KEYS } from "./category-keys";
export { displayItemName } from "./item-name";
export { UNIT_KEYS } from "./unit-keys";
