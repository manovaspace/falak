import assert from "node:assert/strict";
import { describe, it } from "node:test";
import {
  biomeAllowlistErrors,
  evaluateAllowlist,
  fixText,
  isLayoutClass,
  pascalCase,
  readKitExports,
  scanKitClash,
  scanSource,
  stripComments,
} from "./check-ui.mjs";

const TSX = "components/Sample.tsx";

/** "rule:line:col" for each violation of the given rule, col found from the needle. */
function hits(src, rule, rel = TSX) {
  return scanSource(rel, src)
    .filter((v) => rule === undefined || v.rule === rule)
    .map((v) => `${v.rule}:${v.line}:${v.col}`);
}

/** 1-based column of needle in the given line of src. */
function colOf(src, line, needle) {
  return src.split("\n")[line - 1].indexOf(needle) + 1;
}

describe("stripComments", () => {
  it("blanks line and block comments and keeps offsets and newlines", () => {
    const src = "a // gone\nb /* gone\nalso */ c";
    const out = stripComments(src);
    assert.equal(out.length, src.length);
    assert.equal(out.split("\n").length, 3);
    assert.ok(out.startsWith("a "));
    assert.ok(!out.includes("gone"));
    assert.ok(!out.includes("also"));
    assert.ok(out.endsWith(" c"));
  });

  it("keeps // inside string literals", () => {
    const src = 'const u = "https://example.com/#abc";';
    assert.equal(stripComments(src), src);
  });

  it("ends a quoted string at the newline so an apostrophe in JSX text does not hide later comments", () => {
    const src = "<p>Don't</p>\n// gone\n<button />";
    const out = stripComments(src);
    assert.ok(!out.includes("gone"));
    assert.ok(out.includes("<button />"));
  });

  it("keeps url-like text in CSS when line comments are off", () => {
    const src = "a { background: url(https://x.test/a.png); } /* note */";
    const out = stripComments(src, { lineComments: false });
    assert.ok(out.includes("https://x.test/a.png"));
    assert.ok(!out.includes("note"));
  });

  it("does not count commented-out code as violations", () => {
    const src = [
      "// <button className='x' />",
      "{/* <input /> */}",
      "const a = 1; // text-[11px]",
      "/* style={{ color: 'red' }} */",
    ].join("\n");
    assert.deepEqual(scanSource(TSX, src), []);
  });
});

describe("arbitrary-font-size", () => {
  it("flags text-[<n>px|rem|em] in any string, not only className", () => {
    const src = [
      '<p className="text-[11px] font-bold">x</p>',
      'const size = "text-[0.75rem]";',
      'const em = "md:text-[1.1em]";',
    ].join("\n");
    assert.deepEqual(hits(src, "arbitrary-font-size"), [
      `arbitrary-font-size:1:${colOf(src, 1, "text-[")}`,
      `arbitrary-font-size:2:${colOf(src, 2, "text-[")}`,
      `arbitrary-font-size:3:${colOf(src, 3, "text-[")}`,
    ]);
  });

  it("does not flag kit scale classes or non-length arbitrary text", () => {
    const src =
      '<p className="text-xs text-sm text-base text-[length:var(--x)]">x</p>';
    assert.deepEqual(hits(src, "arbitrary-font-size"), []);
  });
});

describe("arbitrary-px", () => {
  it("flags pixel arbitrary values on any utility, including negative values", () => {
    const src =
      '<div className="min-w-[220px] h-[52px] size-[22px] ring-[3px] -top-[-12px]" />';
    const found = scanSource(TSX, src).filter((v) => v.rule === "arbitrary-px");
    assert.deepEqual(
      found.map((v) => v.col),
      ["min-w-[", "h-[", "size-[", "ring-[", "-top-["].map((n) =>
        colOf(src, 1, n),
      ),
    );
  });

  it("leaves text-[<n>px] to arbitrary-font-size and ignores rem, var and env values", () => {
    const src = [
      '<p className="text-[11px] w-[var(--radix-popover-trigger-width)]" />',
      '<div className="pb-[env(safe-area-inset-bottom,0px)] w-[12rem]" />',
    ].join("\n");
    assert.deepEqual(hits(src, "arbitrary-px"), []);
  });
});

