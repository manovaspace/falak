import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { OpsApiError } from "@fryto/ops-core";
import { apiErrorKind } from "./errors";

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
