import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { cleanup, renderWithProviders, screen } from "../test/render";
import { ToneIcon, type ToneIconTone } from "./ToneIcon";

// Renders a tile around a marked glyph and returns the tile element.
function renderTile(tone: ToneIconTone, className?: string): HTMLElement {
  renderWithProviders(
    <ToneIcon tone={tone} className={className}>
      <i data-testid="glyph">glyph</i>
    </ToneIcon>,
  );
  const tile = screen.getByTestId("glyph").parentElement;
  assert.ok(tile, "the glyph sits inside the tile");
  return tile;
}

const LAYOUT = [
  "grid",
  "place-items-center",
  "flex-none",
  "size-tone-icon",
  "rounded-tone-icon",
];

describe("ToneIcon", () => {
  afterEach(() => cleanup());

  it("renders a span that keeps the glyph and the tile layout for every tone", () => {
    for (const tone of [
      "brand",
      "green",
      "blue",
      "coral",
      "gold",
      "slate",
      "neutral",
    ] as const) {
      const tile = renderTile(tone);
      assert.equal(tile.tagName, "SPAN", tone);
      for (const cls of LAYOUT) {
        assert.ok(tile.classList.contains(cls), `${tone} has ${cls}`);
      }
      cleanup();
    }
  });

  it("gives brand and green the primary fill with its foreground", () => {
    for (const tone of ["brand", "green"] as const) {
      const tile = renderTile(tone);
      assert.ok(tile.classList.contains("bg-primary"), tone);
      assert.ok(tile.classList.contains("text-primary-foreground"), tone);
      cleanup();
    }
  });

  it("gives blue, coral, gold and slate their ink colour on the soft fill", () => {
    const expected: Record<string, [string, string]> = {
      blue: ["bg-tone-blue-soft", "text-tone-blue"],
      coral: ["bg-tone-coral-soft", "text-tone-coral"],
      gold: ["bg-tone-gold-soft", "text-tone-gold"],
      slate: ["bg-tone-slate-soft", "text-tone-slate"],
    };
    for (const [tone, [bg, text]] of Object.entries(expected)) {
      const tile = renderTile(tone as ToneIconTone);
      assert.ok(tile.classList.contains(bg), `${tone} fill ${bg}`);
      assert.ok(tile.classList.contains(text), `${tone} ink ${text}`);
      cleanup();
    }
  });

  it("sets no colour or fill for neutral, so the tile inherits the parent's", () => {
    const tile = renderTile("neutral");
    const colourClasses = [...tile.classList].filter((cls) =>
      /^(bg|text)-/.test(cls),
    );
    assert.deepEqual(colourClasses, []);
  });

  it("renders its children and keeps a caller className", () => {
    const tile = renderTile("blue", "shrink-0 extra-hook");
    assert.ok(tile.classList.contains("extra-hook"));
    assert.ok(tile.classList.contains("bg-tone-blue-soft"));
    assert.equal(screen.getByTestId("glyph").textContent, "glyph");
  });
});
