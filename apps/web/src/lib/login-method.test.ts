import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  LOGIN_METHOD_STORAGE_KEY,
  type LoginMethodStorage,
  normalizeAccountIdentifier,
  readLastLoginMethod,
  writeLastLoginMethod,
} from "./login-method";

function memoryStorage(initial: Record<string, string> = {}) {
  const values = new Map(Object.entries(initial));
  const storage: LoginMethodStorage = {
    getItem: (key) => values.get(key) ?? null,
    setItem: (key, value) => {
      values.set(key, String(value));
    },
  };
  return { storage, values };
}

const throwingStorage: LoginMethodStorage = {
  getItem: () => {
    throw new Error("storage disabled");
  },
  setItem: () => {
    throw new Error("quota exceeded");
  },
};

describe("normalizeAccountIdentifier", () => {
  it("returns the lower-cased username or email as typed", () => {
    assert.equal(normalizeAccountIdentifier("Ali.Rezaei"), "ali.rezaei");
    assert.equal(
      normalizeAccountIdentifier("  Ali@Example.COM  "),
      "ali@example.com",
    );
  });

  it("converts an Iranian mobile number to E.164", () => {
    assert.equal(normalizeAccountIdentifier("09121234567"), "+989121234567");
    assert.equal(normalizeAccountIdentifier("۰۹۱۲۱۲۳۴۵۶۷"), "+989121234567");
    assert.equal(normalizeAccountIdentifier("+989121234567"), "+989121234567");
  });

  it("converts Persian digits inside a username to Latin digits", () => {
    assert.equal(normalizeAccountIdentifier("user۱۲"), "user12");
  });

  it("rejects empty, whitespace-only and whitespace-containing input", () => {
    assert.equal(normalizeAccountIdentifier(""), null);
    assert.equal(normalizeAccountIdentifier("   "), null);
    assert.equal(normalizeAccountIdentifier("ali rezaei"), null);
    assert.equal(normalizeAccountIdentifier("ali\trezaei"), null);
    assert.equal(normalizeAccountIdentifier("+98 912 123 4567"), null);
  });

  it("accepts up to 320 characters and rejects 321", () => {
    assert.equal(normalizeAccountIdentifier("a".repeat(320))?.length, 320);
    assert.equal(normalizeAccountIdentifier("a".repeat(321)), null);
  });
});

describe("readLastLoginMethod", () => {
  it("returns the stored method", () => {
    const { storage } = memoryStorage({
      [LOGIN_METHOD_STORAGE_KEY]: "account",
    });
    assert.equal(readLastLoginMethod(storage), "account");
  });

  it("ignores unknown stored values", () => {
    const { storage } = memoryStorage({
      [LOGIN_METHOD_STORAGE_KEY]: "google",
    });
    assert.equal(readLastLoginMethod(storage), null);
  });

  it("returns null when nothing is stored", () => {
    assert.equal(readLastLoginMethod(memoryStorage().storage), null);
  });

  it("returns null when storage throws", () => {
    assert.equal(readLastLoginMethod(throwingStorage), null);
  });

  it("returns null when there is no storage at all", () => {
    assert.equal(readLastLoginMethod(null), null);
  });
});

describe("writeLastLoginMethod", () => {
  it("stores the method under the shared key", () => {
    const { storage, values } = memoryStorage();
    writeLastLoginMethod("mobile", storage);
    assert.equal(values.get(LOGIN_METHOD_STORAGE_KEY), "mobile");
    assert.equal(readLastLoginMethod(storage), "mobile");
  });

  it("does not throw when storage refuses the write", () => {
    assert.doesNotThrow(() => writeLastLoginMethod("account", throwingStorage));
  });

  it("does nothing when there is no storage", () => {
    assert.doesNotThrow(() => writeLastLoginMethod("mobile", null));
  });
});
