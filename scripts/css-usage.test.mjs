import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import {
  checkUsage,
  collectClassDefs,
  collectSources,
  computeUsage,
  scanJs,
  selectorClasses,
} from "./css-usage.mjs";

function tree(files) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "css-usage-"));
  for (const [rel, text] of Object.entries(files)) {
    const abs = path.join(dir, rel);
    fs.mkdirSync(path.dirname(abs), { recursive: true });
    fs.writeFileSync(abs, text);
  }
  return dir;
}

const names = (defs) => defs.map((d) => d.cls).sort();

// One source file in the shape computeUsage expects.
const js = (rel, text) => ({ rel, mode: "js", text });
const raw = (rel, text) => ({ rel, mode: "raw", text });

describe("selectorClasses", () => {
  it("reads compound and descendant class selectors", () => {
    assert.deepEqual(
      selectorClasses(".btn.primary .icon > .label").map((c) => c.cls),
      ["btn", "primary", "icon", "label"],
    );
  });

  it("reads classes under :hover and ignores pseudo names", () => {
    assert.deepEqual(
      selectorClasses(".card:hover::after").map((c) => c.cls),
      ["card"],
    );
  });

  it("ignores class-like text inside attribute values", () => {
    assert.deepEqual(
      selectorClasses('[data-x=".fake"] .real[data-y="a.b"]').map((c) => c.cls),
      ["real"],
    );
  });

  it("flags a class inside :not() as a negation", () => {
    assert.deepEqual(selectorClasses(".host:not(.flag)"), [
      { cls: "host", inPseudo: false },
      { cls: "flag", inPseudo: true },
    ]);
  });

  it("flags a class inside :has() and :is()", () => {
    const found = selectorClasses(".a:has(> .b) .c:is(.d)");
    assert.deepEqual(
      found.map((c) => [c.cls, c.inPseudo]),
      [
        ["a", false],
        ["b", true],
        ["c", false],
        ["d", true],
      ],
    );
  });
});

describe("collectClassDefs", () => {
  it("collects classes from plain, compound and comma-separated rules", () => {
    const css = ".a, .b .c {\n  color: red;\n}\n.d.e {\n  color: blue;\n}\n";
    assert.deepEqual(names(collectClassDefs(css)), ["a", "b", "c", "d", "e"]);
  });

  it("collects classes inside @media, @layer and .dark contexts", () => {
    const css = [
      "@layer base {\n  .x {\n    margin: 0;\n  }\n}",
      "@media (min-width: 640px) {\n  .y {\n    margin: 0;\n  }\n}",
      ".dark .z {\n  color: white;\n}",
      ".dark.dark {\n  --input: black;\n}",
    ].join("\n");
    assert.deepEqual(names(collectClassDefs(css)), [
      "dark",
      "dark",
      "dark",
      "x",
      "y",
      "z",
    ]);
  });

  it("reports the line of each rule", () => {
    const css = "/* one\n two */\n.first {\n}\n\n.second {\n}\n";
    const defs = collectClassDefs(css);
    assert.deepEqual(
      defs.map((d) => [d.cls, d.line]),
      [
        ["first", 3],
        ["second", 6],
      ],
    );
  });

  it("ignores classes in comments and keyframes", () => {
    const css =
      "/* .ghost { } */\n@keyframes spin {\n  from { opacity: 0; }\n  to { opacity: 1; }\n}\n.real {\n}\n";
    assert.deepEqual(names(collectClassDefs(css)), ["real"]);
  });

  it("counts an @utility name as a class", () => {
    const css = "@utility scrollbar-none {\n  scrollbar-width: none;\n}\n";
    assert.deepEqual(names(collectClassDefs(css)), ["scrollbar-none"]);
  });

  it("marks a class that only appears in :not() as inPseudo", () => {
    const defs = collectClassDefs(
      ".transaction-lines:not(.ui-row-list) {\n}\n",
    );
    assert.deepEqual(
      defs.map((d) => [d.cls, d.inPseudo]),
      [
        ["transaction-lines", false],
        ["ui-row-list", true],
      ],
    );
  });
});

describe("scanJs", () => {
  it("returns string and template contents and skips comments", () => {
    const src = [
      "// const hidden = 'line-comment';",
      "/* block-comment */",
      "const a = 'one two';",
      // biome-ignore lint/suspicious/noTemplateCurlyInString: the source under test is a template literal
      "const b = `three ${x} four`;",
    ].join("\n");
    const texts = scanJs(src).map((s) => [s.kind, s.text]);
    assert.deepEqual(texts, [
      ["str", "one two"],
      ["tpl-head", "three "],
      ["tpl-tail", " four"],
    ]);
  });

  it("does not let a regular expression hide a later string", () => {
    const src = "const re = /'/g;\nconst s = 'kept';\n";
    const texts = scanJs(src).map((s) => s.text);
    assert.deepEqual(texts, ["kept"]);
  });

  it("reads JSX attribute strings and nested braces inside a substitution", () => {
    // biome-ignore lint/suspicious/noTemplateCurlyInString: the source under test is JSX text
    const src = '<p className="card active" data-x={`a ${ {k: 1}.k } b`} />';
    const texts = scanJs(src).map((s) => s.text);
    assert.deepEqual(texts, ["card active", "a ", " b"]);
  });
});

