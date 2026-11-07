import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { brandingCss, deriveBrandingTheme } from "./palette";
import {
  applyBrandingTheme,
  BRANDING_STYLE_ID,
  cacheBrandingTheme,
  clearCachedBranding,
  parseCachedBranding,
  readCachedBranding,
  readLastCachedBranding,
} from "./theme";

type FakeStyle = {
  tagName: string;
  id: string;
  textContent: string;
  remove: () => void;
};

function fakeDocument() {
  let style: FakeStyle | null = null;
  const doc = {
    head: {
      appendChild(element: FakeStyle) {
        style = element;
      },
    },
    getElementById(id: string) {
      return style && style.id === id ? style : null;
    },
    createElement(tag: string) {
      return {
        tagName: tag.toUpperCase(),
        id: "",
        textContent: "",
        remove() {
          style = null;
        },
      } satisfies FakeStyle;
    },
  };
  return { doc: doc as unknown as Document, current: () => style };
}

function fakeStorage() {
  const values = new Map<string, string>();
  return {
    get length() {
      return values.size;
    },
    getItem: (key: string) => values.get(key) ?? null,
    setItem: (key: string, value: string) => values.set(key, value),
    removeItem: (key: string) => values.delete(key),
    key: (index: number) => [...values.keys()][index] ?? null,
    clear: () => values.clear(),
  } as Storage;
}

const realLocalStorage = globalThis.localStorage;

afterEach(() => {
  if (realLocalStorage === undefined) {
    // @ts-expect-error: removing a test-only global.
    delete globalThis.localStorage;
  } else {
    globalThis.localStorage = realLocalStorage;
  }
});

describe("tenant theme application", () => {
  const theme = deriveBrandingTheme("#b82132");
  assert.ok(theme);

  it("writes the generated stylesheet to a managed style element", () => {
    const { doc, current } = fakeDocument();
    applyBrandingTheme(theme, doc);
    assert.equal(current()?.id, BRANDING_STYLE_ID);
    assert.equal(current()?.textContent, brandingCss(theme));
  });

  it("updates the same element instead of adding another", () => {
    const { doc, current } = fakeDocument();
    applyBrandingTheme(theme, doc);
    const first = current();
    applyBrandingTheme(theme, doc);
    assert.equal(current(), first);
  });

  it("removes the override when branding is unset", () => {
    const { doc, current } = fakeDocument();
    applyBrandingTheme(theme, doc);
    applyBrandingTheme(null, doc);
    assert.equal(current(), null);
  });
});

describe("first-paint branding cache", () => {
  it("stores the last organization's stylesheet and reads it back", () => {
    globalThis.localStorage = fakeStorage();
    const theme = deriveBrandingTheme("#b82132");
    assert.ok(theme);
    cacheBrandingTheme("org-a", theme, {
      display_name: "Fryto",
      primary: "#b82132",
      accent: null,
    });
    const cached = readCachedBranding("org-a");
    assert.equal(cached?.display_name, "Fryto");
    assert.equal(cached?.css, brandingCss(theme));
    assert.equal(readLastCachedBranding()?.primary, "#b82132");
  });

  it("ignores a tampered cached stylesheet", () => {
    globalThis.localStorage = fakeStorage();
    globalThis.localStorage.setItem(
      "falak-branding:org-a",
      JSON.stringify({
        primary: "#b82132",
        accent: null,
        css: "body{color:red}",
      }),
    );
    globalThis.localStorage.setItem("falak-branding:last", "org-a");
    assert.equal(readCachedBranding("org-a"), null);
    assert.equal(readLastCachedBranding(), null);
  });

  it("clears one organization and then every entry", () => {
    globalThis.localStorage = fakeStorage();
    const theme = deriveBrandingTheme("#b82132");
    assert.ok(theme);
    cacheBrandingTheme("org-a", theme, {
      display_name: "A",
      primary: "#b82132",
      accent: null,
    });
    cacheBrandingTheme("org-b", theme, {
      display_name: "B",
      primary: "#b82132",
      accent: null,
    });
    clearCachedBranding("org-a");
    assert.equal(readCachedBranding("org-a"), null);
    assert.equal(readCachedBranding("org-b")?.display_name, "B");
    clearCachedBranding();
    assert.equal(readCachedBranding("org-b"), null);
  });

  it("parses only the exact cached shape", () => {
    assert.equal(parseCachedBranding(null), null);
    assert.equal(parseCachedBranding("{"), null);
    assert.equal(
      parseCachedBranding(JSON.stringify({ primary: "#b82132" })),
      null,
    );
  });
});