describe("inline-style", () => {
  it("flags style={{ in tsx", () => {
    const src = "<div style={{ width: props.w }} />";
    assert.deepEqual(hits(src, "inline-style"), [
      `inline-style:1:${colOf(src, 1, "style")}`,
    ]);
  });

  it("ignores a style object passed by reference and non-tsx files", () => {
    assert.deepEqual(hits("<div style={styles} />", "inline-style"), []);
    assert.deepEqual(
      hits("const s = { style={{ x: 1 }} };", "inline-style", "lib/x.ts"),
      [],
    );
  });
});

describe("raw-element", () => {
  it("flags each raw opening tag, including a tag that continues on the next line", () => {
    const src = [
      "<div>",
      "  <button",
      '    className="x"',
      "  >",
      "  </button>",
      "<input/>",
      "<textarea\n/>",
    ].join("\n");
    const found = scanSource(TSX, src).filter((v) => v.rule === "raw-element");
    assert.deepEqual(
      found.map((v) => [v.line, v.col, v.tag]),
      [
        [2, 3, "button"],
        [6, 1, "input"],
        [7, 1, "textarea"],
      ],
    );
  });

  it("ignores kit components, closing tags and longer tag names", () => {
    const src = "<Button /><buttonGroup /><selectable /></button>";
    assert.deepEqual(hits(src, "raw-element"), []);
  });

  it("gives a per-tag fix line", () => {
    assert.match(fixText("raw-element", { tag: "table" }), /EntityDataTable/);
    assert.match(fixText("raw-element", { tag: "button" }), /SegmentedControl/);
  });
});

describe("hex-color", () => {
  it("flags 3, 4, 6 and 8 digit colours in ts, tsx and css", () => {
    const tsx = 'const a = "#fff"; const b = <i className="#0b0b08" />;';
    const css = "a { color: #9aa1a8; }\nb { color: #abcd; }\n";
    assert.equal(hits(tsx, "hex-color").length, 2);
    assert.equal(hits(css, "hex-color", "app/globals.css").length, 2);
  });

  it("allows a literal colour as the value of a custom property in css", () => {
    const css = [
      ":root {",
      "  --faint: #9aa1a8;",
      "  --shadow: 0 1px 2px #1a1a1a0d;",
      "  --ring-fallback: var(--ring, #4285f4);",
      "}",
      ".dark { --line: #3a3a3a; color: red; --warn: #fca5a5; }",
    ].join("\n");
    assert.deepEqual(hits(css, "hex-color", "app/globals.css"), []);
  });

  it("flags a literal colour on an ordinary css property", () => {
    const css = ".chip {\n  color: #4a5750;\n}\n";
    assert.deepEqual(hits(css, "hex-color", "app/globals.css"), [
      `hex-color:2:${colOf(css, 2, "#4a5750")}`,
    ]);
  });

  it("flags a colour after a custom property in the same rule", () => {
    const css = ".a { --x: red; color: #abc; }";
    assert.deepEqual(hits(css, "hex-color", "app/x.css"), [
      `hex-color:1:${colOf(css, 1, "#abc")}`,
    ]);
  });

  it("flags a var() fallback in an ordinary rule even though the var is a token", () => {
    const css =
      ".sheet-option__icon--neutral {\n  color: var(--muted-foreground, #4a5750);\n}\n";
    assert.deepEqual(hits(css, "hex-color", "app/globals.css"), [
      `hex-color:2:${colOf(css, 2, "#4a5750")}`,
    ]);
  });

  it("keeps ts and tsx behaviour: a colour in a --name string is still flagged", () => {
    const tsx = 'const css = "--gold: #e9aa35;";';
    assert.deepEqual(hits(tsx, "hex-color"), [
      `hex-color:1:${colOf(tsx, 1, "#e9aa35")}`,
    ]);
    const ts = "const c = '--brand: #2563eb';";
    assert.equal(hits(ts, "hex-color", "lib/x.ts").length, 1);
  });

  it("ignores URL and anchor fragments, HTML entities and non-hex text", () => {
    const src = [
      '<a href="#main">x</a>',
      '<a href="#faq-list">x</a>',
      'const u = "https://x.test/#a1b2c3";',
      "const e = &#123;;",
      "const z = `#zzz`;",
    ].join("\n");
    assert.deepEqual(hits(src, "hex-color"), []);
  });

  it("ignores colours inside CSS comments", () => {
    assert.deepEqual(
      hits("/* #fff */ a { color: red; }", "hex-color", "app/x.css"),
      [],
    );
  });
});

