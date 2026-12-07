import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { canOf } from "./capabilities";
import {
  operationFromParam,
  operationsForPermissions,
  transactionHref,
  withOperationParam,
} from "./operations";

const staffPerms = canOf([
  "inventory.catalog.read",
  "inventory.receive",
  "inventory.write",
  "movements.read.own",
]);
const supervisorList = [
  "inventory.catalog.read",
  "inventory.balance.read",
  "inventory.receive",
  "inventory.write",
  "inventory.adjust",
  "movements.read.all",
];
const supervisorPerms = canOf(supervisorList);
const adminPerms = canOf([...supervisorList, "finance.entries.write"]);
const cashierPerms = canOf([
  "finance.entries.read.own",
  "finance.entries.write.own",
]);

describe("operation URL state", () => {
  it("reads a known action for each permission set", () => {
    assert.equal(operationFromParam("transfer", adminPerms), "transfer");
    assert.equal(operationFromParam("expense", adminPerms), "expense");
    assert.equal(operationFromParam("transfer", staffPerms), "transfer");
    assert.equal(operationFromParam("expense", cashierPerms), "expense");
  });

  it("hides adjust and expense from staff and inventory actions from cashier", () => {
    assert.equal(operationFromParam("adjust", staffPerms), null);
    assert.equal(operationFromParam("expense", staffPerms), null);
    assert.equal(operationFromParam("expense", supervisorPerms), null);
    assert.equal(operationFromParam("receive", cashierPerms), null);
    assert.equal(operationFromParam("transfer", cashierPerms), null);
  });

  it("ignores unknown or missing values", () => {
    assert.equal(operationFromParam(null, adminPerms), null);
    assert.equal(operationFromParam("", adminPerms), null);
    assert.equal(operationFromParam("delete", adminPerms), null);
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

  it("derives wizard list from permissions (no expense for supervisor, no stock for cashier)", () => {
    assert.deepEqual(operationsForPermissions(staffPerms), [
      "receive",
      "transfer",
      "consume",
      "waste",
    ]);
    assert.deepEqual(operationsForPermissions(supervisorPerms), [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
    ]);
    assert.deepEqual(operationsForPermissions(adminPerms), [
      "receive",
      "transfer",
      "consume",
      "waste",
      "adjust",
      "expense",
    ]);
    assert.deepEqual(operationsForPermissions(cashierPerms), ["expense"]);
  });

  it("drops expenses without the finance module and stock actions without inventory", () => {
    const finance = new Set(["finance"]);
    assert.deepEqual(operationsForPermissions(adminPerms, finance), [
      "expense",
    ]);
    const inventory = new Set(["inventory"]);
    assert.equal(
      operationsForPermissions(adminPerms, inventory).includes("expense"),
      false,
    );
    assert.equal(
      operationsForPermissions(adminPerms, inventory).includes("waste"),
      true,
    );
  });

  it("allows entry wizard when granted M1 write or transfer permission", () => {
    const finance = new Set(["finance"]);
    const perms = canOf(["finance.transfers.record"]);
    assert.deepEqual(operationsForPermissions(perms, finance), ["expense"]);
    assert.equal(operationFromParam("expense", perms, finance), "expense");
  });
});
