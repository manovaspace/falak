import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { DEFAULT_BRAND_PRIMARY } from "../../../lib/branding/palette";
import { messages } from "../../../lib/i18n";
import { brandFormDefaults, brandFormSchema, toBrandInput } from "./brand-form";

describe("brandFormSchema", () => {
  it("rejects an invalid hex colour with brandInvalidColor", () => {
    const result = brandFormSchema.safeParse({
      name: "Fryto",
      primary: "not-a-color",
    });
    assert.equal(result.success, false);
    if (!result.success) {
      assert.equal(result.error.issues[0]?.message, "brandInvalidColor");
      assert.ok(Object.hasOwn(messages.en, "brandInvalidColor"));
    }
  });

  it("rejects a low-contrast colour with brandColorLowContrast", () => {
    const result = brandFormSchema.safeParse({
      name: "Fryto",
      primary: "#777777",
    });
    assert.equal(result.success, false);
    if (!result.success) {
      assert.equal(result.error.issues[0]?.message, "brandColorLowContrast");
      assert.ok(Object.hasOwn(messages.en, "brandColorLowContrast"));
    }
  });

  it("accepts a valid high-contrast colour", () => {
    const result = brandFormSchema.safeParse({
      name: "  Fryto  ",
      primary: "#b82132",
    });
    assert.equal(result.success, true);
  });
});

describe("brandFormDefaults and toBrandInput", () => {
  it("falls back to DEFAULT_BRAND_PRIMARY when branding is absent", () => {
    assert.deepEqual(brandFormDefaults(undefined), {
      name: "",
      primary: DEFAULT_BRAND_PRIMARY,
    });
  });

  it("trims display_name to null when blank and normalizes primary", () => {
    assert.deepEqual(toBrandInput({ name: "   ", primary: "#b82132" }), {
      display_name: null,
      primary: "#b82132",
      accent: null,
    });
    assert.deepEqual(toBrandInput({ name: " Fryto ", primary: " #B82132 " }), {
      display_name: "Fryto",
      primary: "#b82132",
      accent: null,
    });
    assert.equal(toBrandInput({ name: "Fryto", primary: "bad" }), null);
  });
});
