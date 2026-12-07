import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { CapabilityManifest } from "./capabilities";
import { fieldMode, fieldModes, payloadWithoutUnwritable } from "./form-fields";

const manifest: CapabilityManifest = {
  org_id: "org-1",
  version: "c-1",
  modules: ["finance"],
  permissions: {},
  fields: {
    "parties.national_code": "masked",
    "parties.iban": "read_only",
    "parties.card_number": "hidden",
    "parties.display_name": "editable",
  },
};

const schema = [
  { key: "nationalCode", capability: "parties.national_code" },
  { key: "iban", capability: "parties.iban" },
  { key: "cardNumber", capability: "parties.card_number" },
  { key: "displayName", capability: "parties.display_name" },
  { key: "memo" },
];

describe("fieldMode", () => {
  it("maps the four manifest states to the four render modes", () => {
    assert.equal(fieldMode(manifest, schema[0]!), "masked");
    assert.equal(fieldMode(manifest, schema[1]!), "readonly");
    assert.equal(fieldMode(manifest, schema[2]!), "absent");
    assert.equal(fieldMode(manifest, schema[3]!), "editable");
  });

  it("treats a key the manifest does not name as editable", () => {
    assert.equal(fieldMode(manifest, { key: "memo" }), "editable");
  });

  it("renders nothing as absent while the manifest is not loaded", () => {
    assert.equal(fieldMode(null, schema[3]!), "absent");
    assert.equal(fieldMode(undefined, { key: "memo" }), "absent");
  });

  it("uses the field key when no capability key is given", () => {
    const withKey: CapabilityManifest = {
      ...manifest,
      fields: { iban: "hidden" },
    };
    assert.equal(fieldMode(withKey, { key: "iban" }), "absent");
  });
});

describe("fieldModes", () => {
  it("returns every field's mode keyed by field key", () => {
    assert.deepEqual(fieldModes(manifest, schema), {
      nationalCode: "masked",
      iban: "readonly",
      cardNumber: "absent",
      displayName: "editable",
      memo: "editable",
    });
  });
});

describe("payloadWithoutUnwritable", () => {
  const payload = {
    nationalCode: "0012345678",
    iban: "IR00",
    cardNumber: "6037",
    displayName: "Salman",
    memo: "note",
    extra: "outside the schema",
  };

  it("drops absent, read-only and masked fields and keeps the rest", () => {
    assert.deepEqual(payloadWithoutUnwritable(payload, schema, manifest), {
      displayName: "Salman",
      memo: "note",
      extra: "outside the schema",
    });
  });

  it("drops every schema field while the manifest is not loaded", () => {
    assert.deepEqual(payloadWithoutUnwritable(payload, schema, null), {
      extra: "outside the schema",
    });
  });

  it("keeps the payload unchanged when every field is editable", () => {
    const editable: CapabilityManifest = {
      ...manifest,
      fields: { ...manifest.fields, "parties.national_code": "editable" },
    };
    assert.deepEqual(
      payloadWithoutUnwritable({ nationalCode: "1" }, [schema[0]!], editable),
      { nationalCode: "1" },
    );
  });
});
