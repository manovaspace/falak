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

  it("keeps transaction status pill pairs >= 4.5:1 in light and dark", () => {
    const blend = (fgHex: string, bgHex: string, alpha: number) => {
      const fg = parseColor(fgHex);
      const bg = parseColor(bgHex);
      return {
        r: fg.r * alpha + bg.r * (1 - alpha),
        g: fg.g * alpha + bg.g * (1 - alpha),
        b: fg.b * alpha + bg.b * (1 - alpha),
      };
    };

    const lightPairs: Array<[string, string, string]> = [
      ["light paid", "#005137", "#006c4a"],
      ["light partial", "#805618", "#904d00"],
      ["light overdue", "#93000a", "#ba1a1a"],
    ];
    for (const [name, ink, tint] of lightPairs) {
      const bg = blend(tint, "#ffffff", 0.1);
      const ratio = contrastRatio(ink, bg);
      assert.ok(ratio >= 4.5, `${name} contrast ${ratio.toFixed(2)} < 4.5`);
    }
    assert.ok(contrastRatio("#45464f", "#eeedf4") >= 4.5, "light unpaid");
    assert.ok(contrastRatio("#45464f", "#ffffff") >= 4.5, "light void");

    const darkPairs: Array<[string, string, string]> = [
      ["dark paid", "#85f8c4", "#68dba9"],
      ["dark partial", "#ffdcc3", "#ffb77d"],
      ["dark overdue", "#ffdad6", "#ffb4ab"],
    ];
    for (const [name, ink, tint] of darkPairs) {
      const bg = blend(tint, "#1a1b21", 0.1);
      const ratio = contrastRatio(ink, bg);
      assert.ok(ratio >= 4.5, `${name} contrast ${ratio.toFixed(2)} < 4.5`);
    }
    assert.ok(contrastRatio("#c5c6d0", "#1e1f25") >= 4.5, "dark unpaid");
    assert.ok(contrastRatio("#c5c6d0", "#1a1b21") >= 4.5, "dark void");
  });

  it("checks transaction entry marker tint pairs", () => {
    const markerPairs: Array<[string, string, string]> = [
      ["out (sand)", "#765e34", "#eee6d7"],
      ["in (sage)", "#385041", "#e4eadf"],
      ["transfer (blue)", "#477a88", "#e3eff2"],
      ["opening (slate)", "#4a5750", "#e8e9e8"],
      ["adjustment (gold)", "#8a5a10", "#fbefd3"],
      ["reversal (clay)", "#8a553a", "#f1e3da"],
    ];
    for (const [name, ink, soft] of markerPairs) {
      const ratio = contrastRatio(ink, soft);
      assert.ok(
        ratio >= 3,
        `${name} graphical icon contrast ${ratio.toFixed(2)} < 3.0`,
      );
    }
  });
});
