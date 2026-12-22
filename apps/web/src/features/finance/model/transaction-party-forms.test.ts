import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  financeAccountDefaults,
  financeAccountFormSchema,
  providerFormDefaults,
  providerFormSchema,
  toFinanceAccountInput,
  toProviderInput,
} from "./transaction-party-forms";

describe("financeAccountFormSchema", () => {
  it("requires non-blank holderName and bankName", () => {
    assert.equal(
      financeAccountFormSchema.safeParse({
        holderName: "   ",
        bankName: "Melli",
        accountRef: "",
      }).success,
      false,
    );
    assert.equal(
      financeAccountFormSchema.safeParse({
        holderName: "Ali",
        bankName: "   ",
        accountRef: "",
      }).success,
      false,
    );
    assert.equal(
      financeAccountFormSchema.safeParse(
        financeAccountDefaults({
          holderName: "Ali",
          bankName: "Melli",
          accountRef: "1234",
        }),
      ).success,
      true,
    );
  });

  it("maps defaults and input", () => {
    const defaults = financeAccountDefaults();
    assert.deepEqual(defaults, {
      holderName: "",
      bankName: "",
      accountRef: "",
    });
    assert.deepEqual(toFinanceAccountInput(defaults), defaults);
  });
});

describe("providerFormSchema", () => {
  it("requires a non-blank provider name", () => {
    assert.equal(
      providerFormSchema.safeParse({
        name: "   ",
        description: "desc",
        phone: "0912",
      }).success,
      false,
    );
    assert.equal(
      providerFormSchema.safeParse(
        providerFormDefaults({
          name: "Dairy Co",
          description: "",
          phone: "",
        }),
      ).success,
      true,
    );
  });

  it("maps defaults and input", () => {
    const defaults = providerFormDefaults();
    assert.deepEqual(defaults, { name: "", description: "", phone: "" });
    assert.deepEqual(toProviderInput(defaults), defaults);
  });
});
