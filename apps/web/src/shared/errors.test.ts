import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import { OpsApiError } from "@falak/core";
import { passwordErrorKey } from "../lib/sign-in-methods";
import {
  apiErrorKind,
  apiErrorMessageKey,
  describeSubmitError,
  errorCopyKey,
  isForbidden,
  isNotFound,
  isStorageMismatch,
  networkErrorKey,
} from "./errors";

describe("networkErrorKey", () => {
  it("picks offline copy only when the device reports no connection", () => {
    assert.equal(networkErrorKey(false), "offlineError");
    assert.equal(networkErrorKey(true), "networkError");
  });
});

describe("describeSubmitError", () => {
  const copy = {
    online: true,
    networkError: "network",
    offlineError: "offline",
    actionFailedFallback: "fallback",
    storageError: "storage",
    insufficientStock: "insufficient",
    subscriptionSuspended: "suspended",
    subscriptionExpired: "expired",
    planLimitReached: "limit",
  };

  it("uses localized copy for subscription and plan-limit codes", () => {
    const refused = (code: string) =>
      new OpsApiError("refused", 403, undefined, code);
    assert.equal(
      describeSubmitError(refused("subscription_suspended"), copy),
      "suspended",
    );
    assert.equal(
      describeSubmitError(refused("subscription_expired"), copy),
      "expired",
    );
    assert.equal(
      describeSubmitError(refused("plan_limit_reached"), copy),
      "limit",
    );
    assert.equal(
      describeSubmitError(refused("module_not_enabled"), copy),
      "fallback",
    );
  });

  it("maps module_not_in_plan to its own message key", () => {
    assert.equal(
      apiErrorMessageKey(
        new OpsApiError("refused", 409, undefined, "module_not_in_plan"),
      ),
      "moduleNotInPlanError",
    );
  });

  it("uses localized network copy for fetch failures", () => {
    assert.equal(
      describeSubmitError(new TypeError("Failed to fetch"), copy),
      "network",
    );
  });

  it("uses offline copy when the failure happened offline", () => {
    assert.equal(
      describeSubmitError(new TypeError("Failed to fetch"), {
        ...copy,
        online: false,
      }),
      "offline",
    );
  });

  it("treats a plain Error from a patched fetch as a transport failure", () => {
    assert.equal(
      describeSubmitError(new Error("Failed to fetch"), copy),
      "network",
    );
  });

  it("recognizes other browser network messages and names", () => {
    assert.equal(
      describeSubmitError(new Error("Load failed"), copy),
      "network",
    );
    const named = new Error("connection reset");
    named.name = "NetworkError";
    assert.equal(describeSubmitError(named, copy), "network");
  });

  it("treats an API error with no response as a transport failure", () => {
    assert.equal(
      describeSubmitError(new OpsApiError("Failed to fetch", 0), copy),
      "network",
    );
  });

  it("uses localized network copy for aborted requests", () => {
    const aborted = new DOMException(
      "The operation was aborted.",
      "AbortError",
    );
    assert.equal(describeSubmitError(aborted, copy), "network");
  });

  it("localizes the API's insufficient-stock conflict by its code", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError(
          "a readable English sentence",
          409,
          undefined,
          "insufficient_stock",
        ),
        copy,
      ),
      "insufficient",
    );
  });

  it("does not pick insufficient-stock copy from the English message alone", () => {
    assert.equal(
      describeSubmitError(new OpsApiError("insufficient stock", 409), copy),
      "fallback",
    );
  });

  it("does not echo any other 409 server message", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError("request_id was already used", 409),
        copy,
      ),
      "fallback",
    );
  });

  it("does not echo a 400 or 403 server message", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError("invalid movement batch body", 400),
        copy,
      ),
      "fallback",
    );
    assert.equal(
      describeSubmitError(
        new OpsApiError("insufficient permission", 403),
        copy,
      ),
      "fallback",
    );
  });

  it("localizes a storage mismatch by its code instead of echoing the API English", () => {
    const storage = new OpsApiError(
      "item cannot be stored at this location",
      409,
      undefined,
      "storage_mismatch",
    );
    assert.equal(isStorageMismatch(storage), true);
    assert.equal(describeSubmitError(storage, copy), "storage");
  });

  it("does not treat an English storage message without the code as a mismatch", () => {
    const storage = new OpsApiError(
      "item cannot be stored at this location",
      409,
    );
    assert.equal(isStorageMismatch(storage), false);
    assert.equal(describeSubmitError(storage, copy), "fallback");
  });

  it("does not treat any other conflict as a storage mismatch", () => {
    const stock = new OpsApiError(
      "insufficient stock",
      409,
      undefined,
      "insufficient_stock",
    );
    assert.equal(isStorageMismatch(stock), false);
    assert.equal(
      isStorageMismatch(
        new OpsApiError("storage", 500, undefined, "internal_error"),
      ),
      false,
    );
    assert.equal(isStorageMismatch(new Error("cannot be stored")), false);
  });

  it("localizes a 500 instead of echoing the client's English default", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError("Inventory request failed (500)", 500),
        copy,
      ),
      "fallback",
    );
  });

  it("localizes a 502 from a gateway or proxy", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError("Inventory request failed (502)", 502),
        copy,
      ),
      "fallback",
    );
  });

  it("localizes a 503 from an unavailable server", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError("Inventory request failed (503)", 503),
        copy,
      ),
      "fallback",
    );
  });

  it("treats a timeout as a transport failure", () => {
    const timeout = new DOMException(
      "The operation timed out.",
      "TimeoutError",
    );
    assert.equal(describeSubmitError(timeout, copy), "network");
    assert.equal(
      describeSubmitError(timeout, { ...copy, online: false }),
      "offline",
    );
  });

  it("leaves other described errors alone", () => {
    assert.equal(describeSubmitError(new Error("boom"), copy), "boom");
  });

  it("falls back when there is no message", () => {
    assert.equal(describeSubmitError("boom", copy), "fallback");
    assert.equal(describeSubmitError(undefined, copy), "fallback");
  });
});

