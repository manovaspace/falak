import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { entryCoreFieldErrors } from "../../../lib/entry-rules";
import {
  ACCEPTED_TYPES,
  canSubmitTransactionStep,
  digitsToNumber,
  MAX_FILE_BYTES,
  transactionFileError,
} from "./transaction-wizard";

describe("digitsToNumber", () => {
  it("reads the digits a price input keeps as whole Toman", () => {
    assert.equal(digitsToNumber("1250000"), 1250000);
    assert.equal(digitsToNumber("۱۲"), 0);
    assert.equal(digitsToNumber("12a3"), 123);
  });

  it("returns 0 when empty or not a number", () => {
    assert.equal(digitsToNumber(""), 0);
    assert.equal(digitsToNumber("abc"), 0);
  });
});

describe("transactionFileError", () => {
  it("accepts JPEG, PNG and PDF up to the size limit", () => {
    for (const type of ACCEPTED_TYPES) {
      assert.equal(transactionFileError({ size: 1, type }), null);
    }
    assert.equal(
      transactionFileError({ size: MAX_FILE_BYTES, type: "image/png" }),
      null,
    );
  });

  it("reports a file over the size limit before checking its type", () => {
    assert.equal(
      transactionFileError({ size: MAX_FILE_BYTES + 1, type: "image/gif" }),
      "transactionFileTooLarge",
    );
  });

  it("reports a file of another type", () => {
    assert.equal(
      transactionFileError({ size: 10, type: "image/gif" }),
      "transactionFileType",
    );
  });
});

describe("canSubmitTransactionStep", () => {
  const noErrors = {};
  const base = {
    entryType: "out" as const,
    transferErrors: noErrors,
    coreErrors: noErrors,
    parsedAmount: 1000,
    categoryId: "cat-1",
    paidExceedsTotal: false,
    parsedPaid: 0,
    accountId: "",
  };

  it("submits an transaction with an amount, a category and no payment", () => {
    assert.equal(canSubmitTransactionStep(base), true);
  });

  it("needs an amount above zero and a category", () => {
    assert.equal(canSubmitTransactionStep({ ...base, parsedAmount: 0 }), false);
    assert.equal(canSubmitTransactionStep({ ...base, categoryId: "" }), false);
  });

  it("refuses a paid amount above the total", () => {
    assert.equal(
      canSubmitTransactionStep({ ...base, paidExceedsTotal: true }),
      false,
    );
  });

  it("needs an account when something is paid", () => {
    assert.equal(canSubmitTransactionStep({ ...base, parsedPaid: 500 }), false);
    assert.equal(
      canSubmitTransactionStep({
        ...base,
        parsedPaid: 500,
        accountId: "acc-1",
      }),
      true,
    );
  });

  it("refuses a core field error", () => {
    const errors = entryCoreFieldErrors(
      {
        nature: "sales",
        field_toggles: {
          counterparty: "optional",
          person: "optional",
          site: "optional",
          item_lines: "optional",
          attachment: "required",
          period: "optional",
        },
      },
      {
        hasCounterparty: false,
        hasPerson: false,
        hasSite: false,
        hasAttachment: false,
        periodFrom: "",
        periodTo: "",
        multiSite: false,
      },
    );
    assert.equal(
      canSubmitTransactionStep({ ...base, coreErrors: errors }),
      false,
    );
  });

  it("checks only the transfer errors for a transfer", () => {
    assert.equal(
      canSubmitTransactionStep({
        ...base,
        entryType: "transfer",
        parsedAmount: 0,
        categoryId: "",
      }),
      true,
    );
    assert.equal(
      canSubmitTransactionStep({
        ...base,
        entryType: "transfer",
        transferErrors: { fromAccountId: "required" },
      }),
      false,
    );
  });
});
