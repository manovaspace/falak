import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  applyDocumentIcon,
  DEFAULT_ICON_HREF,
  documentTitle,
  tenantDisplayName,
  tenantInitials,
} from "./document";

type FakeLink = {
  tagName: string;
  rel: string;
  href: string;
  dataset: Record<string, string>;
  remove: () => void;
};

function fakeDocument() {
  const links: FakeLink[] = [];
  const doc = {
    head: {
      appendChild(link: FakeLink) {
        links.push(link);
      },
    },
    createElement(tag: string) {
      return {
        tagName: tag.toUpperCase(),
        rel: "",
        href: "",
        dataset: {},
        remove() {
          const index = links.indexOf(this as unknown as FakeLink);
          if (index >= 0) links.splice(index, 1);
        },
      } satisfies FakeLink;
    },
    querySelector(selector: string) {
      if (selector.includes("apple-touch-icon")) {
        return (
          links.find(
            (link) =>
              link.rel === "apple-touch-icon" &&
              link.dataset.tenantBranding === "icon",
          ) ?? null
        );
      }
      if (selector.includes('rel="icon"')) {
        return links.find((link) => link.rel === "icon") ?? null;
      }
      return null;
    },
  };
  return { doc: doc as unknown as Document, links };
}

describe("tenant identity", () => {
  it("uses the display name and falls back to the product name", () => {
    assert.equal(
      tenantDisplayName({ display_name: "  Fryto  " }, "Fryto"),
      "Fryto",
    );
    assert.equal(tenantDisplayName({ display_name: "  " }, "Fryto"), "Fryto");
    assert.equal(tenantDisplayName(null, "Fryto"), "Fryto");
  });

  it("derives initials from the first two words", () => {
    assert.equal(tenantInitials("Fryto Ops"), "FO");
    assert.equal(tenantInitials("فرایـتو"), "ف");
    assert.equal(tenantInitials("  "), "");
  });

  it("prefixes the document title with the tenant name", () => {
    assert.equal(
      documentTitle("Fryto", "Inventory, made simple"),
      "Fryto · Inventory, made simple | Fryto Ops",
    );
  });

  it("sets and resets the favicon and apple-touch icon", () => {
    const { doc, links } = fakeDocument();
    applyDocumentIcon("blob:tenant-icon", doc);
    const icon = links.find((link) => link.rel === "icon");
    const apple = links.find((link) => link.rel === "apple-touch-icon");
    assert.equal(icon?.href, "blob:tenant-icon");
    assert.equal(icon?.dataset.tenantBranding, "icon");
    assert.equal(apple?.href, "blob:tenant-icon");

    applyDocumentIcon(null, doc);
    assert.equal(icon?.href, DEFAULT_ICON_HREF);
    assert.equal(icon?.dataset.tenantBranding, undefined);
    assert.equal(
      links.some((link) => link.rel === "apple-touch-icon"),
      false,
    );
  });
});