describe("font-mono", () => {
  it("flags font-mono on a className that is not code, kbd, pre or samp", () => {
    const src = '<p className="mt-1 font-mono text-xs" />';
    assert.deepEqual(hits(src, "font-mono"), [
      `font-mono:1:${colOf(src, 1, "font-mono")}`,
    ]);
    assert.equal(
      hits("<span className={cn('font-mono')} />", "font-mono").length,
      1,
    );
  });

  it("allows font-mono on code, kbd, pre and samp", () => {
    const src = [
      '<code className="font-mono">a</code>',
      '<kbd className="font-mono">b</kbd>',
      '<pre className="font-mono">c</pre>',
      '<samp className="font-mono">d</samp>',
    ].join("\n");
    assert.deepEqual(hits(src, "font-mono"), []);
  });

  it("checks the element that carries the className, not its ancestors", () => {
    const src = '<code><span className="font-mono">x</span></code>';
    assert.deepEqual(hits(src, "font-mono"), [
      `font-mono:1:${colOf(src, 1, "font-mono")}`,
    ]);
  });

  it("ignores tabular-nums and font-mono outside a className attribute", () => {
    const src = '<p className="tabular-nums" data-x="font-mono" />';
    assert.deepEqual(hits(src, "font-mono"), []);
  });
});

describe("pascalCase", () => {
  it("converts kebab and snake basenames and keeps PascalCase", () => {
    assert.equal(pascalCase("org-picker"), "OrgPicker");
    assert.equal(pascalCase("access_blocked"), "AccessBlocked");
    assert.equal(pascalCase("Sheet"), "Sheet");
    assert.equal(pascalCase("org-switch-list"), "OrgSwitchList");
  });
});

describe("kit-name-clash", () => {
  const kit = new Map([
    ["Sheet", ""],
    ["Badge", ""],
    ["WorkspaceSwitcher", "/experimental"],
  ]);

  it("flags a components file whose PascalCase name is a kit export, at its declaration", () => {
    const src =
      '"use client";\n\nexport function Sheet() {\n  return null;\n}\n';
    const found = scanKitClash("components/Sheet.tsx", src, kit);
    assert.equal(found.length, 1);
    assert.equal(found[0].rule, "kit-name-clash");
    assert.equal(found[0].line, 3);
    assert.equal(found[0].snippet, "export function Sheet() {");
    assert.equal(found[0].kitName, "Sheet");
    assert.equal(found[0].kitSubpath, "");
  });

  it("matches kebab-case basenames and reports the kit subpath in the fix line", () => {
    const found = scanKitClash(
      "components/workspace-switcher.tsx",
      "export function WorkspaceSwitcher() {}",
      kit,
    );
    assert.equal(found.length, 1);
    assert.equal(found[0].kitSubpath, "/experimental");
    assert.match(
      fixText("kit-name-clash", found[0]),
      /from @manovaspace\/ui\/experimental/,
    );
  });

  it("ignores the filename rule outside components and modules, non-ts files and names not in the kit", () => {
    assert.deepEqual(scanKitClash("lib/Sheet.tsx", "export {}", kit), []);
    assert.deepEqual(
      scanKitClash("components/Sheet.css", "export {}", kit),
      [],
    );
    assert.deepEqual(
      scanKitClash("components/Other.tsx", "export {}", kit),
      [],
    );
  });
});

