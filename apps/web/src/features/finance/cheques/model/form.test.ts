import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import {
  buildReceivedChequeBody,
  EMPTY_RECEIVED_FORM,
  isValidSayadId,
  parseTomanAmount,
  type ReceivedChequeForm,
  SAYAD_ID_DIGITS,
  saveErrorKey,
  validateReceivedCheque,
} from "./form";

const VALID: ReceivedChequeForm = {
  ...EMPTY_RECEIVED_FORM,
  serial: "123456",
  bankCode: "010",
  amountToman: "25000000",
  issueDate: "2026-12-01",
  dueDate: "2026-12-10",
};

describe("create-received form validation", () => {
  it("accepts a complete form", () => {
    assert.deepEqual(validateReceivedCheque(VALID), {});
  });

  it("blocks a due date before the issue date before any request", () => {
    const errors = validateReceivedCheque({
      ...VALID,
      dueDate: "2026-11-30",
    });
    assert.equal(errors.dueDate, "chequesFormDueBeforeIssue");
  });

  it("accepts a due date equal to the issue date", () => {
    assert.deepEqual(
      validateReceivedCheque({ ...VALID, dueDate: VALID.issueDate }),
      {},
    );
  });

  it("requires a serial, a bank code, an amount and both dates", () => {
    const errors = validateReceivedCheque(EMPTY_RECEIVED_FORM);
    assert.equal(errors.serial, "chequesFormRequired");
    assert.equal(errors.bankCode, "chequesFormRequired");
    assert.equal(errors.amount, "chequesFormAmountInvalid");
    assert.equal(errors.issueDate, "chequesFormRequired");
    assert.equal(errors.dueDate, "chequesFormRequired");
  });

  it("requires exactly 16 digits in a Sayad ID", () => {
    assert.equal(SAYAD_ID_DIGITS, 16);
    assert.equal(isValidSayadId(""), true);
    assert.equal(isValidSayadId("1234567890123456"), true);
    assert.equal(isValidSayadId("123456789012345"), false);
    assert.equal(isValidSayadId("12345678901234567"), false);
    assert.equal(isValidSayadId("12345678901234a6"), false);
    const errors = validateReceivedCheque({
      ...VALID,
      sayadId: "123456789012345",
    });
    assert.equal(errors.sayadId, "chequesFormSayadInvalid");
  });

  it("reads the toman amount from digits only", () => {
    assert.equal(parseTomanAmount("25,000"), 25000);
    assert.equal(parseTomanAmount(""), 0);
  });
});

describe("create-received request body", () => {
  it("sends the amount in minor units and nulls empty optional fields", () => {
    const body = buildReceivedChequeBody(VALID);
    assert.equal(body.direction, "received");
    assert.equal(body.amount_minor_units, 250000000);
    assert.equal(body.sayad_id, null);
    assert.equal(body.branch, null);
    assert.equal(body.money_account_id, null);
    assert.equal(body.issue_date, "2026-12-01");
  });

  it("keeps a typed Sayad ID", () => {
    const body = buildReceivedChequeBody({
      ...VALID,
      sayadId: "1234567890123456",
    });
    assert.equal(body.sayad_id, "1234567890123456");
  });
});

describe("save error copy", () => {
  it("maps the cheque codes and leaves others to the generic message", () => {
    const withCode = (code: string) =>
      new OpsApiError("x", 409, undefined, code);
    assert.equal(
      saveErrorKey(withCode("cheque_duplicate_sayad_id")),
      "chequesErrorDuplicateSayad",
    );
    assert.equal(saveErrorKey(withCode("other")), null);
    assert.equal(saveErrorKey(new Error("plain")), null);
  });
});
