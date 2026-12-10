import type {
  AssetAcquisition,
  AssetCountLine,
  AssetDisposalKind,
  AssetOwnership,
  AssetStatus,
} from "@falak/core/api/generated";
import type { Locale } from "../../../lib/i18n";
import { toLatinNumerals } from "../../../shared/numerals";

export const ASSET_PAGE_SIZE = 50;

export const ASSET_STATUSES: readonly AssetStatus[] = [
  "in_service",
  "in_repair",
  "idle",
  "disposed",
  "lost",
];

export const ASSET_OWNERSHIPS: readonly AssetOwnership[] = [
  "owned",
  "leased",
  "landlord",
  "owner_lent",
];

export const ASSET_ACQUISITIONS: readonly AssetAcquisition[] = [
  "purchase",
  "opening",
  "owner_contribution",
  "donation",
  "found",
];

export const ASSET_DISPOSAL_KINDS: readonly AssetDisposalKind[] = [
  "sale",
  "scrap",
  "donation",
  "return_to_supplier",
  "write_off",
];

export const COUNT_LINE_RESULTS: readonly AssetCountLine["result"][] = [
  "found",
  "missing",
  "damaged",
  "wrong_location",
  "unexpected",
];

const ALLOWED_TRANSITIONS: Readonly<
  Record<AssetStatus, readonly AssetStatus[]>
> = {
  in_service: ["in_repair", "idle", "disposed", "lost"],
  in_repair: ["in_service", "disposed"],
  idle: ["in_service", "disposed"],
  lost: ["in_service", "disposed"],
  disposed: [],
};

export function allowedNextStatuses(
  current: AssetStatus,
  canWrite: boolean,
  canDispose: boolean,
): AssetStatus[] {
  return ALLOWED_TRANSITIONS[current].filter((next) =>
    next === "disposed" ? canDispose : canWrite,
  );
}

/** Formats YYYY-MM-DD in Asia/Tehran Jalali (fa) or Gregorian (en). */
export function formatAssetDate(dateStr: string, locale: Locale): string {
  const parsed = new Date(`${dateStr}T12:00:00Z`);
  if (Number.isNaN(parsed.getTime())) return dateStr;
  return new Intl.DateTimeFormat(
    locale === "fa" ? "fa-IR-u-ca-persian" : "en-US",
    {
      timeZone: "Asia/Tehran",
      year: "numeric",
      month: "short",
      day: "numeric",
    },
  ).format(parsed);
}

/** Whole Toman string -> integer minor units (rials), or null when blank/invalid. */
export function parseTomanInputToMinorUnits(raw: string): number | null {
  const cleaned = toLatinNumerals(raw).replaceAll(",", "").trim();
  if (!cleaned) return null;
  if (!/^\d+$/.test(cleaned)) return Number.NaN;
  const toman = Number(cleaned);
  if (!Number.isSafeInteger(toman) || toman < 0) return Number.NaN;
  return toman * 10;
}

export function extractTagCode(raw: string): string {
  const trimmed = raw.trim();
  if (trimmed.startsWith("{")) {
    try {
      const parsed = JSON.parse(trimmed) as { code?: unknown };
      if (typeof parsed.code === "string" && parsed.code.trim()) {
        return parsed.code.trim();
      }
    } catch {
      // treat as plain code
    }
  }
  return trimmed;
}

export function todayGregorian(): string {
  return new Date().toLocaleDateString("en-CA", { timeZone: "Asia/Tehran" });
}

export * from "./forms";
export * from "./labels";
