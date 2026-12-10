import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Asset } from "@falak/core/api/generated";
import {
  allowedNextStatuses,
  assetToFormValues,
  buildClassInput,
  buildCreateAssetInput,
  buildStatusInput,
  emptyAssetForm,
  emptyClassForm,
  extractTagCode,
  parseTomanInputToMinorUnits,
  validateAssetForm,
  validateClassForm,
} from "./assets";
import {
  buildClassPatchInput,
  buildPatchAssetInput,
  parseAssetStatus,
  parseAssetsTab,
} from "./patch";

describe("assets model helpers", () => {
  it("computes allowed lifecycle transitions gated by write and dispose permissions", () => {
    assert.deepEqual(allowedNextStatuses("in_service", false, false), []);
    assert.deepEqual(allowedNextStatuses("in_service", true, false), [
      "in_repair",
      "idle",
      "lost",
    ]);
    assert.deepEqual(allowedNextStatuses("in_service", false, true), [
      "disposed",
    ]);
    assert.deepEqual(allowedNextStatuses("in_service", true, true), [
      "in_repair",
      "idle",
      "disposed",
      "lost",
    ]);
    assert.deepEqual(allowedNextStatuses("disposed", true, true), []);
  });

  it("enforces single-unit rule when quantity > 1 with serial, custodian, or warranty", () => {
    const base = {
      ...emptyAssetForm("2026-12-10"),
      classId: "cls-1",
      siteId: "site-1",
      code: "AST-10",
      name: "Oven",
      quantity: "2",
    };
    assert.deepEqual(validateAssetForm(base), {});
    assert.equal(
      validateAssetForm({ ...base, serial: "SN-1" }).quantity,
      "assetsValidationSingleUnit",
    );
    assert.equal(
      validateAssetForm({ ...base, custodianPartyId: "p-1" }).quantity,
      "assetsValidationSingleUnit",
    );
    assert.equal(
      validateAssetForm({ ...base, warrantyUntil: "2027-12-10" }).quantity,
      "assetsValidationSingleUnit",
    );
  });

  it("omits cost from create/patch payloads without assets.cost.read and sends explicit null on patch clear", () => {
    const form = {
      ...emptyAssetForm("2026-12-10"),
      classId: "cls-1",
      siteId: "site-1",
      code: "AST-11",
      name: "Freezer",
      costToman: "1500000",
    };
    const withoutCost = buildCreateAssetInput(form, false);
    assert.equal(withoutCost.cost_minor_units, undefined);
    const withCost = buildCreateAssetInput(form, true);
    assert.equal(withCost.cost_minor_units, 15_000_000);

    const patchNoCost = buildPatchAssetInput(form, 3, "fix", false);
    assert.equal("cost_minor_units" in patchNoCost, false);
    assert.equal(patchNoCost.brand, null);
    assert.equal(patchNoCost.expected_version, 3);
    assert.equal(patchNoCost.note, "fix");

    const patchClearedCost = buildPatchAssetInput(
      { ...form, costToman: "" },
      3,
      "",
      true,
    );
    assert.equal(patchClearedCost.cost_minor_units, null);
  });

  it("validates asset classes and clears nullable fields on patch", () => {
    const bad = validateClassForm({
      ...emptyClassForm(),
      name: "",
      usefulLifeMonths: "2000",
      residualPercent: "120",
      serviceIntervalDays: "0",
    });
    assert.equal(bad.name, "assetsClassValidationName");
    assert.equal(bad.usefulLifeMonths, "assetsClassValidationLife");
    assert.equal(bad.residualPercent, "assetsClassValidationResidual");
    assert.equal(bad.serviceIntervalDays, "assetsClassValidationService");

    const created = buildClassInput({
      ...emptyClassForm(),
      name: "Refrigerators",
      depreciationMethod: "straight_line",
      usefulLifeMonths: "60",
      residualPercent: "10",
      serviceIntervalDays: "90",
    });
    assert.equal(created.useful_life_months, 60);

    const patched = buildClassPatchInput({
      ...emptyClassForm(),
      name: "Refrigerators",
    });
    assert.equal(patched.useful_life_months, null);
    assert.equal(patched.residual_percent, null);
    assert.equal(patched.service_interval_days, null);
  });

  it("builds disposal status payload with sale price in minor units", () => {
    const body = buildStatusInput({
      toStatus: "disposed",
      disposalKind: "sale",
      saleAmountToman: "2,500,000",
      buyerPartyId: "party-1",
      note: "Sold",
      expectedVersion: 2,
    });
    assert.equal(body.to_status, "disposed");
    assert.equal(body.disposal_kind, "sale");
    assert.equal(body.sale_amount_minor_units, "25000000");
    assert.equal(body.buyer_party_id, "party-1");
    assert.equal(body.expected_version, 2);
  });

  it("extracts tag code from raw string or JSON qr_payload", () => {
    assert.equal(extractTagCode("  AST-0042  "), "AST-0042");
    assert.equal(
      extractTagCode('{"code":"AST-0042","path":"/assets/a-1"}'),
      "AST-0042",
    );
  });

  it("parses Persian digits in Toman input and maps asset to form values", () => {
    assert.equal(parseTomanInputToMinorUnits("۱۲۵۰۰۰"), 1_250_000);
    assert.equal(Number.isNaN(parseTomanInputToMinorUnits("12.5")), true);
    const sample: Asset = {
      id: "a-1",
      class_id: "c-1",
      code: "AST-1",
      name: "Mixer",
      site_id: "s-1",
      ownership: "owned",
      acquired_on: "2026-12-01",
      acquisition: "purchase",
      cost_masked: true,
      quantity: 1,
      status: "in_service",
      status_at: "2026-12-01T00:00:00Z",
      version: 1,
    };
    assert.equal(assetToFormValues(sample).costToman, "");
    assert.equal(parseAssetsTab("drafts"), "drafts");
    assert.equal(parseAssetsTab("unknown"), "assets");
    assert.equal(parseAssetStatus("in_repair"), "in_repair");
    assert.equal(parseAssetStatus("bad"), "");
  });
});
