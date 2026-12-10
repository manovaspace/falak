import type {
  AssetClassPatch,
  AssetPatch,
  AssetStatus,
} from "@falak/core/api/generated";
import { toLatinNumerals } from "../../../shared/numerals";
import { ASSET_STATUSES, parseTomanInputToMinorUnits } from "./assets";
import type { AssetFormValues, ClassFormValues } from "./forms";

export type AssetPatchPayload = Omit<
  AssetPatch,
  | "brand"
  | "model"
  | "serial"
  | "cost_minor_units"
  | "warranty_until"
  | "insured_until"
  | "insurance_ref"
  | "notes"
> & {
  brand?: string | null;
  model?: string | null;
  serial?: string | null;
  cost_minor_units?: number | null;
  warranty_until?: string | null;
  insured_until?: string | null;
  insurance_ref?: string | null;
  notes?: string | null;
};

export type AssetClassPatchPayload = Omit<
  AssetClassPatch,
  "useful_life_months" | "residual_percent" | "service_interval_days"
> & {
  useful_life_months?: number | null;
  residual_percent?: number | null;
  service_interval_days?: number | null;
};

function nullableStr(raw: string): string | null {
  const trimmed = raw.trim();
  return trimmed === "" ? null : trimmed;
}

export function buildPatchAssetInput(
  values: AssetFormValues,
  expectedVersion: number,
  note: string,
  canCost: boolean,
): AssetPatchPayload {
  const qty = Number(toLatinNumerals(values.quantity).trim()) || 1;
  const body: AssetPatchPayload = {
    class_id: values.classId,
    code: values.code.trim(),
    name: values.name.trim(),
    ownership: values.ownership,
    acquired_on: values.acquiredOn,
    acquisition: values.acquisition,
    quantity: qty,
    brand: nullableStr(values.brand),
    model: nullableStr(values.model),
    serial: nullableStr(values.serial),
    warranty_until: values.warrantyUntil || null,
    insured_until: values.insuredUntil || null,
    insurance_ref: nullableStr(values.insuranceRef),
    notes: nullableStr(values.notes),
    expected_version: expectedVersion,
    ...(note.trim() ? { note: note.trim() } : {}),
  };
  if (canCost) {
    const minor = parseTomanInputToMinorUnits(values.costToman);
    body.cost_minor_units =
      minor === null || Number.isNaN(minor) ? null : minor;
  }
  return body;
}

export function buildClassPatchInput(
  values: ClassFormValues,
): AssetClassPatchPayload {
  const nullableInt = (raw: string): number | null => {
    const t = toLatinNumerals(raw).trim();
    return t === "" ? null : Number(t);
  };
  return {
    name: values.name.trim(),
    depreciation_method: values.depreciationMethod,
    useful_life_months: nullableInt(values.usefulLifeMonths),
    residual_percent: nullableInt(values.residualPercent),
    service_interval_days: nullableInt(values.serviceIntervalDays),
    is_active: values.isActive,
  };
}

export type AssetsTab = "assets" | "drafts" | "classes" | "reminders";

export function parseAssetsTab(raw: string | null): AssetsTab {
  if (
    raw === "drafts" ||
    raw === "classes" ||
    raw === "reminders" ||
    raw === "assets"
  ) {
    return raw;
  }
  return "assets";
}

export function parseAssetStatus(raw: string | null): AssetStatus | "" {
  if (raw && (ASSET_STATUSES as readonly string[]).includes(raw)) {
    return raw as AssetStatus;
  }
  return "";
}
