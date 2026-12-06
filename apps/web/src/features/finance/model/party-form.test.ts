import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Party } from "@falak/core/api/generated";
import {
  type PartyFormFields,
  partyFormDefaults,
  partyFormSchema,
  toPartyInput,
} from "./party-form";

const base: PartyFormFields = {
  kind: "person",
  displayName: "علی",
  firstName: "",
  lastName: "",
  nationalCode: "",
  legalName: "",
  nationalId: "",
  economicCode: "",
  mobile: "",
  email: "",
  description: "",
};

const storedParty = {
  id: "p1",
  version: 3,
  kind: "person",
  display_name: "علی",
  first_name: "ع",
  last_name: "ل",
  national_code: "1234567890",
  legal_name: null,
  national_id: null,
  economic_code: null,
  mobile: "0912",
  email: "a@example.com",
  description: "d",
} as unknown as Party;

describe("party form schema", () => {
  it("requires a display name after trimming", () => {
    assert.equal(partyFormSchema.safeParse(base).success, true);
    assert.equal(
      partyFormSchema.safeParse({ ...base, displayName: "   " }).success,
      false,
    );
  });

  it("reports the display name issue with its copy key", () => {
    const result = partyFormSchema.safeParse({ ...base, displayName: " " });
    assert.equal(result.success, false);
    assert.deepEqual(
      result.error?.issues.map((issue) => [issue.path[0], issue.message]),
      [["displayName", "partyNameRequired"]],
    );
  });
});

describe("partyFormDefaults", () => {
  it("starts a create form empty with the person kind", () => {
    assert.deepEqual(partyFormDefaults(undefined, true), {
      ...base,
      displayName: "",
    });
  });

  it("keeps the national code only when the caller can read it", () => {
    assert.equal(
      partyFormDefaults(storedParty, true).nationalCode,
      "1234567890",
    );
    assert.equal(partyFormDefaults(storedParty, false).nationalCode, "");
  });
});

describe("toPartyInput", () => {
  it("trims the display name and sends undefined for blank optional text", () => {
    const body = toPartyInput(
      {
        ...base,
        displayName: "  علی  ",
        firstName: " ع ",
        lastName: "   ",
        mobile: " 0912 ",
        description: " d ",
      },
      { canReadSensitive: true },
    );
    assert.deepEqual(Object.keys(body), [
      "kind",
      "display_name",
      "first_name",
      "last_name",
      "national_code",
      "mobile",
      "email",
      "description",
    ]);
    assert.equal(body.display_name, "علی");
    assert.equal(body.first_name, "ع");
    assert.equal(body.last_name, undefined);
    assert.equal(body.national_code, undefined);
    assert.equal(body.mobile, "0912");
    assert.equal(body.email, undefined);
    assert.equal(body.description, "d");
  });

  it("sends the trimmed national code when the caller can read it", () => {
    const body = toPartyInput(
      { ...base, nationalCode: " 1234567890 " },
      { canReadSensitive: true, initialNationalCode: "1234567890" },
    );
    assert.equal(body.national_code, "1234567890");
  });

  it("leaves a masked national code out when it is unchanged", () => {
    const body = toPartyInput(
      { ...base, nationalCode: "" },
      { canReadSensitive: false, initialNationalCode: "1234567890" },
    );
    assert.equal(Object.keys(body).includes("national_code"), false);
  });

  it("sends a new national code even when the stored one is masked", () => {
    const body = toPartyInput(
      { ...base, nationalCode: "0011223344" },
      { canReadSensitive: false, initialNationalCode: "1234567890" },
    );
    assert.equal(body.national_code, "0011223344");
  });

  it("sends the organization keys and no person keys", () => {
    const body = toPartyInput(
      {
        ...base,
        kind: "organization",
        legalName: " شرکت ",
        nationalId: "99",
        economicCode: "",
        firstName: "ignored",
        nationalCode: "ignored",
      },
      { canReadSensitive: true },
    );
    assert.deepEqual(Object.keys(body), [
      "kind",
      "display_name",
      "legal_name",
      "national_id",
      "economic_code",
      "mobile",
      "email",
      "description",
    ]);
    assert.equal(body.legal_name, "شرکت");
    assert.equal(body.economic_code, undefined);
  });
});
