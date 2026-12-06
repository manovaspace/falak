import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import type { FieldValues, UseFormReturn } from "react-hook-form";
import { applyServerErrors } from "../../../shared/forms";
import {
  MOVEMENT_WIZARD_SERVER_ERRORS,
  movementWizardFormDefaults,
  movementWizardFormSchema,
} from "./movement-wizard-form";

function issueMessages(
  result: ReturnType<ReturnType<typeof movementWizardFormSchema>["safeParse"]>,
) {
  assert.equal(result.success, false);
  return result.error.issues.map((issue) => ({
    path: issue.path.join("."),
    message: issue.message,
  }));
}

describe("movementWizardFormSchema", () => {
  it("requires selected items and rejects empty defaults", () => {
    const schema = movementWizardFormSchema({
      kind: "receive",
      balance: () => Number.POSITIVE_INFINITY,
      reasonNeedsText: () => false,
    });
    const issues = issueMessages(
      schema.safeParse(movementWizardFormDefaults()),
    );
    assert.deepEqual(issues, [{ path: "selected", message: "chooseItems" }]);
  });

  it("validates receive split rows with unique destinations and positive quantities", () => {
    const schema = movementWizardFormSchema({
      kind: "receive",
      balance: () => Number.POSITIVE_INFINITY,
      reasonNeedsText: () => false,
    });

    const duplicateDest = issueMessages(
      schema.safeParse({
        source: "",
        selected: ["item-1"],
        drafts: {
          "item-1": [
            {
              quantity: "2",
              destination: "loc-1",
              reason: "",
              description: "",
            },
            {
              quantity: "0",
              destination: "loc-1",
              reason: "",
              description: "",
            },
          ],
        },
      }),
    );
    assert.deepEqual(duplicateDest, [
      { path: "drafts.item-1.1.quantity", message: "quantity" },
      { path: "drafts.item-1.1.destination", message: "destination" },
    ]);

    const valid = schema.safeParse({
      source: "",
      selected: ["item-1"],
      drafts: {
        "item-1": [
          { quantity: "2", destination: "loc-1", reason: "", description: "" },
          {
            quantity: "3.5",
            destination: "loc-2",
            reason: "",
            description: "",
          },
        ],
      },
    });
    assert.equal(valid.success, true);
  });

  it("enforces source, destination != source, and stock balance for transfer", () => {
    const schema = movementWizardFormSchema({
      kind: "transfer",
      balance: () => 5,
      reasonNeedsText: () => false,
    });

    const missingSourceAndSameDest = issueMessages(
      schema.safeParse({
        source: "",
        selected: ["item-1"],
        drafts: {
          "item-1": [
            { quantity: "6", destination: "", reason: "", description: "" },
          ],
        },
      }),
    );
    assert.deepEqual(missingSourceAndSameDest, [
      { path: "source", message: "chooseSource" },
      { path: "drafts.item-1", message: "insufficientStock" },
      { path: "drafts.item-1.0.destination", message: "destination" },
    ]);

    const sameAsSource = issueMessages(
      schema.safeParse({
        source: "loc-1",
        selected: ["item-1"],
        drafts: {
          "item-1": [
            {
              quantity: "4",
              destination: "loc-1",
              reason: "",
              description: "",
            },
          ],
        },
      }),
    );
    assert.deepEqual(sameAsSource, [
      { path: "drafts.item-1.0.destination", message: "destination" },
    ]);

    const valid = schema.safeParse({
      source: "loc-1",
      selected: ["item-1"],
      drafts: {
        "item-1": [
          { quantity: "5", destination: "loc-2", reason: "", description: "" },
        ],
      },
    });
    assert.equal(valid.success, true);
  });

  it("requires a waste reason and description only when reasonNeedsText is true", () => {
    const schema = movementWizardFormSchema({
      kind: "waste",
      balance: () => 10,
      reasonNeedsText: (id) => id === "other",
    });

    const missingReason = issueMessages(
      schema.safeParse({
        source: "loc-1",
        selected: ["item-1"],
        drafts: {
          "item-1": [
            { quantity: "1", destination: "", reason: "", description: "" },
          ],
        },
      }),
    );
    assert.deepEqual(missingReason, [
      { path: "drafts.item-1.0.reason", message: "chooseReason" },
    ]);

    const missingDescription = issueMessages(
      schema.safeParse({
        source: "loc-1",
        selected: ["item-1"],
        drafts: {
          "item-1": [
            {
              quantity: "1",
              destination: "",
              reason: "other",
              description: "  ",
            },
          ],
        },
      }),
    );
    assert.deepEqual(missingDescription, [
      { path: "drafts.item-1.0.description", message: "otherDescription" },
    ]);

    const validNormal = schema.safeParse({
      source: "loc-1",
      selected: ["item-1"],
      drafts: {
        "item-1": [
          {
            quantity: "1",
            destination: "",
            reason: "spoiled",
            description: "",
          },
        ],
      },
    });
    assert.equal(validNormal.success, true);

    const validOther = schema.safeParse({
      source: "loc-1",
      selected: ["item-1"],
      drafts: {
        "item-1": [
          {
            quantity: "1",
            destination: "",
            reason: "other",
            description: "dropped",
          },
        ],
      },
    });
    assert.equal(validOther.success, true);
  });

  it("validates consume with source and quantity within balance", () => {
    const schema = movementWizardFormSchema({
      kind: "consume",
      balance: () => Number.POSITIVE_INFINITY,
      reasonNeedsText: () => false,
    });

    const missingRows = issueMessages(
      schema.safeParse({
        source: "loc-1",
        selected: ["item-1"],
        drafts: {},
      }),
    );
    assert.deepEqual(missingRows, [
      { path: "drafts.item-1", message: "actionInvalid" },
    ]);

    const valid = schema.safeParse({
      source: "loc-1",
      selected: ["item-1"],
      drafts: {
        "item-1": [
          { quantity: "2", destination: "", reason: "", description: "" },
        ],
      },
    });
    assert.equal(valid.success, true);
  });
});

describe("MOVEMENT_WIZARD_SERVER_ERRORS", () => {
  const recordingForm = () => {
    const calls: Array<{ name: string; message?: string }> = [];
    const form = {
      setError: (name: string, error: { message?: string }) => {
        calls.push({ name, message: error.message });
      },
    } as unknown as Pick<UseFormReturn<FieldValues>, "setError">;
    return { form, calls };
  };

  it("maps movement codes, shared refusals, statuses, and fallback", () => {
    const cases: Array<[unknown, string]> = [
      [
        new OpsApiError("mismatch", 409, undefined, "storage_mismatch"),
        "storageMismatch",
      ],
      [
        new OpsApiError("no stock", 409, undefined, "insufficient_stock"),
        "insufficientStock",
      ],
      [
        new OpsApiError("suspended", 403, undefined, "subscription_suspended"),
        "subscriptionSuspendedError",
      ],
      [new OpsApiError("conflict", 409), "actionConflict"],
      [new OpsApiError("bad", 400), "actionInvalid"],
      [new Error("network"), "actionFailedFallback"],
    ];

    for (const [error, expected] of cases) {
      const { form, calls } = recordingForm();
      const key = applyServerErrors(form, error, MOVEMENT_WIZARD_SERVER_ERRORS);
      assert.equal(key, expected);
      assert.deepEqual(calls, [{ name: "root", message: expected }]);
    }
  });
});
