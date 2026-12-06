import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { financeAccountPatch, providerPatch } from "./party-patch";

const account = {
  id: "acc-1",
  holderName: "Ali",
  bankName: "Mellat",
  accountRef: "6037991234561234",
  isActive: true,
};

const provider = {
  id: "p-1",
  name: "Dairy",
  description: undefined,
  phone: "09123456789",
  isActive: true,
};

describe("financeAccountPatch", () => {
  it("is empty when nothing changed, ignoring surrounding spaces", () => {
    assert.deepEqual(
      financeAccountPatch(account, {
        holderName: " Ali ",
        bankName: "Mellat",
        accountRef: "6037991234561234",
      }),
      {},
    );
  });

  it("sends only the changed fields", () => {
    assert.deepEqual(
      financeAccountPatch(account, {
        holderName: "Ali R",
        bankName: "Mellat",
        accountRef: "6037991234561234",
      }),
      { holderName: "Ali R" },
    );
  });

  it("sends an empty string to clear a removed account number", () => {
    assert.deepEqual(
      financeAccountPatch(account, {
        holderName: "Ali",
        bankName: "Mellat",
        accountRef: "",
      }),
      { accountRef: "" },
    );
  });
});

describe("providerPatch", () => {
  it("sends only the changed fields and clears a removed phone", () => {
    assert.deepEqual(
      providerPatch(provider, { name: "Dairy", description: "", phone: "" }),
      { phone: "" },
    );
    assert.deepEqual(
      providerPatch(provider, {
        name: "Dairy Co",
        description: "Milk",
        phone: "09123456789",
      }),
      { name: "Dairy Co", description: "Milk" },
    );
  });
});
