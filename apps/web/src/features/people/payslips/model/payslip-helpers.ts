import { apiErrorCode, OpsApiError } from "@falak/core";
import type { Payslip, PayslipLine } from "@falak/core/api/generated";
import type { MessageKey } from "../../../../lib/i18n";

export type PayslipStatusTone =
  | "default"
  | "success"
  | "danger"
  | "neutral"
  | "warning";

const JALALI_MONTH_KEYS: readonly MessageKey[] = [
  "payslipsMonth1",
  "payslipsMonth2",
  "payslipsMonth3",
  "payslipsMonth4",
  "payslipsMonth5",
  "payslipsMonth6",
  "payslipsMonth7",
  "payslipsMonth8",
  "payslipsMonth9",
  "payslipsMonth10",
  "payslipsMonth11",
  "payslipsMonth12",
];

export type JalaliPeriodOption = {
  value: string;
  monthKey: MessageKey;
  year: number;
};

/** Generate `count` Jalali YYYY-MM options going backwards from `currentPeriod`. */
export function jalaliPeriodOptions(
  currentPeriod: string,
  count = 24,
): JalaliPeriodOption[] {
  const match = /^(\d{4})-(\d{2})$/.exec(currentPeriod);
  let year = match ? Number(match[1]) : 1405;
  let month = match ? Number(match[2]) : 1;
  if (month < 1 || month > 12) month = 1;

  const options: JalaliPeriodOption[] = [];
  for (let i = 0; i < count; i += 1) {
    const value = `${String(year).padStart(4, "0")}-${String(month).padStart(2, "0")}`;
    const monthKey = JALALI_MONTH_KEYS[month - 1] ?? "payslipsMonth1";
    options.push({ value, monthKey, year });
    month -= 1;
    if (month === 0) {
      month = 12;
      year -= 1;
    }
  }
  return options;
}

/**
 * Cash to pay in Rial minor units: `net_minor_units - advance_settlement_minor_units`,
 * computed with BigInt integer arithmetic (never floating point).
 */
export function cashToPayMinorUnits(
  netMinorUnits: string,
  advanceSettlementMinorUnits: string,
): string {
  const net = BigInt(netMinorUnits || "0");
  const advance = BigInt(advanceSettlementMinorUnits || "0");
  const diff = net - advance;
  return (diff > 0n ? diff : 0n).toString();
}

export function payslipStatusTone(
  status: Payslip["status"],
): PayslipStatusTone {
  switch (status) {
    case "draft":
      return "neutral";
    case "approved":
      return "warning";
    case "paid":
      return "success";
    case "void":
      return "danger";
  }
}

export function payslipStatusLabelKey(status: Payslip["status"]): MessageKey {
  switch (status) {
    case "draft":
      return "payslipsStatusDraft";
    case "approved":
      return "payslipsStatusApproved";
    case "paid":
      return "payslipsStatusPaid";
    case "void":
      return "payslipsStatusVoid";
  }
}

export function payslipLineKindLabelKey(kind: PayslipLine["kind"]): MessageKey {
  switch (kind) {
    case "base":
      return "payslipsLineBase";
    case "allowance":
      return "payslipsLineAllowance";
    case "work":
      return "payslipsLineWork";
    case "kpi_bonus":
      return "payslipsLineKpi";
    case "deduction":
      return "payslipsLineDeduction";
  }
}

export type FractionalTomanItem = {
  employeeId: string;
  employeeName: string;
  field: string;
  amount: string;
};

/** Extract structured items from a 422 `fractional_toman` error response. */
export function extractFractionalItems(error: unknown): FractionalTomanItem[] {
  if (!(error instanceof OpsApiError)) return [];
  const rawItems = error.details?.items;
  if (!Array.isArray(rawItems)) return [];
  return rawItems.map((item) => {
    const record =
      item && typeof item === "object" ? (item as Record<string, unknown>) : {};
    return {
      employeeId:
        typeof record.employee_id === "string" ? record.employee_id : "",
      employeeName:
        typeof record.employee_name === "string" ? record.employee_name : "",
      field: typeof record.field === "string" ? record.field : "",
      amount:
        typeof record.amount === "string" || typeof record.amount === "number"
          ? String(record.amount)
          : typeof record.amount_minor_units === "string"
            ? record.amount_minor_units
            : "",
    };
  });
}

/** Map payslip API error codes to localized copy keys. */
export function payslipErrorMessageKey(error: unknown): MessageKey | null {
  const code = apiErrorCode(error);
  switch (code) {
    case "fractional_toman":
      return "payslipsRefusedFractional";
    case "work_blocked":
      return "payslipsRefusedWorkBlocked";
    case "version_conflict":
      return "payslipsRefusedVersion";
    case "not_draft":
      return "payslipsRefusedNotDraft";
    case "not_voidable":
      return "payslipsRefusedNotVoidable";
    case "not_approved":
      return "payslipsRefusedNotApproved";
    case "net_not_payable":
      return "payslipsRefusedNetNotPayable";
    default:
      return null;
  }
}
