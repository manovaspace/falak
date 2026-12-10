import type {
  Asset,
  AssetAcquisition,
  AssetClass,
  AssetClassInput,
  AssetCreateInput,
  AssetDisposalKind,
  AssetOwnership,
  AssetStatus,
  AssetStatusInput,
} from "@falak/core/api/generated";
import type { MessageKey } from "../../../lib/i18n";
import { toLatinNumerals } from "../../../shared/numerals";
import { parseTomanInputToMinorUnits } from "./assets";

export type AssetFormValues = {
  classId: string;
  code: string;
  name: string;
  siteId: string;
  brand: string;
  model: string;
  serial: string;
  locationLabel: string;
  custodianPartyId: string;
  ownership: AssetOwnership;
  acquiredOn: string;
  acquisition: AssetAcquisition;
  costToman: string;
  quantity: string;
  warrantyUntil: string;
  insuredUntil: string;
  insuranceRef: string;
  notes: string;
};

export function emptyAssetForm(defaultDate: string): AssetFormValues {
  return {
    classId: "",
    code: "",
    name: "",
    siteId: "",
    brand: "",
    model: "",
    serial: "",
    locationLabel: "",
    custodianPartyId: "",
    ownership: "owned",
    acquiredOn: defaultDate,
    acquisition: "purchase",
    costToman: "",
    quantity: "1",
    warrantyUntil: "",
    insuredUntil: "",
    insuranceRef: "",
    notes: "",
  };
}

export function assetToFormValues(asset: Asset): AssetFormValues {
  return {
    classId: asset.class_id,
    code: asset.code,
    name: asset.name,
    siteId: asset.site_id,
    brand: asset.brand ?? "",
    model: asset.model ?? "",
    serial: asset.serial ?? "",
    locationLabel: asset.location_label ?? "",
    custodianPartyId: asset.custodian_party_id ?? "",
    ownership: asset.ownership,
    acquiredOn: asset.acquired_on,
    acquisition: asset.acquisition,
    costToman:
      asset.cost_minor_units !== undefined && asset.cost_minor_units !== null
        ? String(Math.round(asset.cost_minor_units / 10))
        : "",
    quantity: String(asset.quantity),
    warrantyUntil: asset.warranty_until ?? "",
    insuredUntil: asset.insured_until ?? "",
    insuranceRef: asset.insurance_ref ?? "",
    notes: asset.notes ?? "",
  };
}

export type AssetFormErrors = Partial<
  Record<keyof AssetFormValues, MessageKey>
>;

export function validateAssetForm(
  values: AssetFormValues,
  options: { requireSite?: boolean; checkCost?: boolean } = {},
): AssetFormErrors {
  const errors: AssetFormErrors = {};
  if (!values.classId) errors.classId = "assetsValidationRequired";
  if (options.requireSite !== false && !values.siteId) {
    errors.siteId = "assetsValidationRequired";
  }
  const codeLen = [...values.code.trim()].length;
  if (codeLen < 1 || codeLen > 40) errors.code = "assetsValidationCodeLength";
  const nameLen = [...values.name.trim()].length;
  if (nameLen < 1 || nameLen > 160) errors.name = "assetsValidationNameLength";
  if (!values.acquiredOn) errors.acquiredOn = "assetsValidationRequired";

  const qtyRaw = toLatinNumerals(values.quantity).trim();
  const qty = Number(qtyRaw);
  if (!/^\d+$/.test(qtyRaw) || !Number.isInteger(qty) || qty < 1) {
    errors.quantity = "assetsValidationQuantity";
  } else if (
    qty > 1 &&
    (values.serial.trim() !== "" ||
      values.custodianPartyId !== "" ||
      values.warrantyUntil !== "")
  ) {
    errors.quantity = "assetsValidationSingleUnit";
  }

  if (options.checkCost && values.costToman.trim() !== "") {
    const minor = parseTomanInputToMinorUnits(values.costToman);
    if (minor === null || Number.isNaN(minor)) {
      errors.costToman = "assetsValidationCost";
    }
  }
  return errors;
}

