import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { formatStorage, meterLevel, meterRatio } from "./plan";

const MEGABYTE = 1024 ** 2;
const GIGABYTE = 1024 ** 3;

describe("meterLevel", () => {
  it("is unlimited when the limit is null, whatever the usage", () => {
    assert.equal(meterLevel(0, null), "unlimited");
    assert.equal(meterLevel(10_000, null), "unlimited");
  });

  it("is ok below 80% of the limit", () => {
    assert.equal(meterLevel(0, 10), "ok");
    assert.equal(meterLevel(7, 10), "ok");
  });

  it("is near from 80% of the limit up to the limit", () => {
    assert.equal(meterLevel(8, 10), "near");
    assert.equal(meterLevel(9, 10), "near");
  });

  it("is full at and above the limit", () => {
    assert.equal(meterLevel(10, 10), "full");
    assert.equal(meterLevel(12, 10), "full");
  });

  it("treats a limit of 0 as full", () => {
    assert.equal(meterLevel(0, 0), "full");
  });
});

describe("meterRatio", () => {
  it("is 0 when unlimited", () => {
    assert.equal(meterRatio(5, null), 0);
  });

  it("is the usage as a fraction of the limit", () => {
    assert.equal(meterRatio(1, 4), 0.25);
  });

  it("clamps to 1 when usage is over the limit", () => {
    assert.equal(meterRatio(15, 10), 1);
  });

  it("is 1 for a limit of 0", () => {
    assert.equal(meterRatio(0, 0), 1);
  });
});

describe("formatStorage", () => {
  it("shows megabytes with one decimal below a gigabyte", () => {
    assert.deepEqual(formatStorage(512 * MEGABYTE, "en"), {
      amount: "512.0",
      unit: "MB",
    });
  });

  it("shows gigabytes with one decimal from a gigabyte up", () => {
    assert.deepEqual(formatStorage(1.5 * GIGABYTE, "en"), {
      amount: "1.5",
      unit: "GB",
    });
  });

  it("uses Persian digits in fa", () => {
    const { amount, unit } = formatStorage(1.5 * GIGABYTE, "fa");
    assert.equal(unit, "GB");
    assert.match(amount, /[۰-۹]/);
    assert.doesNotMatch(amount, /[0-9]/);
  });
});
