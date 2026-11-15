import type { Locale } from "./i18n";

/** Subscription state the API reports for an organization's plan. */
export type PlanState = "active" | "trial" | "suspended" | "expired";

const PLAN_STATES: readonly PlanState[] = [
  "active",
  "trial",
  "suspended",
  "expired",
];

/** The plan the active organization is subscribed to, as the session names it. */
export type SessionPlan = {
  key: string;
  nameFa: string;
  nameEn: string;
  /** Null when the session does not name a known state. */
  state: PlanState | null;
};

/** Read the session's plan defensively; a missing or malformed plan is null. */
export function parseSessionPlan(value: unknown): SessionPlan | null {
  if (typeof value !== "object" || value === null) return null;
  const source = value as Record<string, unknown>;
  const key = typeof source.key === "string" ? source.key.trim() : "";
  if (!key) return null;
  const state = PLAN_STATES.find((known) => known === source.state) ?? null;
  return {
    key,
    nameFa: typeof source.name_fa === "string" ? source.name_fa.trim() : "",
    nameEn: typeof source.name_en === "string" ? source.name_en.trim() : "",
    state,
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

/**
 * Which read-only notice the shell shows. Only a suspended or expired
 * subscription is read-only; active, trial, an unknown state, and a missing
 * plan (no subscription, or not signed in yet) show nothing.
 */
export function readOnlyNotice(
  plan: SessionPlan | null | undefined,
): "suspended" | "expired" | null {
  if (plan?.state === "suspended" || plan?.state === "expired") {
    return plan.state;
  }
  return null;
}
