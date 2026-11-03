import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  brandingImageKey,
  createBrandingImageCache,
  loadBrandingImage,
} from "./images";

function fakeFactory() {
  let counter = 0;
  const revoked: string[] = [];
  return {
    revoked,
    factory: {
      create: () => {
        counter += 1;
        return `blob:${counter}`;
      },
      revoke: (url: string) => revoked.push(url),
    },
  };
}

const blob = (text: string) => new Blob([text]);

describe("branding image object URLs", () => {
  it("creates one URL per key and reuses it", () => {
    const { factory } = fakeFactory();
    const cache = createBrandingImageCache(factory);
    const image = blob("a");
    const url = cache.set("org-a:logo", image);
    assert.equal(cache.get("org-a:logo"), url);
    assert.equal(cache.set("org-a:logo", image), url);
    assert.equal(cache.size(), 1);
  });

  it("revokes the previous URL when a new image replaces it", () => {
    const { factory, revoked } = fakeFactory();
    const cache = createBrandingImageCache(factory);
    const first = cache.set("org-a:logo", blob("a"));
    const second = cache.set("org-a:logo", blob("b"));
    assert.deepEqual(revoked, [first]);
    assert.equal(cache.get("org-a:logo"), second);
  });

  it("revokes on delete and clear", () => {
    const { factory, revoked } = fakeFactory();
    const cache = createBrandingImageCache(factory);
    const logo = cache.set("org-a:logo", blob("a"));
    const icon = cache.set("org-a:icon", blob("b"));
    cache.delete("org-a:logo");
    assert.deepEqual(revoked, [logo]);
    cache.clear();
    assert.deepEqual(revoked, [logo, icon]);
    assert.equal(cache.size(), 0);
  });

  it("namespaces the cache by organization", () => {
    assert.equal(brandingImageKey("org-a", "logo"), "org-a:logo");
    assert.equal(brandingImageKey(null, "icon"), "unknown:icon");
  });

  it("fetches the authenticated asset path and reads a Blob", async () => {
    const calls: Array<{ path: string; init?: RequestInit }> = [];
    const result = await loadBrandingImage("icon", async (path, init) => {
      calls.push({ path, init });
      return new Response(blob("image"));
    });
    assert.ok(result instanceof Blob);
    assert.equal(calls[0]?.path, "/branding/icon");
    assert.equal(new Headers(calls[0]?.init?.headers).get("Accept"), "image/*");
  });

  it("returns null for a missing asset", async () => {
    const result = await loadBrandingImage(
      "logo",
      async () => new Response(null, { status: 404 }),
    );
    assert.equal(result, null);
  });
});
