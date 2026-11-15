import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { apiErrorCode, OpsApiError, parseApiErrorBody } from "./client";

describe("parseApiErrorBody", () => {
  it("reads the envelope error field as the code", () => {
    const parsed = parseApiErrorBody({
      statusCode: 403,
      error: "subscription_suspended",
      message: "subscription is suspended",
      requestId: "req-1",
      details: { subscription_state: "suspended" },
    });
    assert.equal(parsed.code, "subscription_suspended");
    assert.equal(parsed.message, "subscription is suspended");
    assert.equal(parsed.requestId, "req-1");
  });

  it("treats the generic API_ERROR code as no code", () => {
    assert.equal(
      parseApiErrorBody({ error: "API_ERROR", message: "boom" }).code,
      undefined,
    );
  });

  it("falls back to a string code field when error is generic", () => {
    assert.equal(
      parseApiErrorBody({ error: "API_ERROR", code: "custom_code" }).code,
      "custom_code",
    );
  });

  it("reads a plan-limit body, which has no message", () => {
    const parsed = parseApiErrorBody({
      error: "plan_limit_reached",
      meter: "active_items",
      limit: 5,
      used: 5,
    });
    assert.equal(parsed.code, "plan_limit_reached");
    assert.equal(parsed.message, undefined);
    assert.equal(parsed.details, undefined);
  });

  it("passes plain-object details through and drops arrays", () => {
    assert.deepEqual(
      parseApiErrorBody({ error: "x", details: { module: "finance" } }).details,
      { module: "finance" },
    );
    assert.equal(
      parseApiErrorBody({ error: "x", details: ["a"] }).details,
      undefined,
    );
  });

  it("yields no fields for a non-JSON or empty body", () => {
    assert.deepEqual(parseApiErrorBody(undefined), {});
    assert.deepEqual(parseApiErrorBody("<html>502</html>"), {});
    assert.deepEqual(parseApiErrorBody(null), {});
  });
});

describe("OpsApiError code and details", () => {
  it("keeps the existing constructor arguments working without code", () => {
    const error = new OpsApiError("insufficient stock", 409, "req-2");
    assert.equal(error.status, 409);
    assert.equal(error.requestId, "req-2");
    assert.equal(error.code, undefined);
    assert.equal(error.details, undefined);
    assert.equal(apiErrorCode(error), undefined);
  });

  it("exposes code through apiErrorCode only for OpsApiError", () => {
    const error = new OpsApiError(
      "suspended",
      403,
      undefined,
      "subscription_suspended",
    );
    assert.equal(apiErrorCode(error), "subscription_suspended");
    assert.equal(apiErrorCode(new Error("subscription_suspended")), undefined);
    assert.equal(apiErrorCode(undefined), undefined);
  });
});
