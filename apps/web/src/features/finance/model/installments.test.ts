import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  validateWizardInstallments,
  wizardInstallmentsToInput,
} from "./installments";

describe("wizard installments", () => {
  it("passes when disabled or hidden", () => {
    assert.deepEqual(
      validateWizardInstallments([], {
        enabled: false,
        showInstallments: true,
        parsedAmount: 100000,
      }),
      { hasErrors: false, sumToman: 0 },
    );
    assert.deepEqual(
      validateWizardInstallments([], {
        enabled: true,
        showInstallments: false,
        parsedAmount: 100000,
      }),
      { hasErrors: false, sumToman: 0 },
    );
  });

  it("rejects empty, invalid rows, and sum mismatches", () => {
    assert.equal(
      validateWizardInstallments([], {
        enabled: true,
        showInstallments: true,
        parsedAmount: 100000,
      }).errorKey,
      "installmentInvalidRow",
    );

    assert.equal(
      validateWizardInstallments(
        [{ id: "1", dueOn: "bad-date", amount: "50000" }],
        { enabled: true, showInstallments: true, parsedAmount: 50000 },
      ).errorKey,
      "installmentInvalidRow",
    );

    assert.equal(
      validateWizardInstallments(
        [
          { id: "1", dueOn: "2026-12-20", amount: "40000" },
          { id: "2", dueOn: "2027-01-20", amount: "50000" },
        ],
        { enabled: true, showInstallments: true, parsedAmount: 100000 },
      ).errorKey,
      "installmentSumMismatch",
    );
  });

  it("accepts matching rows and converts amounts to minor units", () => {
    const rows = [
      { id: "1", dueOn: "2026-12-20", amount: "40000" },
      { id: "2", dueOn: "2027-01-20", amount: "60000" },
    ];
    const validation = validateWizardInstallments(rows, {
      enabled: true,
      showInstallments: true,
      parsedAmount: 100000,
    });
    assert.deepEqual(validation, { hasErrors: false, sumToman: 100000 });

    assert.deepEqual(wizardInstallmentsToInput(rows), [
      {
        installment_no: 1,
        due_on: "2026-12-20",
        amount_minor_units: "400000",
      },
      {
        installment_no: 2,
        due_on: "2027-01-20",
        amount_minor_units: "600000",
      },
    ]);
  });
});
