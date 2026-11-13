import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { findEvaluation, isPeopleState } from "../storage/repo";
import { createInitialPeopleState, DEFAULT_CATEGORIES } from "./defaults";

describe("packages/people defaults & storage", () => {
  it("initializes empty people state with standard categories", () => {
    const state = createInitialPeopleState();
    assert.equal(state.schemaVersion, 1);
    assert.deepEqual(state.employees, []);
    assert.deepEqual(state.evaluations, []);
    assert.equal(state.categories.length, DEFAULT_CATEGORIES.length);
    assert.equal(isPeopleState(state), true);
  });

  it("finds evaluation by employeeId and period", () => {
    const state = createInitialPeopleState();
    state.evaluations.push({
      employeeId: "emp-1",
      period: "2026-11",
      scores: { punctuality: 1 },
    });
    const found = findEvaluation(state, "emp-1", "2026-11");
    assert.deepEqual(found, {
      employeeId: "emp-1",
      period: "2026-11",
      scores: { punctuality: 1 },
    });
    assert.equal(findEvaluation(state, "emp-1", "2026-12"), undefined);
  });
});