describe("computeUsage", () => {
  const css = [
    ".alpha {\n}",
    ".beta {\n}",
    ".gamma {\n}",
    ".action-card--brand {\n}",
    ".item-avatar--green {\n}",
  ].join("\n");

  it("counts exact whole-token references and the folders that hold them", () => {
    const rows = computeUsage({
      css,
      sources: [
        js("apps/web/src/a/One.tsx", '<p className="alpha alpha" />;'),
        js("apps/web/src/b/Two.tsx", "const c = 'alpha';"),
      ],
    });
    const alpha = rows.find((r) => r.cls === "alpha");
    assert.equal(alpha.refs, 3);
    assert.equal(alpha.dynamic, 0);
    assert.deepEqual(alpha.folders, ["apps/web/src/a", "apps/web/src/b"]);
  });

  it("does not match a class that is only part of a longer token", () => {
    const rows = computeUsage({
      css,
      sources: [js("apps/web/src/a/One.tsx", "const x = 'alphabet beta-x';")],
    });
    assert.equal(rows.find((r) => r.cls === "alpha").refs, 0);
    assert.equal(rows.find((r) => r.cls === "beta").refs, 0);
  });

  it("matches a template prefix to every class with that prefix", () => {
    const rows = computeUsage({
      css,
      sources: [
        // biome-ignore lint/suspicious/noTemplateCurlyInString: the source under test is a template literal
        js("apps/web/src/a/Card.tsx", "const cls = `action-card--${tone}`;"),
      ],
    });
    const brand = rows.find((r) => r.cls === "action-card--brand");
    assert.equal(brand.refs, 1);
    assert.equal(brand.dynamic, 1);
    assert.equal(rows.find((r) => r.cls === "item-avatar--green").refs, 0);
  });

  it("matches a concatenated prefix", () => {
    const rows = computeUsage({
      css,
      sources: [
        js("apps/web/src/a/Avatar.tsx", 'const c = "item-avatar--" + tone;'),
      ],
    });
    assert.equal(rows.find((r) => r.cls === "item-avatar--green").dynamic, 1);
  });

  it("counts raw text in packages as a reference", () => {
    const rows = computeUsage({
      css,
      sources: [raw("packages/ui/README.md", "use the gamma class")],
    });
    assert.equal(rows.find((r) => r.cls === "gamma").refs, 1);
  });

  it("keeps a class whose only use is a mention in a non-test source", () => {
    const rows = computeUsage({
      css,
      sources: [raw("apps/web/src/app/extra.css", ".beta { }")],
    });
    assert.equal(rows.find((r) => r.cls === "beta").refs, 1);
  });
});

describe("checkUsage", () => {
  const rows = [
    { cls: "dead", lines: [10], refs: 0, dynamic: 0, folders: [] },
    { cls: "live", lines: [20], refs: 2, dynamic: 0, folders: ["x"] },
    { cls: "kept", lines: [30], refs: 0, dynamic: 0, folders: [] },
  ];

  it("fails an unreferenced class with no allowance", () => {
    const r = checkUsage(rows, { kept: "asserted by a test" });
    assert.deepEqual(
      r.failing.map((x) => x.cls),
      ["dead"],
    );
    assert.deepEqual(r.stale, []);
  });

  it("passes an unreferenced class that has an allowance with a reason", () => {
    const r = checkUsage(rows, { dead: "kept for a reason", kept: "a reason" });
    assert.deepEqual(r.failing, []);
    assert.deepEqual(r.stale, []);
  });

  it("fails an allowance for a class that is referenced now", () => {
    const r = checkUsage(rows, {
      live: "old reason",
      kept: "a reason",
      dead: "x",
    });
    assert.deepEqual(r.stale, [{ cls: "live", why: "now referenced (2)" }]);
  });

  it("fails an allowance for a class that is no longer defined", () => {
    const r = checkUsage(rows, {
      gone: "removed",
      kept: "a reason",
      dead: "x",
    });
    assert.deepEqual(r.stale, [
      { cls: "gone", why: "not defined in globals.css" },
    ]);
  });

  it("fails an allowance with an empty reason", () => {
    const r = checkUsage(rows, { kept: "  ", dead: "x" });
    assert.deepEqual(r.stale, [{ cls: "kept", why: "no reason given" }]);
  });
});

describe("collectSources", () => {
  it("reads product, storybook and package files, but not tests or globals.css", () => {
    const root = tree({
      "apps/web/src/app/globals.css": ".own {}",
      "apps/web/src/app/tokens.css": ":root {}",
      "apps/web/src/features/Page.tsx": "const a = 'x';",
      "apps/web/src/features/Page.test.tsx": "const a = 'y';",
      "apps/storybook/src/Story.tsx": "const a = 'z';",
      "packages/core/README.md": "mention",
      "apps/web/node_modules/pkg/index.tsx": "const a = 'n';",
    });
    const sources = collectSources(root)
      .map((s) => [s.rel, s.mode])
      .sort((a, b) => (a[0] < b[0] ? -1 : 1));
    assert.deepEqual(sources, [
      ["apps/storybook/src/Story.tsx", "js"],
      ["apps/web/src/app/tokens.css", "raw"],
      ["apps/web/src/features/Page.tsx", "js"],
      ["packages/core/README.md", "raw"],
    ]);
  });

  it("does not count a class used only in storybook-static build output", () => {
    const root = tree({
      "apps/storybook/src/Story.tsx": "const a = 'live';",
      "apps/storybook/storybook-static/globals.css": ".only-built {}",
      "apps/storybook/storybook-static/main.js": "const a = 'only-built';",
    });
    const rows = computeUsage({
      css: ".only-built {\n}\n.live {\n}\n",
      sources: collectSources(root),
    });
    assert.equal(rows.find((r) => r.cls === "only-built").refs, 0);
    assert.equal(rows.find((r) => r.cls === "live").refs, 1);
  });
});