describe("kit-name-clash on exported declarations", () => {
  const kit = new Map([
    ["Sheet", ""],
    ["Badge", ""],
    ["WorkspaceSwitcher", "/experimental"],
  ]);

  it("flags an exported function named like a kit export, at the declaration", () => {
    const src = "export function Sheet() {\n  return null;\n}\n";
    const found = scanKitClash("components/Thing.tsx", src, kit);
    assert.equal(found.length, 1);
    assert.equal(found[0].rule, "kit-name-clash");
    assert.equal(found[0].line, 1);
    assert.equal(found[0].col, 1);
    assert.equal(found[0].snippet, "export function Sheet() {");
    assert.equal(found[0].kitName, "Sheet");
    assert.equal(found[0].kitSubpath, "");
  });

  it("flags an exported const, default function, async function and class named like a kit export", () => {
    const at = (src) =>
      scanKitClash("lib/thing.ts", src, kit).map((v) => [
        v.line,
        v.col,
        v.kitName,
      ]);
    assert.deepEqual(at("\nexport const Sheet = () => null;"), [
      [2, 1, "Sheet"],
    ]);
    assert.deepEqual(at("export default function Badge() {}"), [
      [1, 1, "Badge"],
    ]);
    assert.deepEqual(at("export async function Badge() {}"), [[1, 1, "Badge"]]);
    assert.deepEqual(at("export class Sheet {}"), [[1, 1, "Sheet"]]);
  });

  it("applies outside components and modules", () => {
    const found = scanKitClash(
      "lib/thing.ts",
      "export function Sheet() {}",
      kit,
    );
    assert.equal(found.length, 1);
    assert.equal(found[0].file, "lib/thing.ts");
  });

  it("flags an export list specifier and honours the as alias", () => {
    const src = "export { Foo as Badge };";
    const found = scanKitClash("lib/thing.ts", src, kit);
    assert.equal(found.length, 1);
    assert.equal(found[0].kitName, "Badge");
    assert.equal(found[0].line, 1);
    assert.equal(found[0].col, 10);
    assert.equal(found[0].snippet, src);
  });

  it("does not flag a kit name that is only the local name behind an alias", () => {
    assert.deepEqual(
      scanKitClash("lib/thing.ts", "export { Badge as Chip };", kit),
      [],
    );
  });

  it("does not flag a non-exported local declaration", () => {
    const src =
      "function Badge() {\n  return null;\n}\nconst Sheet = 1;\nexport const local = Badge;\n";
    assert.deepEqual(scanKitClash("components/Thing.tsx", src, kit), []);
    assert.deepEqual(scanKitClash("lib/thing.ts", src, kit), []);
  });

  it("reports a filename clash and a same-name export once, at the filename finding", () => {
    const src = "export { Sheet as Sheet };\n\nexport function Sheet() {}\n";
    const found = scanKitClash("components/Sheet.tsx", src, kit);
    assert.equal(found.length, 1);
    assert.equal(found[0].line, 3);
    assert.equal(found[0].kitName, "Sheet");
  });

  it("reports one finding per kit name when several exports share it", () => {
    const src = "export const Badge = 1;\nexport { Foo as Badge };\n";
    const found = scanKitClash("lib/thing.ts", src, kit);
    assert.equal(found.length, 1);
    assert.equal(found[0].line, 1);
  });

  it("does not flag exports in comments, or non-kit names", () => {
    const src =
      "// export function Badge() {}\n/* export const Sheet = 1; */\nexport const Other = 1;\n";
    assert.deepEqual(scanKitClash("lib/thing.ts", src, kit), []);
    assert.deepEqual(
      scanKitClash(
        "lib/thing.ts",
        "export function Other() {}\nexport { Other as Chip };",
        kit,
      ),
      [],
    );
  });

  it("flags PriceInput and EntityPickerTrigger via kit aliases", () => {
    const priceHits = scanKitClash(
      "components/PriceInput.tsx",
      "export const PriceInput = () => null;",
      kit,
    );
    assert.equal(priceHits.length, 1);
    assert.equal(priceHits[0].kitName, "AmountInput");
    assert.equal(priceHits[0].kitSubpath, "");

    const triggerHits = scanKitClash(
      "components/wizards/EntityPicker.tsx",
      "export function EntityPickerTrigger() { return null; }",
      kit,
    );
    assert.equal(triggerHits.length, 1);
    assert.equal(triggerHits[0].kitName, "PickerTrigger");
    assert.equal(triggerHits[0].kitSubpath, "");
  });
});

