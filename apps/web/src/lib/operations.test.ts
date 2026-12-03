import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  operationFromParam,
  operationsForRole,
  transactionHref,
  withOperationParam,
} from "./operations";

describe("operation URL state", () => {
  it("reads a known action for each role", () => {
    assert.equal(operationFromParam("transfer", "admin"), "transfer");
    assert.equal(operationFromParam("expense", "admin"), "expense");
    assert.equal(operationFromParam("transfer", "staff"), "transfer");
  });

  it("hides adjust and expense from staff even when the URL names them", () => {
    assert.equal(operationFromParam("adjust", "staff"), null);
    assert.equal(operationFromParam("expense", "staff"), null);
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
      withOperationParam("/inventory/history", params, "transfer"),
      "/inventory/history?type=receive&action=transfer",
    );
    assert.equal(
      withOperationParam("/inventory/history", params, null),
      "/inventory/history?type=receive",
    );
  });

  it("returns the bare pathname when nothing is left", () => {
    assert.equal(
      withOperationParam("/", new URLSearchParams("action=adjust"), null),
      "/",
    );
  });

  it("encodes transaction ids in detail links", () => {
    assert.equal(transactionHref("t12"), "/inventory/history/t12");
    assert.equal(transactionHref("a/b c"), "/inventory/history/a%2Fb%20c");
  });

  it("offers staff the four stock movements and managers the rest", () => {
    assert.deepEqual(operationsForRole("staff"), [
      "receive",
      "transfer",
      "consume",
      "waste",
    ]);
    assert.deepEqual(operationsForRole("admin"), [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "expense",
    ]);
    assert.deepEqual(operationsForRole("supervisor"), [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "expense",
    ]);
  });

  it("drops expenses without the finance module and stock actions without inventory", () => {
    const finance = new Set(["finance"]);
    assert.deepEqual(operationsForRole("admin", finance), ["expense"]);
    const inventory = new Set(["inventory"]);
    assert.equal(
      operationsForRole("admin", inventory).includes("expense"),
      false,
    );
    assert.equal(operationsForRole("admin", inventory).includes("waste"), true);
  });

  it("allows staff to open entry wizard when granted M1 write or transfer permission", () => {
    const finance = new Set(["finance"]);
    const perms = new Set(["finance.transfers.record"]);
    assert.deepEqual(operationsForRole("staff", finance, perms), ["expense"]);
    assert.equal(
      operationFromParam("expense", "staff", finance, perms),
      "expense",
    );
  });
});
