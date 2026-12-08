import { apiErrorCode, OpsApiError } from "@falak/core";
import type { MessageKey } from "../../../../lib/i18n";

function normalizeWholeDigits(raw: string): string | null {
  const normalized = raw
    .trim()
    .replaceAll(",", "")
    .replaceAll("\u066c", "")
    .replace(/[\u06f0-\u06f9]/g, (d) => String(d.charCodeAt(0) - 0x06f0));
  if (!/^\d+$/.test(normalized)) return null;
  return normalized;
}

/** Parse whole Toman > 0 into Rial minor units (`Toman * 10`). Refuses decimals and <= 0. */
export function parseWholeTomanPositiveMinorUnits(raw: string): string | null {
  const normalized = normalizeWholeDigits(raw);
  if (!normalized) return null;
  const toman = BigInt(normalized);
  if (toman <= 0n) return null;
  return (toman * 10n).toString();
}

/** Parse whole Toman >= 0 into Rial minor units (`Toman * 10`). Refuses decimals and < 0. */
export function parseWholeTomanZeroOrMoreMinorUnits(
  raw: string,
): string | null {
  const normalized = normalizeWholeDigits(raw);
  if (!normalized) return null;
  const toman = BigInt(normalized);
  return (toman * 10n).toString();
}

/** Check that settlement minor units do not exceed payslip net minor units. */
export function validateSettlementMinorUnits(
  settlementMinorUnits: string,
  netMinorUnits: string,
): "above_net" | null {
  const settlement = BigInt(settlementMinorUnits || "0");
  const net = BigInt(netMinorUnits || "0");
  if (settlement > net) return "above_net";
  return null;
}

/** Map advance and settlement API error codes to localized copy keys. */
export function advanceErrorKey(error: unknown): MessageKey | null {
  const code = apiErrorCode(error);
  switch (code) {
    case "invalid_amount":
    case "fractional_toman":
      return "advanceAmountRule";
    case "invalid_id":
      return "advanceRefusedAccount";
    case "invalid_people_record":
      return "advanceRefusedNotStaff";
    case "invalid_date":
      return "advanceRefusedDate";
    case "amount_limit_exceeded":
      return "advanceRefusedAmountLimit";
    case "forbidden":
      return "advanceRefusedForbidden";
    case "period_closed":
      return "entryPeriodClosedError";
    case "advance_category_missing":
      return "advanceRefusedCategory";
    case "advance_settlement_exceeds_open":
      return "advanceSettlementExceedsOwed";
    case "payslip_not_draft":
      return "payslipsRefusedNotDraft";
    case "version_conflict":
      return "payslipsRefusedVersion";
    case "conflict":
      if (
        error instanceof OpsApiError &&
        error.message.toLowerCase().includes("category")
      ) {
        return "advanceRefusedCategory";
      }
      return "advanceSettlementExceedsOwed";
    default:
      return null;
  }
}
