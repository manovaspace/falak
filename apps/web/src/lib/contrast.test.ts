import assert from "node:assert/strict";
import { describe, it } from "node:test";
import { contrastRatio, parseColor, relativeLuminance } from "./contrast";

const closeTo = (actual: number, expected: number, tolerance = 0.01) =>
  Math.abs(actual - expected) <= tolerance;

describe("colour contrast", () => {
  it("returns the WCAG extremes for black and white", () => {
    assert.ok(closeTo(contrastRatio("#000000", "#ffffff"), 21));
    assert.ok(closeTo(contrastRatio("#ffffff", "#ffffff"), 1));
  });

  it("parses short and long hex into the same channels", () => {
    assert.deepEqual(parseColor("#fff"), { r: 255, g: 255, b: 255 });
    assert.deepEqual(parseColor("#666a6d"), { r: 102, g: 106, b: 109 });
  });

  it("parses the hsl form the token pipeline emits", () => {
    const fromHsl = parseColor("hsl(205.7 3.4% 40.6%)");
    const fromHex = parseColor("#64686b");
    assert.ok(closeTo(fromHsl.r, fromHex.r, 1));
    assert.ok(closeTo(fromHsl.g, fromHex.g, 1));
    assert.ok(closeTo(fromHsl.b, fromHex.b, 1));
    assert.deepEqual(parseColor("hsl(0, 0%, 100%)"), {
      r: 255,
      g: 255,
      b: 255,
    });
  });

  it("measures the old muted pair below AA", () => {
    const ratio = contrastRatio("#6b6f72", "#f1f0ed");
    assert.ok(ratio < 4.5, `expected a failure, got ${ratio.toFixed(2)}`);
    assert.ok(
      ratio > 4.4,
      `expected the reported failure, got ${ratio.toFixed(2)}`,
    );
  });

  it("rejects a colour it cannot parse", () => {
    assert.throws(() => parseColor("not-a-colour"), /Unsupported colour/);
  });

  it("exposes relative luminance between 0 and 1", () => {
    assert.equal(relativeLuminance("#000000"), 0);
    assert.equal(relativeLuminance("#ffffff"), 1);
  });
});