describe("kit-look-override", () => {
  it("allows layout utilities and responsive/direction prefixes on @manovaspace/ui components", () => {
    const src = [
      'import { Button, Card } from "@manovaspace/ui";',
      'import { WheelDatePicker } from "@manovaspace/ui/experimental";',
      "export function Demo() {",
      "  return (",
      "    <>",
      '      <Card className="w-full min-w-0 max-w-3xl flex flex-col grid grid-cols-2 col-span-2 row-span-1 gap-2 order-1 justify-between items-center content-center self-end place-items-center shrink-0 grow basis-1/2" />',
      '      <Button className="m-1 ms-2 me-2 mt-3 mb-4 mx-auto my-2 -ms-1.5 hidden sr-only sticky relative z-10 overflow-hidden truncate sm:w-1/2 md:flex-row lg:hidden rtl:ms-2 ltr:me-2" />',
      '      <WheelDatePicker className="w-full mt-2" />',
      "    </>",
      "  );",
      "}",
    ].join("\n");
    assert.deepEqual(hits(src, "kit-look-override"), []);
  });

  it("flags look overrides (colors, borders, shadows, radius, height/size, typography, opacity, divide)", () => {
    const src = [
      'import { Badge, Button } from "@manovaspace/ui";',
      'import { Textarea } from "@manovaspace/ui/experimental";',
      "export function Demo() {",
      "  return (",
      "    <>",
      '      <Button className="bg-card text-destructive border-border ring-2 shadow-lg rounded-lg h-10 min-h-11 max-h-60 size-9" />',
      '      <Badge className="text-xs text-sm text-base text-lg text-xl text-2xl font-normal font-medium font-semibold font-bold font-extrabold opacity-50 divide-y" />',
      '      <Textarea className="hover:bg-muted focus-visible:ring-2" />',
      "    </>",
      "  );",
      "}",
    ].join("\n");
    const found = scanSource(TSX, src).filter(
      (v) => v.rule === "kit-look-override",
    );
    assert.deepEqual(
      found.map((v) => v.className),
      [
        "bg-card",
        "text-destructive",
        "border-border",
        "ring-2",
        "shadow-lg",
        "rounded-lg",
        "h-10",
        "min-h-11",
        "max-h-60",
        "size-9",
        "text-xs",
        "text-sm",
        "text-base",
        "text-lg",
        "text-xl",
        "text-2xl",
        "font-normal",
        "font-medium",
        "font-semibold",
        "font-bold",
        "font-extrabold",
        "opacity-50",
        "divide-y",
        "hover:bg-muted",
        "focus-visible:ring-2",
      ],
    );
    assert.match(fixText("kit-look-override", found[0]), /layout classes only/);
  });

  it("handles cn(...), conditional strings, template literals, and array join", () => {
    const src = [
      'import { Button, cn } from "@manovaspace/ui";',
      "export function Demo({ active, err }: { active: boolean; err: boolean }) {",
      "  return (",
      "    <Button",
      "      className={cn(",
      '        "w-full mt-2",',
      '        active ? "bg-primary text-white" : "w-auto",',
      '        err && "border-destructive",',
      "        `gap-2 $" + '{err ? "rounded-xl" : "shrink-0"}`,',
      '        ["flex-1", active ? "shadow-md" : "min-w-0"].join(" "),',
      "      )}",
      "    />",
      "  );",
      "}",
    ].join("\n");
    const found = scanSource(TSX, src).filter(
      (v) => v.rule === "kit-look-override",
    );
    assert.deepEqual(
      found.map((v) => v.className),
      [
        "bg-primary",
        "text-white",
        "border-destructive",
        "rounded-xl",
        "shadow-md",
      ],
    );
  });

  it("supports aliased and namespace imports and ignores non-kit components and HTML elements", () => {
    const src = [
      'import { Button as KitButton } from "@manovaspace/ui";',
      'import * as UI from "@manovaspace/ui/experimental";',
      'import type { ButtonProps } from "@manovaspace/ui";',
      "function LocalCard({ className }: { className?: string }) { return <div className={className} />; }",
      "export function Demo(props: ButtonProps) {",
      "  return (",
      '    <div className="bg-card rounded-lg h-10">',
      '      <LocalCard className="bg-muted text-sm" />',
      '      <KitButton className="bg-card" data-x="rounded-lg" {...props} />',
      '      <UI.Textarea className="h-24" />',
      "    </div>",
      "  );",
      "}",
    ].join("\n");
    const found = scanSource(TSX, src).filter(
      (v) => v.rule === "kit-look-override",
    );
    assert.deepEqual(
      found.map((v) => [v.line, v.className]),
      [
        [9, "bg-card"],
        [10, "h-24"],
      ],
    );
  });

  it("isLayoutClass rejects look utilities and arbitrary variants", () => {
    assert.equal(isLayoutClass("w-full"), true);
    assert.equal(isLayoutClass("sm:max-w-40"), true);
    assert.equal(isLayoutClass("rtl:-ms-2"), true);
    assert.equal(isLayoutClass("w-[var(--radix-popover-trigger-width)]"), true);
    assert.equal(isLayoutClass("min-h-11"), false);
    assert.equal(isLayoutClass("max-h-60"), false);
    assert.equal(isLayoutClass("hover:bg-muted"), false);
    assert.equal(isLayoutClass("[&>button]:min-h-11"), false);
  });
});

