import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@fryto/ops-core";
import {
  apiErrorKind,
  describeSubmitError,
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
  };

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

  it("keeps API error messages for server failures", () => {
    assert.equal(
      describeSubmitError(new OpsApiError("Not enough stock.", 409), copy),
      "Not enough stock.",
    );
  });

  it("localizes a storage mismatch instead of echoing the API English", () => {
    const storage = new OpsApiError(
      "item cannot be stored at this location",
      409,
    );
    assert.equal(isStorageMismatch(storage), true);
    assert.equal(describeSubmitError(storage, copy), "storage");
  });

  it("does not treat any other conflict as a storage mismatch", () => {
    const stock = new OpsApiError("Not enough stock.", 409);
    assert.equal(isStorageMismatch(stock), false);
    assert.equal(isStorageMismatch(new OpsApiError("storage", 500)), false);
    assert.equal(isStorageMismatch(new Error("cannot be stored")), false);
  });

  it("keeps the generic server message for a 500", () => {
    assert.equal(
      describeSubmitError(
        new OpsApiError("Inventory request failed (500)", 500),
        copy,
      ),
      "Inventory request failed (500)",
    );
  });

  it("leaves other described errors alone", () => {
    assert.equal(describeSubmitError(new Error("boom"), copy), "boom");
    const timeout = new DOMException(
      "The operation timed out.",
      "TimeoutError",
    );
    assert.equal(
      describeSubmitError(timeout, copy),
      "The operation timed out.",
    );
  });

  it("falls back when there is no message", () => {
    assert.equal(describeSubmitError("boom", copy), "fallback");
    assert.equal(describeSubmitError(undefined, copy), "fallback");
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