describe("apiErrorMessageKey", () => {
  it("maps a payment without an account to the account copy", () => {
    const error = new OpsApiError(
      "payment needs an account",
      409,
      undefined,
      "payment_account_required",
    );
    assert.equal(apiErrorMessageKey(error), "transactionAccountRequired");
  });

  it("maps a conflict to the localized conflict copy", () => {
    assert.equal(
      apiErrorMessageKey(new OpsApiError("request_id was already used", 409)),
      "actionConflict",
    );
  });

  it("maps a bad request to the localized invalid copy", () => {
    assert.equal(
      apiErrorMessageKey(new OpsApiError("invalid item body", 400)),
      "actionInvalid",
    );
  });

  it("maps every other failure to the shared fallback", () => {
    assert.equal(
      apiErrorMessageKey(new OpsApiError("server error", 500)),
      "actionFailedFallback",
    );
    assert.equal(
      apiErrorMessageKey(new Error("Failed to fetch")),
      "actionFailedFallback",
    );
    assert.equal(apiErrorMessageKey(undefined), "actionFailedFallback");
  });
});

describe("apiErrorMessageKey machine codes", () => {
  it("maps a suspended subscription to its copy, whatever the status", () => {
    assert.equal(
      apiErrorMessageKey(
        new OpsApiError(
          "subscription is suspended",
          403,
          undefined,
          "subscription_suspended",
        ),
      ),
      "subscriptionSuspendedError",
    );
  });

  it("maps an expired subscription to its copy", () => {
    assert.equal(
      apiErrorMessageKey(
        new OpsApiError(
          "subscription has ended",
          403,
          undefined,
          "subscription_expired",
        ),
      ),
      "subscriptionExpiredError",
    );
  });

  it("maps a plan-limit refusal to the existing plan copy", () => {
    assert.equal(
      apiErrorMessageKey(
        new OpsApiError("", 403, undefined, "plan_limit_reached"),
      ),
      "planLimitReached",
    );
  });

  it("keeps today's status copy for an unrelated 403 with message text", () => {
    assert.equal(
      apiErrorMessageKey(new OpsApiError("insufficient permission", 403)),
      "actionFailedFallback",
    );
    assert.equal(
      apiErrorMessageKey(
        new OpsApiError(
          "insufficient permission",
          403,
          undefined,
          "forbidden_role",
        ),
      ),
      "actionFailedFallback",
    );
  });

  it("ignores a code that is not a known machine code", () => {
    assert.equal(
      apiErrorMessageKey(
        new OpsApiError("conflict", 409, undefined, "last_owner"),
      ),
      "actionConflict",
    );
  });
});

