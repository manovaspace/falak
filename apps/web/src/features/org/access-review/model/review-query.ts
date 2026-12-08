import type { RoleAssignmentScope } from "@falak/core/api/generated";
import type { Locale, MessageKey } from "../../../../lib/i18n";

export type AccessReviewMode = "permission" | "member";
export type ScopeFilter = "" | "org" | "site" | "location";

export type AccessReviewUrlState = {
  mode: AccessReviewMode;
  permission: string;
  scopeType: ScopeFilter;
  scopeId: string;
  subject: string;
};

export function reviewStateFromSearch(search: string): AccessReviewUrlState {
  const params = new URLSearchParams(search);
  const rawMode = params.get("mode");
  const mode: AccessReviewMode = rawMode === "member" ? "member" : "permission";
  const rawScope = params.get("scope_type");
  const scopeType: ScopeFilter =
    rawScope === "org" || rawScope === "site" || rawScope === "location"
      ? rawScope
      : "";
  return {
    mode,
    permission: params.get("permission") ?? "",
    scopeType,
    scopeId: params.get("scope_id") ?? "",
    subject: params.get("subject") ?? "",
  };
}

export function buildReviewSearch(
  state: AccessReviewUrlState,
): URLSearchParams {
  const params = new URLSearchParams();
  if (state.mode !== "permission") {
    params.set("mode", state.mode);
  }
  if (state.mode === "permission") {
    if (state.permission) params.set("permission", state.permission);
    if (state.scopeType) params.set("scope_type", state.scopeType);
    if (state.scopeId) params.set("scope_id", state.scopeId);
  } else if (state.subject) {
    params.set("subject", state.subject);
  }
  return params;
}

export function scopeLabelKey(scopeType?: string): MessageKey {
  switch (scopeType) {
    case "site":
      return "accessReviewScopeSite";
    case "location":
      return "accessReviewScopeLocation";
    default:
      return "accessReviewScopeOrg";
  }
}

export function formatReviewScope(
  scope: RoleAssignmentScope | undefined,
  t: (key: MessageKey) => string,
  siteNames: ReadonlyMap<string, string>,
): string {
  if (!scope) {
    return t("accessReviewScopeOrg");
  }
  const kind = t(scopeLabelKey(scope.type));
  const label = scope.id ? (siteNames.get(scope.id) ?? scope.id) : "";
  return label ? `${kind}: ${label}` : kind;
}

export function formatReviewExpiry(
  expiresAt: string | undefined,
  locale: Locale,
  localizeDigits: (s: string) => string,
  noExpiryLabel: string,
): string {
  if (!expiresAt) return noExpiryLabel;
  const instant = new Date(expiresAt);
  if (Number.isNaN(instant.getTime())) return expiresAt;
  const formatted = new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    {
      year: "numeric",
      month: "short",
      day: "numeric",
      timeZone: "Asia/Tehran",
    },
  ).format(instant);
  return locale === "fa" ? localizeDigits(formatted) : formatted;
}

export function formatAmountLimitToman(
  minorUnits: number | undefined,
  locale: Locale,
  localizeDigits: (s: string) => string,
  tomanLabel: string,
): string {
  if (minorUnits === undefined || minorUnits === null) return "—";
  const tomans = Math.trunc(minorUnits / 10);
  const formatted = tomans.toLocaleString("en-US");
  const localized = locale === "fa" ? localizeDigits(formatted) : formatted;
  return `${localized} ${tomanLabel}`;
}

export function memberStatusLabelKey(status: string): MessageKey {
  switch (status) {
    case "suspended":
      return "accessReviewStatusSuspended";
    case "removed":
      return "accessReviewStatusRemoved";
    case "disabled":
      return "accessReviewStatusDisabled";
    default:
      return "accessReviewStatusActive";
  }
}

export function memberStatusTone(
  status: string,
): "success" | "warning" | "danger" | "neutral" {
  switch (status) {
    case "active":
      return "success";
    case "suspended":
      return "warning";
    case "removed":
    case "disabled":
      return "danger";
    default:
      return "neutral";
  }
}