export function buildCreateAssetInput(
  values: AssetFormValues,
  canCost: boolean,
): AssetCreateInput {
  const minor = canCost ? parseTomanInputToMinorUnits(values.costToman) : null;
  const qty = Number(toLatinNumerals(values.quantity).trim()) || 1;
  return {
    class_id: values.classId,
    code: values.code.trim(),
    name: values.name.trim(),
    site_id: values.siteId,
    ownership: values.ownership,
    acquired_on: values.acquiredOn,
    acquisition: values.acquisition,
    quantity: qty,
    ...(values.brand.trim() ? { brand: values.brand.trim() } : {}),
    ...(values.model.trim() ? { model: values.model.trim() } : {}),
    ...(values.serial.trim() ? { serial: values.serial.trim() } : {}),
    ...(values.locationLabel.trim()
      ? { location_label: values.locationLabel.trim() }
      : {}),
    ...(values.custodianPartyId
      ? { custodian_party_id: values.custodianPartyId }
      : {}),
    ...(minor !== null && !Number.isNaN(minor)
      ? { cost_minor_units: minor }
      : {}),
    ...(values.warrantyUntil ? { warranty_until: values.warrantyUntil } : {}),
    ...(values.insuredUntil ? { insured_until: values.insuredUntil } : {}),
    ...(values.insuranceRef.trim()
      ? { insurance_ref: values.insuranceRef.trim() }
      : {}),
    ...(values.notes.trim() ? { notes: values.notes.trim() } : {}),
  };
}

export type ClassFormValues = {
  name: string;
  depreciationMethod: "none" | "straight_line";
  usefulLifeMonths: string;
  residualPercent: string;
  serviceIntervalDays: string;
  isActive: boolean;
};

export function emptyClassForm(editing?: AssetClass | null): ClassFormValues {
  if (!editing) {
    return {
      name: "",
      depreciationMethod: "none",
      usefulLifeMonths: "",
      residualPercent: "",
      serviceIntervalDays: "",
      isActive: true,
    };
  }
  return {
    name: editing.name,
    depreciationMethod: editing.depreciation_method,
    usefulLifeMonths:
      editing.useful_life_months != null
        ? String(editing.useful_life_months)
        : "",
    residualPercent:
      editing.residual_percent != null ? String(editing.residual_percent) : "",
    serviceIntervalDays:
      editing.service_interval_days != null
        ? String(editing.service_interval_days)
        : "",
    isActive: editing.is_active,
  };
}

export function validateClassForm(
  values: ClassFormValues,
): Partial<Record<keyof ClassFormValues, MessageKey>> {
  const errors: Partial<Record<keyof ClassFormValues, MessageKey>> = {};
  const nameLen = [...values.name.trim()].length;
  if (nameLen < 1 || nameLen > 120) {
    errors.name = "assetsClassValidationName";
  }
  const intInRange = (raw: string, min: number, max: number) => {
    const trimmed = toLatinNumerals(raw).trim();
    if (!trimmed) return true;
    if (!/^\d+$/.test(trimmed)) return false;
    const n = Number(trimmed);
    return Number.isInteger(n) && n >= min && n <= max;
  };
  if (!intInRange(values.usefulLifeMonths, 1, 1200)) {
    errors.usefulLifeMonths = "assetsClassValidationLife";
  }
  if (!intInRange(values.residualPercent, 0, 100)) {
    errors.residualPercent = "assetsClassValidationResidual";
  }
  if (!intInRange(values.serviceIntervalDays, 1, 36500)) {
    errors.serviceIntervalDays = "assetsClassValidationService";
  }
  return errors;
}

export function buildClassInput(values: ClassFormValues): AssetClassInput {
  const optInt = (raw: string): number | undefined => {
    const t = toLatinNumerals(raw).trim();
    return t ? Number(t) : undefined;
  };
  return {
    name: values.name.trim(),
    depreciation_method: values.depreciationMethod,
    useful_life_months: optInt(values.usefulLifeMonths),
    residual_percent: optInt(values.residualPercent),
    service_interval_days: optInt(values.serviceIntervalDays),
    is_active: values.isActive,
  };
}

export function buildStatusInput(params: {
  toStatus: AssetStatus;
  disposalKind?: AssetDisposalKind;
  saleAmountToman?: string;
  buyerPartyId?: string;
  note?: string;
  expectedVersion?: number;
}): AssetStatusInput {
  const body: AssetStatusInput = {
    to_status: params.toStatus,
    ...(params.expectedVersion !== undefined
      ? { expected_version: params.expectedVersion }
      : {}),
    ...(params.note?.trim() ? { note: params.note.trim() } : {}),
  };
  if (params.toStatus === "disposed" && params.disposalKind) {
    body.disposal_kind = params.disposalKind;
    if (params.disposalKind === "sale") {
      const minor = parseTomanInputToMinorUnits(params.saleAmountToman ?? "");
      if (minor !== null && !Number.isNaN(minor)) {
        body.sale_amount_minor_units = String(minor);
      }
      if (params.buyerPartyId) {
        body.buyer_party_id = params.buyerPartyId;
      }
    }
  }
  return body;
}
