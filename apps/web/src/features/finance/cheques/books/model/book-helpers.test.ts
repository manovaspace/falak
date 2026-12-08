import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Cheque } from "@falak/core/api/generated";
import {
  bookStatusLabelKey,
  bookStatusTone,
  computeLastSerial,
  computeLeafCounts,
} from "./book-helpers";

describe("cheque book helpers", () => {
  it("computes last serial from first serial and leaf count (1..1000)", () => {
    assert.equal(computeLastSerial("100001", "40"), 100040);
    assert.equal(computeLastSerial("0", "40"), null);
    assert.equal(computeLastSerial("100001", "1001"), null);
  });

  it("computes leaf counts by status from leaves", () => {
    const leaves = [
      { id: "1", status: "drafted" },
      { id: "2", status: "drafted" },
      { id: "3", status: "registered" },
      { id: "4", status: "cleared" },
      { id: "5", status: "bounced" },
    ] as unknown as Cheque[];
    const counts = computeLeafCounts(leaves);
    assert.equal(counts.total, 5);
    assert.equal(counts.drafted, 2);
    assert.equal(counts.registered, 1);
    assert.equal(counts.cleared, 1);
    assert.equal(counts.bounced, 1);
    assert.equal(counts.cancelled, 0);
  });

  it("maps book status labels and tones", () => {
    assert.equal(bookStatusLabelKey("active"), "chequeBooksStatusActive");
    assert.equal(bookStatusTone("active"), "success");
    assert.equal(bookStatusTone("finished"), "neutral");
    assert.equal(bookStatusTone("cancelled"), "danger");
  });
});
