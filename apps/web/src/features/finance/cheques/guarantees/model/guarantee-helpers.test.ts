import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  buildGuaranteeCreateBody,
  EMPTY_GUARANTEE_FORM,
  guaranteeReasonLabelKey,
  guaranteeStatusLabelKey,
  validateGuaranteeForm,
} from "./guarantee-helpers";

describe("guarantee helpers", () => {
  it("requires direction, party, reason, expected return date, serial, bank code, and positive amount", () => {
    const errors = validateGuaranteeForm(EMPTY_GUARANTEE_FORM);
    assert.equal(errors.direction, "guaranteesRequiredField");
    assert.equal(errors.partyId, "guaranteesRequiredField");
    assert.equal(errors.reason, "guaranteesRequiredField");
    assert.equal(errors.expectedReturnOn, "guaranteesRequiredField");
    assert.equal(errors.serial, "guaranteesRequiredField");
    assert.equal(errors.bankCode, "guaranteesRequiredField");
    assert.equal(errors.amountToman, "guaranteesAmountRequired");
  });

  it("blocks due date before issue date and invalid 16-digit Sayad ID", () => {
    const errors = validateGuaranteeForm({
      ...EMPTY_GUARANTEE_FORM,
      direction: "received",
      partyId: "party-1",
      reason: "rent_deposit",
      expectedReturnOn: "2027-01-01",
      serial: "1001",
      bankCode: "melli",
      amountToman: "1000000",
      issueDate: "2026-12-10",
      dueDate: "2026-12-05",
      sayadId: "1234",
    });
    assert.equal(errors.dueDate, "guaranteesDueBeforeIssue");
    assert.equal(errors.sayadId, "guaranteesSayadInvalid");
  });

  it("builds create body in minor units", () => {
    const body = buildGuaranteeCreateBody({
      ...EMPTY_GUARANTEE_FORM,
      direction: "received",
      partyId: "party-1",
      reason: "contract",
      expectedReturnOn: "2027-01-01",
      serial: "1001",
      bankCode: "melli",
      amountToman: "500000",
    });
    assert.equal(body.amount_minor_units, 5000000);
    assert.equal(body.direction, "received");
    assert.equal(
      guaranteeReasonLabelKey("rent_deposit"),
      "guaranteesReasonRentDeposit",
    );
    assert.equal(guaranteeStatusLabelKey("held"), "guaranteesStatusHeld");
  });
});
