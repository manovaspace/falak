import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { Branding } from "@falak/core/api/generated";
import { OpsApiError } from "../../../shared/api";
import {
  brandingAssetRemoveErrorKey,
  brandingErrorKey,
  optimisticBranding,
} from "./branding";

describe("branding error mapping", () => {
  it("maps stable API codes to Persian copy keys", () => {
    assert.equal(
      brandingErrorKey(
        new OpsApiError(
          "color_low_contrast",
          400,
          undefined,
          "color_low_contrast",
        ),
      ),
      "brandColorLowContrast",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError("invalid_color", 400, undefined, "invalid_color"),
      ),
      "brandInvalidColor",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError("asset_too_large", 413, undefined, "asset_too_large"),
      ),
      "brandAssetTooLarge",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError("icon_not_square", 400, undefined, "icon_not_square"),
      ),
      "brandIconNotSquare",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError(
          "unsupported_asset_type",
          415,
          undefined,
          "unsupported_asset_type",
        ),
      ),
      "brandAssetType",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError("invalid_svg", 400, undefined, "invalid_svg"),
      ),
      "brandAssetType",
    );
  });

  it("does not pick a named copy from the English message alone", () => {
    assert.equal(
      brandingErrorKey(new OpsApiError("color_low_contrast", 400)),
      "brandSaveFailed",
    );
    assert.equal(
      brandingErrorKey(new OpsApiError("invalid_svg", 400)),
      "brandSaveFailed",
    );
  });

  it("maps API codes whatever the message says", () => {
    assert.equal(
      brandingErrorKey(
        new OpsApiError(
          "primary color must have at least 4.5:1 contrast",
          400,
          undefined,
          "color_low_contrast",
        ),
      ),
      "brandColorLowContrast",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError(
          "color must be #RRGGBB",
          400,
          undefined,
          "invalid_color",
        ),
      ),
      "brandInvalidColor",
    );
    assert.equal(
      brandingErrorKey(
        new OpsApiError(
          "asset exceeds the size limit",
          413,
          undefined,
          "asset_too_large",
        ),
      ),
      "brandAssetTooLarge",
    );
  });

  it("maps a permission denial and unknown failures", () => {
    assert.equal(
      brandingErrorKey(new OpsApiError("forbidden", 403)),
      "brandErrorForbidden",
    );
    assert.equal(brandingErrorKey(new Error("offline")), "brandSaveFailed");
    assert.equal(
      brandingAssetRemoveErrorKey(new OpsApiError("forbidden", 403)),
      "brandErrorForbidden",
    );
    assert.equal(
      brandingAssetRemoveErrorKey(new Error("offline")),
      "brandAssetRemoveFailed",
    );
  });
});

describe("optimistic branding", () => {
  const previous: Branding = {
    display_name: "Old",
    primary: "#b82132",
    accent: null,
    primary_foreground: "#ffffff",
    logo_url: "/api/v1/branding/logo",
    icon_url: null,
  };

  it("merges the draft and keeps existing image URLs", () => {
    const next = optimisticBranding(previous, {
      display_name: "  Fryto Stock  ",
      primary: "#123456",
      accent: "#8d1523",
    });
    assert.equal(next.display_name, "Fryto Stock");
    assert.equal(next.primary, "#123456");
    assert.equal(next.accent, "#8d1523");
    assert.equal(next.logo_url, previous.logo_url);
    assert.equal(next.icon_url, null);
    assert.equal(next.primary_foreground, "#ffffff");
  });

  it("falls back to the platform default for an invalid draft", () => {
    const next = optimisticBranding(undefined, {
      display_name: "",
      primary: "nope",
      accent: null,
    });
    assert.equal(next.primary, "#2563eb");
    assert.equal(next.display_name, null);
  });
});
