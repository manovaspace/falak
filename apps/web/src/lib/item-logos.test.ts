import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";
import {
  filterItemLogos,
  ITEM_LOGOS,
  type ItemLogo,
  itemLogoSrc,
} from "./item-logos";

const demoCatalogPath = path.resolve(
  __dirname,
  "../../../../apps/api/internal/modules/inventory/demo_catalog.go",
);

describe("item logo set", () => {
  it("uses unique kebab-case slugs with Persian names", () => {
    const slugs = ITEM_LOGOS.map((logo) => logo.slug);
    assert.equal(new Set(slugs).size, slugs.length);
    for (const logo of ITEM_LOGOS) {
      assert.match(logo.slug, /^[a-z0-9]+(-[a-z0-9]+)*$/);
      assert.match(logo.nameFa, /[؀-ۿ]/);
    }
  });

  it("covers every logo slug the development seed assigns", () => {
    const catalog = fs.readFileSync(demoCatalogPath, "utf-8");
    const seeded = new Set(
      [...catalog.matchAll(/, "([a-z0-9-]+)"\},/g)].map(
        (match) => match[1] ?? "",
      ),
    );
    const known = new Set(ITEM_LOGOS.map((logo) => logo.slug));
    assert.ok(seeded.size > 0, "seed catalog has no logo slugs");
    for (const slug of seeded) {
      assert.ok(known.has(slug), `seed assigns unknown logo ${slug}`);
    }
  });

  it("returns the API route only for slugs in the set", () => {
    assert.equal(itemLogoSrc("chicken"), "/api/v1/item-logos/chicken");
    assert.equal(itemLogoSrc("not-in-set"), undefined);
    assert.equal(itemLogoSrc(""), undefined);
    assert.equal(itemLogoSrc(null), undefined);
    assert.equal(itemLogoSrc(undefined), undefined);
  });
});

describe("filterItemLogos", () => {
  const logos: readonly ItemLogo[] = [
    { slug: "chicken", nameFa: "مرغ", nameEn: "Chicken" },
    {
      slug: "spoon",
      nameFa: "قاشق",
      nameEn: "Spoon",
      keywords: ["cutlery"],
    },
    { slug: "coffee", nameFa: "قهوه" },
  ];
  const slugs = (query: string, locale: "fa" | "en") =>
    filterItemLogos(query, locale, logos).map((logo) => logo.slug);

  it("returns every logo for an empty query", () => {
    assert.deepEqual(slugs("", "fa"), ["chicken", "spoon", "coffee"]);
    assert.deepEqual(slugs("   ", "en"), ["chicken", "spoon", "coffee"]);
  });

  it("matches Persian and English names regardless of locale", () => {
    assert.deepEqual(slugs("قهوه", "en"), ["coffee"]);
    assert.deepEqual(slugs("espresso", "fa"), []);
    assert.deepEqual(slugs("CHICKEN", "fa"), ["chicken"]);
    assert.deepEqual(slugs("قاشق", "en"), ["spoon"]);
  });

  it("matches slugs, slug words and keywords", () => {
    assert.deepEqual(slugs("spoon", "fa"), ["spoon"]);
    assert.deepEqual(slugs("cutlery", "fa"), ["spoon"]);
    assert.deepEqual(slugs("chick", "fa"), ["chicken"]);
  });

  it("uses the shared Persian normalisation on the query", () => {
    assert.deepEqual(slugs("مرغ", "fa"), ["chicken"]);
    assert.ok(
      filterItemLogos("سیب\u200Cزمینی", "fa").some(
        (logo) => logo.slug === "potato",
      ),
    );
    assert.ok(
      filterItemLogos("سيبزميني", "fa").some((logo) => logo.slug === "potato"),
    );
  });

  it("returns nothing when no name matches", () => {
    assert.deepEqual(slugs("zzz", "fa"), []);
  });
});
