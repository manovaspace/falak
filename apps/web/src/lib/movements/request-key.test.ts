import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import {
  type MovementRequestKey,
  requestKeyFor,
  stableSignature,
} from "./request-key";

const mintFrom = (...ids: string[]) => {
  let calls = 0;
  return {
    mint: () => {
      const id = ids[calls];
      calls += 1;
      return id ?? `id-${calls}`;
    },
    calls: () => calls,
  };
};

describe("requestKeyFor", () => {
  it("reuses the id when the signature is unchanged", () => {
    const mints = mintFrom("id-1", "id-2");
    const first = requestKeyFor(null, "draft-a", mints.mint);
    const second = requestKeyFor(first, "draft-a", mints.mint);
    assert.equal(second, first);
    assert.equal(second.id, "id-1");
    assert.equal(mints.calls(), 1);
  });

  it("mints a new id when the signature changes", () => {
    const mints = mintFrom("id-1", "id-2");
    const first = requestKeyFor(null, "draft-a", mints.mint);
    const second = requestKeyFor(first, "draft-b", mints.mint);
    assert.deepEqual(second, { signature: "draft-b", id: "id-2" });
    assert.notEqual(second.id, first.id);
  });

  it("mints when there is no previous key", () => {
    const mints = mintFrom("id-1");
    assert.deepEqual(requestKeyFor(null, "draft-a", mints.mint), {
      signature: "draft-a",
      id: "id-1",
    });
  });

  it("mints when the previous id is empty", () => {
    const mints = mintFrom("id-2");
    const previous: MovementRequestKey = { signature: "draft-a", id: "" };
    assert.deepEqual(requestKeyFor(previous, "draft-a", mints.mint), {
      signature: "draft-a",
      id: "id-2",
    });
    assert.equal(mints.calls(), 1);
  });

  it("mints when the previous id is missing", () => {
    const mints = mintFrom("id-2");
    const previous = { signature: "draft-a" } as MovementRequestKey;
    assert.deepEqual(requestKeyFor(previous, "draft-a", mints.mint), {
      signature: "draft-a",
      id: "id-2",
    });
    assert.equal(mints.calls(), 1);
  });
});

describe("stableSignature", () => {
  it("ignores object key order", () => {
    assert.equal(
      stableSignature({ itemId: "rice", actual: 2 }),
      stableSignature({ actual: 2, itemId: "rice" }),
    );
  });
});

describe("wizard request ids", () => {
  const read = (...segments: string[]) =>
    fs.readFileSync(path.resolve(__dirname, ...segments), "utf-8");

  it("resolve the id from the draft key instead of minting inside submit", () => {
    for (const file of ["MovementWizard.tsx", "AdjustWizard.tsx"]) {
      const source = read("../../features/inventory/wizards", file);
      assert.ok(
        source.includes("requestKeyFor"),
        `${file} must resolve the id with requestKeyFor`,
      );
      assert.equal(
        source.includes("crypto.randomUUID"),
        false,
        `${file} must not mint a fresh id on every submit`,
      );
    }
  });

  it("drops the adjust key after a successful count so the next one is new", () => {
    const source = read("../../features/inventory/wizards", "AdjustWizard.tsx");
    assert.ok(
      source.includes("countKey.current = null"),
      "a count entered after a successful one must not replay the earlier request",
    );
  });
});
