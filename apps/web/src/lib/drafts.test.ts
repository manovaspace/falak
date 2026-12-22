import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  clearDrafts,
  clearSignedOut,
  DRAFT_PREFIX,
  draftKey,
  isSignedOut,
  markSignedOut,
} from "./drafts";

function memoryStorage(data: Map<string, string>): Storage {
  return {
    get length() {
      return data.size;
    },
    key: (index: number) => [...data.keys()][index] ?? null,
    getItem: (key: string) => data.get(key) ?? null,
    setItem: (key: string, value: string) => {
      data.set(key, value);
    },
    removeItem: (key: string) => {
      data.delete(key);
    },
    clear: () => data.clear(),
  } as Storage;
}

describe("draft keys", () => {
  it("starts with the draft prefix and includes the organization id", () => {
    const key = draftKey("org-1", "transactions");
    assert.ok(key.startsWith(DRAFT_PREFIX));
    assert.ok(key.includes("org-1"));
    assert.equal(key, "falak.draft.org-1.transactions");
  });

  it("gives two organizations different keys for the same draft", () => {
    assert.notEqual(
      draftKey("org-1", "transactions"),
      draftKey("org-2", "transactions"),
    );
  });
});

describe("clearDrafts", () => {
  it("removes only draft keys and leaves other keys", () => {
    const data = new Map<string, string>([
      [draftKey("org-1", "transactions"), "{}"],
      [draftKey("org-2", "transactions"), "{}"],
      ["falak-locale", "fa"],
      ["falak.draftsomething", "kept"],
    ]);
    clearDrafts(memoryStorage(data));
    assert.equal(data.has(draftKey("org-1", "transactions")), false);
    assert.equal(data.has(draftKey("org-2", "transactions")), false);
    assert.equal(data.get("falak-locale"), "fa");
    assert.equal(data.get("falak.draftsomething"), "kept");
  });

  it("does not throw when storage throws", () => {
    const broken = {
      get length(): number {
        throw new Error("storage denied");
      },
      key: () => {
        throw new Error("storage denied");
      },
      getItem: () => {
        throw new Error("storage denied");
      },
      setItem: () => {
        throw new Error("storage denied");
      },
      removeItem: () => {
        throw new Error("storage denied");
      },
      clear: () => {
        throw new Error("storage denied");
      },
    } as unknown as Storage;
    assert.doesNotThrow(() => clearDrafts(broken));
  });

  it("keeps removing the other drafts when one removal throws", () => {
    const data = new Map<string, string>([
      [draftKey("org-1", "transactions"), "{}"],
      [draftKey("org-2", "transactions"), "{}"],
    ]);
    const storage = memoryStorage(data);
    const refusing = {
      get length() {
        return storage.length;
      },
      key: (index: number) => storage.key(index),
      getItem: (key: string) => storage.getItem(key),
      setItem: (key: string, value: string) => storage.setItem(key, value),
      removeItem: (key: string) => {
        if (key === draftKey("org-1", "transactions")) {
          throw new Error("storage denied");
        }
        storage.removeItem(key);
      },
      clear: () => storage.clear(),
    } as Storage;
    assert.doesNotThrow(() => clearDrafts(refusing));
    assert.equal(data.has(draftKey("org-2", "transactions")), false);
  });

  it("removes the legacy transaction draft key", () => {
    const data = new Map<string, string>([
      ["falak.expenses.draft.v1", "{}"],
      ["falak-locale", "fa"],
    ]);
    clearDrafts(memoryStorage(data));
    assert.equal(data.has("falak.expenses.draft.v1"), false);
    assert.equal(data.get("falak-locale"), "fa");
  });
});

describe("signed-out mark", () => {
  it("is set by markSignedOut", () => {
    try {
      markSignedOut();
      assert.equal(isSignedOut(), true);
    } finally {
      clearSignedOut();
    }
  });

  it("is reset by clearSignedOut", () => {
    markSignedOut();
    clearSignedOut();
    assert.equal(isSignedOut(), false);
  });
});
