import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import type { FieldValues, UseFormReturn } from "react-hook-form";
import { passwordErrorKey } from "../../lib/sign-in-methods";
import { applyServerErrors } from "./apply-server-errors";

type Call = {
  name: string;
  message: string | undefined;
  type: string | undefined;
};

/** A fake form that records every setError call. */
function recordingForm() {
  const calls: Call[] = [];
  const form = {
    setError: (name: string, error: { message?: string; type?: string }) => {
      calls.push({ name, message: error.message, type: error.type });
    },
  } as unknown as Pick<UseFormReturn<FieldValues>, "setError">;
  return { form, calls };
}

const fields = {
  new_password: { name: "newPassword", message: "invitePasswordShort" },
} as const;

describe("applyServerErrors", () => {
  it("sets a root message from the English-free error key", () => {
    const { form, calls } = recordingForm();
    const key = applyServerErrors(
      form,
      new OpsApiError(
        "password too short: 3 chars",
        400,
        undefined,
        "password_too_short",
      ),
      {
        codes: new Map([["password_too_short", "invitePasswordShort"]]),
        fallback: "passwordSaveFailed",
      },
    );
    assert.equal(key, "invitePasswordShort");
    assert.deepEqual(calls, [
      { name: "root", message: "invitePasswordShort", type: "server" },
    ]);
  });

  it("sets the mapped field when its detail key is present, and always sets root", () => {
    const { form, calls } = recordingForm();
    applyServerErrors(
      form,
      new OpsApiError("refused", 400, undefined, undefined, {
        new_password: "too short",
      }),
      { fields, fallback: "passwordSaveFailed" },
    );
    assert.deepEqual(calls, [
      { name: "newPassword", message: "invitePasswordShort", type: "server" },
      { name: "root", message: "passwordSaveFailed", type: "server" },
    ]);
  });

  it("ignores detail keys the field map does not name, and their values", () => {
    const { form, calls } = recordingForm();
    applyServerErrors(
      form,
      new OpsApiError("refused", 400, undefined, undefined, {
        other: "x",
        new_password: null,
      }),
      { fields, fallback: "passwordSaveFailed" },
    );
    assert.equal(
      calls.some((c) => c.name === "newPassword"),
      true,
    );
    assert.equal(calls.filter((c) => c.name !== "root").length, 1);
    assert.equal(
      calls.every((c) => c.message !== "x" && c.message !== "too short"),
      true,
    );
  });

  it("sets no field when the error has no details", () => {
    const { form, calls } = recordingForm();
    applyServerErrors(form, new OpsApiError("refused", 500), {
      fields,
      fallback: "passwordSaveFailed",
    });
    assert.deepEqual(calls, [
      { name: "root", message: "passwordSaveFailed", type: "server" },
    ]);
  });

  it("uses the fallback for a plain Error and never echoes its text", () => {
    const { form, calls } = recordingForm();
    applyServerErrors(form, new Error("socket hang up"), {
      fields,
      fallback: "passwordSaveFailed",
    });
    assert.deepEqual(calls, [
      { name: "root", message: "passwordSaveFailed", type: "server" },
    ]);
  });

  it("uses the shared refusal copy when the code is not the area's own", () => {
    const { form, calls } = recordingForm();
    applyServerErrors(
      form,
      new OpsApiError("suspended", 403, undefined, "subscription_suspended"),
      { fallback: "passwordSaveFailed" },
    );
    assert.equal(calls.at(-1)?.message, "subscriptionSuspendedError");
  });
});

describe("applyServerErrors parity with passwordErrorKey", () => {
  const cases: Array<[string, OpsApiError]> = [
    [
      "current_password_invalid",
      new OpsApiError("x", 400, undefined, "current_password_invalid"),
    ],
    [
      "password_too_short",
      new OpsApiError("x", 400, undefined, "password_too_short"),
    ],
    [
      "no_password_identifier",
      new OpsApiError("x", 400, undefined, "no_password_identifier"),
    ],
    ["unknown code", new OpsApiError("x", 500, undefined, "boom")],
    ["plain error", new OpsApiError("x", 500)],
  ];
  for (const [label, error] of cases) {
    it(`matches passwordErrorKey for ${label}`, () => {
      const { form, calls } = recordingForm();
      const key = applyServerErrors(form, error, {
        codes: new Map([
          ["current_password_invalid", "currentPasswordInvalid"],
          ["password_too_short", "invitePasswordShort"],
          ["no_password_identifier", "noPasswordIdentifier"],
        ]),
        fallback: "passwordSaveFailed",
      });
      assert.equal(key, passwordErrorKey(error));
      assert.equal(calls.at(-1)?.message, passwordErrorKey(error));
    });
  }
});
