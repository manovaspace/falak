import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  operationFromParam,
  transactionHref,
  withOperationParam,
} from "./operations";

describe("operation URL state", () => {
  it("reads a known action for each role", () => {
    assert.equal(operationFromParam("transfer", "admin"), "transfer");
    assert.equal(operationFromParam("receipt", "admin"), "receipt");
    assert.equal(operationFromParam("transfer", "staff"), "transfer");
  });

  it("hides adjust and receipt from staff even when the URL names them", () => {
    assert.equal(operationFromParam("adjust", "staff"), null);
    assert.equal(operationFromParam("receipt", "staff"), null);
  });

  it("ignores unknown or missing values", () => {
    assert.equal(operationFromParam(null, "admin"), null);
    assert.equal(operationFromParam("", "admin"), null);
    assert.equal(operationFromParam("delete", "admin"), null);
    assert.equal(operationFromParam("transfer", undefined), null);
  });

  it("sets and clears the action while keeping other params", () => {
    const params = new URLSearchParams("type=receive&action=waste");
    assert.equal(
      withOperationParam("/activity", params, "transfer"),
      "/activity?type=receive&action=transfer",
    );
    assert.equal(
      withOperationParam("/activity", params, null),
      "/activity?type=receive",
    );
  });

  it("returns the bare pathname when nothing is left", () => {
    assert.equal(
      withOperationParam("/", new URLSearchParams("action=adjust"), null),
      "/",
    );
  });

  it("encodes transaction ids in detail links", () => {
    assert.equal(transactionHref("t12"), "/activity/t12");
    assert.equal(transactionHref("a/b c"), "/activity/a%2Fb%20c");
  });
});
