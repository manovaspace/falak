import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { lightboxView } from "./transaction-lightbox";

describe("lightboxView", () => {
  it("shows an error when the download failed", () => {
    assert.deepEqual(
      lightboxView({
        url: "blob:x",
        failed: true,
        imageLoaded: true,
        imageBroken: false,
      }),
      { kind: "error" },
    );
  });

  it("shows an error when the image is broken, even if it was loaded before", () => {
    assert.deepEqual(
      lightboxView({
        url: "blob:x",
        failed: false,
        imageLoaded: true,
        imageBroken: true,
      }),
      { kind: "error" },
    );
  });

  it("is ready once there is a url and the image has loaded", () => {
    assert.deepEqual(
      lightboxView({
        url: "blob:x",
        failed: false,
        imageLoaded: true,
        imageBroken: false,
      }),
      { kind: "ready", url: "blob:x" },
    );
  });

  it("is loading while there is no url yet", () => {
    assert.deepEqual(
      lightboxView({
        failed: false,
        imageLoaded: false,
        imageBroken: false,
      }),
      { kind: "loading" },
    );
  });

  it("is loading while the url is set but the image has not loaded", () => {
    assert.deepEqual(
      lightboxView({
        url: "blob:x",
        failed: false,
        imageLoaded: false,
        imageBroken: false,
      }),
      { kind: "loading" },
    );
  });
});