describe("readKitExports (real installed @manovaspace/ui)", () => {
  const names = readKitExports();

  it("returns Button, Sheet and Dialog from the installed kit", () => {
    for (const name of ["Button", "Sheet", "Dialog"]) {
      assert.ok(names.has(name), `${name} missing from kit exports`);
    }
    assert.equal(names.get("Button"), "");
  });

  it("keeps only PascalCase names and drops *Props types and lowercase exports", () => {
    assert.equal(names.has("ButtonProps"), false);
    assert.equal(names.has("cn"), false);
    for (const name of names.keys()) {
      assert.match(name, /^[A-Z]/);
      assert.equal(name.endsWith("Props"), false);
    }
  });
});

describe("allowlist evaluation", () => {
  const v = (file, line) => ({
    rule: "inline-style",
    file,
    line,
    col: 1,
    snippet: "",
  });
  const scanned = new Set(["components/A.tsx", "components/B.tsx"]);

  it("accepts exactly the allowed count", () => {
    const res = evaluateAllowlist(
      "inline-style",
      [v("components/A.tsx", 1), v("components/A.tsx", 2)],
      { "components/A.tsx": { count: 2, reason: "runtime width" } },
      scanned,
    );
    assert.deepEqual(res.failing, []);
    assert.equal(res.allowed, 2);
    assert.deepEqual(res.errors, []);
  });

  it("fails and reports every violation when a file has more than its allowed count", () => {
    const list = [
      v("components/A.tsx", 1),
      v("components/A.tsx", 2),
      v("components/A.tsx", 3),
    ];
    const res = evaluateAllowlist(
      "inline-style",
      list,
      { "components/A.tsx": { count: 2, reason: "runtime width" } },
      scanned,
    );
    assert.equal(res.failing.length, 3);
    assert.equal(res.allowed, 0);
    assert.deepEqual(res.errors, []);
  });

  it("reports a stale allowlist when a file has fewer violations than its count", () => {
    const res = evaluateAllowlist(
      "inline-style",
      [v("components/A.tsx", 1)],
      { "components/A.tsx": { count: 2, reason: "runtime width" } },
      scanned,
    );
    assert.equal(res.errors.length, 1);
    assert.match(
      res.errors[0].message,
      /stale allowlist: lower count to 1 or remove the entry/,
    );
  });

  it("reports a stale entry for a file with no violations", () => {
    const res = evaluateAllowlist(
      "inline-style",
      [],
      { "components/B.tsx": { count: 1, reason: "runtime width" } },
      scanned,
    );
    assert.match(res.errors[0].message, /lower count to 0 or remove the entry/);
  });

  it("rejects entries without a reason, with a bad count, or for a file that is not scanned", () => {
    const bad = evaluateAllowlist(
      "inline-style",
      [v("components/A.tsx", 1)],
      {
        "components/A.tsx": { count: 1, reason: "" },
        "components/Gone.tsx": { count: 1, reason: "moved" },
      },
      scanned,
    );
    assert.ok(bad.errors.some((e) => /reason is required/.test(e.message)));
    assert.ok(bad.errors.some((e) => /not scanned/.test(e.message)));
    const count = evaluateAllowlist(
      "inline-style",
      [],
      { "components/B.tsx": { count: 0, reason: "x" } },
      scanned,
    );
    assert.ok(
      count.errors.some((e) => /count must be an integer >= 1/.test(e.message)),
    );
  });

  it("requires an issue URL for kit-name-clash, raw-element and kit-look-override", () => {
    const missing = evaluateAllowlist(
      "kit-name-clash",
      [v("components/A.tsx", 1)],
      { "components/A.tsx": { count: 1, reason: "behaviour gap" } },
      scanned,
    );
    assert.ok(
      missing.errors.some((e) =>
        /issue \(GitHub issue URL\) is required/.test(e.message),
      ),
    );
    const missingLook = evaluateAllowlist(
      "kit-look-override",
      [v("components/A.tsx", 1)],
      { "components/A.tsx": { count: 1, reason: "pre-ADR-078" } },
      scanned,
    );
    assert.ok(
      missingLook.errors.some((e) =>
        /issue \(GitHub issue URL\) is required/.test(e.message),
      ),
    );
    const ok = evaluateAllowlist(
      "kit-name-clash",
      [v("components/A.tsx", 1)],
      {
        "components/A.tsx": {
          count: 1,
          reason: "behaviour gap",
          issue: "https://github.com/manovaspace/design-system/issues/12",
        },
      },
      scanned,
    );
    assert.deepEqual(ok.errors, []);
  });
});

describe("biome allowlist sync", () => {
  const allowed = { "w-[var(--x)]": "radix var" };
  const biome = (classes) => ({
    overrides: [
      {
        includes: ["apps/web/src/**"],
        linter: {
          rules: {
            nursery: {
              noTailwindArbitraryValue: {
                level: "error",
                options: { allowedClasses: classes },
              },
            },
          },
        },
      },
    ],
  });

  it("passes when biome.json and the allow object hold the same classes", () => {
    assert.deepEqual(
      biomeAllowlistErrors(biome(["w-[var(--x)]"]), allowed),
      [],
    );
  });

  it("names the classes missing on each side", () => {
    const errors = biomeAllowlistErrors(
      biome(["pb-[env(safe-area-inset-bottom,0px)]"]),
      allowed,
    );
    assert.equal(errors.length, 1);
    assert.match(
      errors[0].message,
      /missing in biome\.json: \["w-\[var\(--x\)\]"\]/,
    );
    assert.match(
      errors[0].message,
      /missing in scripts\/check-ui\.allow\.mjs: \["pb-\[env/,
    );
  });

  it("fails when the override is missing", () => {
    assert.equal(biomeAllowlistErrors({ overrides: [] }, allowed).length, 1);
  });
});
