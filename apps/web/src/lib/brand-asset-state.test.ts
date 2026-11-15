import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { type AssetPhase, assetBusy, reduceAsset } from "./brand-asset-state";

const idle: AssetPhase = { kind: "idle" };
const uploading: AssetPhase = { kind: "uploading" };
const removing: AssetPhase = { kind: "removing" };
const failed: AssetPhase = { kind: "failed", error: "brandInvalidColor" };

describe("reduceAsset", () => {
  it("starts an upload from idle", () => {
    assert.deepEqual(reduceAsset(idle, { type: "upload" }), {
      kind: "uploading",
    });
  });

  it("starts a remove from idle", () => {
    assert.deepEqual(reduceAsset(idle, { type: "remove" }), {
      kind: "removing",
    });
  });

  it("starts an upload from failed and clears the error", () => {
    assert.deepEqual(reduceAsset(failed, { type: "upload" }), {
      kind: "uploading",
    });
  });

  it("starts a remove from failed and clears the error", () => {
    assert.deepEqual(reduceAsset(failed, { type: "remove" }), {
      kind: "removing",
    });
  });

  it("ignores an upload while uploading or removing", () => {
    assert.equal(reduceAsset(uploading, { type: "upload" }), uploading);
    assert.equal(reduceAsset(removing, { type: "upload" }), removing);
  });

  it("ignores a remove while uploading or removing", () => {
    assert.equal(reduceAsset(uploading, { type: "remove" }), uploading);
    assert.equal(reduceAsset(removing, { type: "remove" }), removing);
  });

  it("returns to idle when an upload succeeds", () => {
    assert.deepEqual(reduceAsset(uploading, { type: "succeeded" }), idle);
  });

  it("returns to idle when a remove succeeds", () => {
    assert.deepEqual(reduceAsset(removing, { type: "succeeded" }), idle);
  });

  it("records the error when an upload fails", () => {
    assert.deepEqual(
      reduceAsset(uploading, { type: "failed", error: "brandAssetTooLarge" }),
      { kind: "failed", error: "brandAssetTooLarge" },
    );
  });

  it("records the error when a remove fails", () => {
    assert.deepEqual(
      reduceAsset(removing, {
        type: "failed",
        error: "brandAssetRemoveFailed",
      }),
      { kind: "failed", error: "brandAssetRemoveFailed" },
    );
  });

  it("ignores succeeded from idle or failed", () => {
    assert.equal(reduceAsset(idle, { type: "succeeded" }), idle);
    assert.equal(reduceAsset(failed, { type: "succeeded" }), failed);
  });

  it("ignores failed from idle or failed", () => {
    assert.equal(reduceAsset(idle, { type: "failed", error: "x" }), idle);
    assert.equal(reduceAsset(failed, { type: "failed", error: "x" }), failed);
  });

  it("never keeps an old error next to a new operation", () => {
    const next = reduceAsset(failed, { type: "upload" });
    assert.equal(next.kind, "uploading");
    assert.equal("error" in next, false);
  });
});

describe("assetBusy", () => {
  it("is true while uploading or removing", () => {
    assert.equal(assetBusy(uploading), true);
    assert.equal(assetBusy(removing), true);
  });

  it("is false when idle or failed", () => {
    assert.equal(assetBusy(idle), false);
    assert.equal(assetBusy(failed), false);
  });
});