describe("apiErrorKind", () => {
  it("maps 409 to conflict so screens can localize the copy", () => {
    assert.equal(apiErrorKind(new OpsApiError("conflict", 409)), "conflict");
  });

  it("maps 400 to invalid", () => {
    assert.equal(apiErrorKind(new OpsApiError("bad request", 400)), "invalid");
  });

  it("maps any other API status to failed", () => {
    assert.equal(apiErrorKind(new OpsApiError("server error", 500)), "failed");
    assert.equal(apiErrorKind(new OpsApiError("not found", 404)), "failed");
  });

  it("maps non-API failures to failed", () => {
    assert.equal(apiErrorKind(new Error("network down")), "failed");
    assert.equal(apiErrorKind("boom"), "failed");
    assert.equal(apiErrorKind(undefined), "failed");
  });
});

describe("errorCopyKey", () => {
  const copy = {
    codes: new Map([
      ["name_taken", "nameTaken"],
      ["plan_limit_reached", "areaLimit"],
    ]),
    status: { 403: "forbidden" },
    fallback: "failed",
  } as const;
  const refused = (status: number, code?: string) =>
    new OpsApiError("English server text", status, undefined, code);

  it("matches the area's own code first, even over a shared refusal", () => {
    assert.equal(errorCopyKey(refused(409, "name_taken"), copy), "nameTaken");
    assert.equal(
      errorCopyKey(refused(409, "plan_limit_reached"), copy),
      "areaLimit",
    );
  });

  it("names shared refusals the same way in every area", () => {
    assert.equal(
      errorCopyKey(refused(402, "subscription_suspended"), copy),
      "subscriptionSuspendedError",
    );
    assert.equal(
      errorCopyKey(refused(403, "module_not_in_plan"), copy),
      "moduleNotInPlanError",
    );
  });

  it("falls back to the status, then to the area's fallback", () => {
    assert.equal(errorCopyKey(refused(403), copy), "forbidden");
    assert.equal(errorCopyKey(refused(403, "unknown_code"), copy), "forbidden");
    assert.equal(errorCopyKey(refused(500), copy), "failed");
    assert.equal(errorCopyKey(refused(0), copy), "failed");
    assert.equal(errorCopyKey(new Error("Failed to fetch"), copy), "failed");
  });

  it("gives area mappers the shared refusals they did not name", () => {
    const suspended = refused(402, "subscription_suspended");
    assert.equal(passwordErrorKey(suspended), "subscriptionSuspendedError");
    assert.equal(
      apiErrorMessageKey(refused(409, "plan_limit_reached")),
      "planLimitReached",
    );
  });
});

describe("isNotFound and isForbidden", () => {
  it("read the status of an API error only", () => {
    assert.equal(isNotFound(new OpsApiError("gone", 404)), true);
    assert.equal(isNotFound(new OpsApiError("refused", 403)), false);
    assert.equal(isNotFound(new Error("404")), false);
    assert.equal(isForbidden(new OpsApiError("refused", 403)), true);
    assert.equal(isForbidden(new OpsApiError("gone", 404)), false);
    assert.equal(isForbidden(undefined), false);
  });
});

describe("screens read API errors through shared/errors", () => {
  const srcDir = path.resolve(__dirname, "..");
  const screens = (dir: string): string[] =>
    fs.readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
      const full = path.join(dir, entry.name);
      if (entry.isDirectory()) return screens(full);
      return entry.name.endsWith(".tsx") && !entry.name.includes(".test.")
        ? [full]
        : [];
    });

  it("no screen checks OpsApiError or its status itself", () => {
    const offenders = ["features", "shell", "components"]
      .flatMap((dir) => screens(path.join(srcDir, dir)))
      .filter((file) => fs.readFileSync(file, "utf8").includes("OpsApiError"))
      .map((file) => path.relative(srcDir, file));
    assert.deepEqual(offenders, []);
  });
});
