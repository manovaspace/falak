import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  brandingFileErrorKey,
  brandingFileLimit,
  isSquareRasterIcon,
  MAX_ICON_BYTES,
  MAX_LOGO_BYTES,
  validateBrandingFile,
} from "./assets";

const file = (name: string, type: string, size: number) => ({
  name,
  type,
  size,
});

describe("branding asset checks", () => {
  it("uses the API limits", () => {
    assert.equal(brandingFileLimit("logo"), MAX_LOGO_BYTES);
    assert.equal(brandingFileLimit("icon"), MAX_ICON_BYTES);
    assert.equal(MAX_LOGO_BYTES, 512 * 1024);
    assert.equal(MAX_ICON_BYTES, 128 * 1024);
  });

  it("accepts PNG, WebP and SVG", () => {
    for (const type of ["image/png", "image/webp", "image/svg+xml"]) {
      assert.equal(validateBrandingFile("logo", file("x", type, 10)), null);
    }
  });

  it("falls back to the extension when the browser cannot name the type", () => {
    assert.equal(validateBrandingFile("logo", file("logo.svg", "", 10)), null);
    assert.equal(validateBrandingFile("logo", file("logo.png", "", 10)), null);
    assert.equal(
      validateBrandingFile("logo", file("logo.gif", "", 10)),
      "brandAssetType",
    );
  });

  it("rejects unsupported types and oversize files", () => {
    assert.equal(
      validateBrandingFile("logo", file("x.gif", "image/gif", 10)),
      "brandAssetType",
    );
    assert.equal(
      validateBrandingFile(
        "logo",
        file("x.png", "image/png", MAX_LOGO_BYTES + 1),
      ),
      "brandAssetTooLarge",
    );
    assert.equal(
      validateBrandingFile(
        "icon",
        file("x.png", "image/png", MAX_ICON_BYTES + 1),
      ),
      "brandAssetTooLarge",
    );
  });

  it("maps errors to copy keys", () => {
    assert.equal(brandingFileErrorKey("brandAssetType"), "brandAssetType");
    assert.equal(brandingFileErrorKey(null), null);
  });

  it("skips dimension checks for SVG icons", async () => {
    assert.equal(
      await isSquareRasterIcon({
        name: "icon.svg",
        type: "image/svg+xml",
      } as File),
      true,
    );
  });
});
