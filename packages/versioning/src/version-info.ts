import type {
  ApiVersionIdentity,
  ApiVersionMetadata,
  SystemInfoClipboardPayload,
  WebVersionIdentity,
  WebVersionMetadata,
} from "./types";

export function toPersianDigits(value: string | number): string {
  const str = String(value);
  const persianMap: Record<string, string> = {
    "0": "۰",
    "1": "۱",
    "2": "۲",
    "3": "۳",
    "4": "۴",
    "5": "۵",
    "6": "۶",
    "7": "۷",
    "8": "۸",
    "9": "۹",
  };
  return str.replace(/[0-9]/g, (w) => persianMap[w] ?? w);
}

export function formatVisibleVersion(
  version: string,
  persianize = true,
): string {
  if (!version) return "";
  return persianize ? toPersianDigits(version) : version;
}

/**
 * Formats an ISO build timestamp for display in UTC. Returns "" when the
 * value is empty, unparseable, or the 1970 epoch placeholder.
 */
export function formatBuildTime(iso: string, locale = "en-US"): string {
  const trimmed = iso.trim();
  if (!trimmed) return "";
  const date = new Date(trimmed);
  if (Number.isNaN(date.getTime()) || date.getTime() === 0) return "";
  if (locale.startsWith("fa")) {
    const parts = new Intl.DateTimeFormat("fa-IR-u-ca-persian", {
      day: "numeric",
      month: "long",
      hour: "2-digit",
      minute: "2-digit",
      hourCycle: "h23",
      timeZone: "Asia/Tehran",
    }).formatToParts(date);
    const part = (type: string) =>
      parts.find((p) => p.type === type)?.value ?? "";
    return `${part("day")} ${part("month")} ساعت ${part("hour")}:${part("minute")}`;
  }
  return `${new Intl.DateTimeFormat(locale, {
    dateStyle: "medium",
    timeStyle: "short",
    timeZone: "UTC",
    calendar: "gregory",
  }).format(date)} UTC`;
}

export async function fetchApiVersion(
  url = "/api/v1/meta/version",
  signal?: AbortSignal,
): Promise<ApiVersionMetadata> {
  try {
    const res = await fetch(url, { signal });
    if (!res.ok) return { status: "unavailable" };
    const data = (await res.json()) as Partial<ApiVersionIdentity>;
    if (data?.service === "api" && data.version) {
      const environment =
        data.environment === "production" ||
        data.environment === "staging" ||
        data.environment === "development"
          ? data.environment
          : "development";
      return {
        status: "available",
        identity: {
          service: "api",
          version: String(data.version),
          buildId: String(data.buildId ?? "unknown"),
          builtAt: String(data.builtAt ?? ""),
          environment,
          contractVersion: String(data.contractVersion ?? "1.0.0"),
        },
      };
    }
    return { status: "unavailable" };
  } catch {
    return { status: "unavailable" };
  }
}

/**
 * Fetches the web server's own identity (the bundle the server is serving).
 * Never throws: any error or unexpected shape yields `unavailable`.
 */
export async function fetchWebVersion(
  url = "/api/web-version",
  signal?: AbortSignal,
): Promise<WebVersionMetadata> {
  try {
    const res = await fetch(url, {
      signal,
      cache: "no-store",
      headers: { Accept: "application/json" },
    });
    if (!res.ok) return { status: "unavailable" };
    const data = (await res.json()) as Partial<WebVersionIdentity>;
    if (
      data?.service === "web" &&
      typeof data.buildId === "string" &&
      data.buildId !== "" &&
      typeof data.version === "string" &&
      data.version !== ""
    ) {
      const environment =
        data.environment === "production" ||
        data.environment === "staging" ||
        data.environment === "development"
          ? data.environment
          : "development";
      return {
        status: "available",
        identity: {
          service: "web",
          version: data.version,
          buildId: data.buildId,
          builtAt: String(data.builtAt ?? ""),
          environment,
        },
      };
    }
    return { status: "unavailable" };
  } catch {
    return { status: "unavailable" };
  }
}

export function buildSystemInfoClipboardJson(
  web: WebVersionIdentity,
  api?: ApiVersionMetadata,
): string {
  const payload: SystemInfoClipboardPayload = {
    environment: web.environment,
    timestamp: new Date().toISOString(),
    web: {
      version: web.version,
      buildId: web.buildId,
      builtAt: web.builtAt,
    },
    ...(api?.status === "available"
      ? {
          api: {
            version: api.identity.version,
            buildId: api.identity.buildId,
            builtAt: api.identity.builtAt,
            contractVersion: api.identity.contractVersion,
          },
        }
      : {}),
  };
  return JSON.stringify(payload, null, 2);
}
