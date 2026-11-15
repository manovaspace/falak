import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  canClose,
  canSubmit,
  reduceSubmit,
  type SubmitPhase,
} from "./submit-phase";

const idle: SubmitPhase = { kind: "idle" };
const submitting: SubmitPhase = { kind: "submitting" };
const failed: SubmitPhase = { kind: "failed", error: "boom" };
const done: SubmitPhase = { kind: "done" };

describe("reduceSubmit", () => {
  it("submit moves idle and failed to submitting", () => {
    assert.deepEqual(reduceSubmit(idle, { type: "submit" }), submitting);
    assert.deepEqual(reduceSubmit(failed, { type: "submit" }), submitting);
  });

  it("submit is ignored while submitting or done", () => {
    assert.equal(reduceSubmit(submitting, { type: "submit" }), submitting);
    assert.equal(reduceSubmit(done, { type: "submit" }), done);
  });

  it("succeeded moves submitting to done", () => {
    assert.deepEqual(reduceSubmit(submitting, { type: "succeeded" }), done);
  });

  it("succeeded is ignored outside submitting", () => {
    assert.equal(reduceSubmit(idle, { type: "succeeded" }), idle);
    assert.equal(reduceSubmit(failed, { type: "succeeded" }), failed);
    assert.equal(reduceSubmit(done, { type: "succeeded" }), done);
  });

  it("failed moves submitting to failed with the error", () => {
    assert.deepEqual(
      reduceSubmit(submitting, { type: "failed", error: "nope" }),
      { kind: "failed", error: "nope" },
    );
  });

  it("failed is ignored outside submitting and keeps the old error", () => {
    assert.equal(reduceSubmit(idle, { type: "failed", error: "x" }), idle);
    assert.equal(reduceSubmit(done, { type: "failed", error: "x" }), done);
    assert.equal(reduceSubmit(failed, { type: "failed", error: "x" }), failed);
  });

  it("edited turns failed into idle", () => {
    assert.deepEqual(reduceSubmit(failed, { type: "edited" }), idle);
  });

  it("edited is ignored in every other phase", () => {
    assert.equal(reduceSubmit(idle, { type: "edited" }), idle);
    assert.equal(reduceSubmit(submitting, { type: "edited" }), submitting);
    assert.equal(reduceSubmit(done, { type: "edited" }), done);
  });

  it("reset returns failed and done to idle", () => {
    assert.deepEqual(reduceSubmit(failed, { type: "reset" }), idle);
    assert.deepEqual(reduceSubmit(done, { type: "reset" }), idle);
  });

  it("reset keeps idle as the same idle phase", () => {
    assert.equal(reduceSubmit(idle, { type: "reset" }), idle);
  });

  it("reset is ignored while submitting", () => {
    assert.equal(reduceSubmit(submitting, { type: "reset" }), submitting);
  });
});

describe("canSubmit", () => {
  it("allows idle and failed only", () => {
    assert.equal(canSubmit(idle), true);
    assert.equal(canSubmit(failed), true);
    assert.equal(canSubmit(submitting), false);
    assert.equal(canSubmit(done), false);
  });
});

describe("canClose", () => {
  it("blocks closing only while submitting", () => {
    assert.equal(canClose(idle), true);
    assert.equal(canClose(failed), true);
    assert.equal(canClose(done), true);
    assert.equal(canClose(submitting), false);
  });
});
