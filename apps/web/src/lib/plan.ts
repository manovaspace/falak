import type { Locale } from "./i18n";

/** The plan the active organization is subscribed to, as the session names it. */
export type SessionPlan = {
  key: string;
  nameFa: string;
  nameEn: string;
};

/** Read the session's plan defensively; a missing or malformed plan is null. */
export function parseSessionPlan(value: unknown): SessionPlan | null {
  if (typeof value !== "object" || value === null) return null;
  const source = value as Record<string, unknown>;
  const key = typeof source.key === "string" ? source.key.trim() : "";
  if (!key) return null;
  return {
    key,
    nameFa: typeof source.name_fa === "string" ? source.name_fa.trim() : "",
    nameEn: typeof source.name_en === "string" ? source.name_en.trim() : "",
  };
}

/** The plan's name in the reader's language, falling back to the other one. */
export function planName(
  plan: SessionPlan | null | undefined,
  locale: Locale,
): string | null {
  if (!plan) return null;
  const preferred = locale === "fa" ? plan.nameFa : plan.nameEn;
  const fallback = locale === "fa" ? plan.nameEn : plan.nameFa;
  return preferred || fallback || null;
}
