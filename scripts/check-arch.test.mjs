import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { describe, it } from "node:test";
import { hasUseClientDirective, importsOf, runAll } from "./check-arch.mjs";

function tree(files) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "check-arch-"));
  for (const [rel, text] of Object.entries(files)) {
    const abs = path.join(dir, rel);
    fs.mkdirSync(path.dirname(abs), { recursive: true });
    fs.writeFileSync(abs, text);
  }
  return dir;
}

describe("importsOf", () => {
  it("reads static, side-effect, re-export and dynamic imports", () => {
    const text = [
      'import a from "react";',
      'import "./side.css";',
      'export { b } from "../components/X";',
      'const c = await import("@tanstack/react-query");',
    ].join("\n");
    assert.deepEqual(importsOf(text).sort(), [
      "../components/X",
      "./side.css",
      "@tanstack/react-query",
      "react",
    ]);
  });
});

describe("runAll", () => {
  it("fails a lib file that imports a component", () => {
    const dir = tree({
      "lib/op.ts": 'import type { X } from "../components/Icon";\n',
      "components/Icon.tsx": "export type X = 1;\n",
    });
    const r = runAll(dir);
    assert.deepEqual(
      r.failing.map((f) => [f.rule, f.file]),
      [["lib-no-components", "lib/op.ts"]],
    );
  });

  it("passes a lib file that imports a sibling lib module", () => {
    const dir = tree({
      "lib/a.ts": 'import { b } from "./b";\n',
      "lib/b.ts": "",
    });
    assert.equal(runAll(dir).failing.length, 0);
  });

  it("lets only app routes and the shell import shell/", () => {
    const dir = tree({
      "shell/AppShell.tsx":
        'import { X } from "./AppDrawer";\nimport { Y } from "../features/org";\n',
      "shell/AppDrawer.tsx": 'import { Z } from "../features/org/api/keys";\n',
      "app/layout.tsx": 'import { AppShell } from "../shell/AppShell";\n',
      "features/org/index.ts": "export const Y = 1;\n",
      "features/org/api/keys.ts": "export const Z = 1;\n",
      "components/Bad.tsx": 'import { AppShell } from "../shell/AppShell";\n',
    });
    const r = runAll(dir);
    assert.deepEqual(r.failing.map((f) => `${f.rule}:${f.file}`).sort(), [
      "feature-public-api:shell/AppDrawer.tsx",
      "shell-only-from-app:components/Bad.tsx",
    ]);
  });

  it("keeps feature model, fetchers and keys free of React and TanStack Query", () => {
    const dir = tree({
      "features/org/model/x.ts": 'import { useState } from "react";\n',
      "features/org/model/x.test.ts":
        'import { QueryClient } from "@tanstack/react-query";\n',
      "features/org/api/keys.ts":
        'import { useQuery } from "@tanstack/react-query";\n',
      "features/org/api/x.fetchers.ts":
        'import { Button } from "@manovaspace/ui";\n',
      "features/org/api/x.ts":
        'import { useQuery } from "@tanstack/react-query";\n',
    });
    const r = runAll(dir);
    assert.deepEqual(r.failing.map((f) => f.file).sort(), [
      "features/org/api/keys.ts",
      "features/org/api/x.fetchers.ts",
      "features/org/model/x.ts",
    ]);
  });

  it("fails a shared module that imports a component, and passes one that imports lib", () => {
    const srcDir = tree({
      "shared/bad.ts": 'import { Row } from "../components/Row";',
      "shared/good.ts": 'import { x } from "../lib/x";',
    });
    const result = runAll(srcDir);
    const rules = result.failing.map((f) => `${f.rule}:${f.file}`);
    assert.deepEqual(rules, ["shared-no-components:shared/bad.ts"]);
  });

  it("fails a component that imports TanStack Query directly", () => {
    const dir = tree({
      "components/Page.tsx":
        'import { useQuery } from "@tanstack/react-query";\n',
    });
    assert.deepEqual(
      runAll(dir).failing.map((f) => f.rule),
      ["components-no-query-client"],
    );
  });

  it("fails a feature component that imports TanStack Query, and passes a feature hook file", () => {
    const q = 'import { useQuery } from "@tanstack/react-query";\n';
    const dir = tree({
      "features/me/Page.tsx": q,
      "features/me/page-query.ts": q,
    });
    assert.deepEqual(
      runAll(dir).failing.map((f) => `${f.rule}:${f.file}`),
      ["components-no-query-client:features/me/Page.tsx"],
    );
  });

  it("fails lib, shared and modules files that import a feature", () => {
    const dir = tree({
      "lib/a.ts": 'import { x } from "../features/org";',
      "shared/b.ts": 'import { x } from "../features/me/x";',
      "modules/c.ts": 'import { x } from "../features/people/y";',
    });
    assert.deepEqual(
      runAll(dir)
        .failing.map((f) => `${f.rule}:${f.file}`)
        .sort(),
      [
        "lower-layers-no-features:lib/a.ts",
        "lower-layers-no-features:modules/c.ts",
        "lower-layers-no-features:shared/b.ts",
      ],
    );
  });

  it("lets code enter another feature only through its index", () => {
    const dir = tree({
      "features/org/index.ts": 'export { A } from "./members/A";',
      "features/org/members/A.tsx": 'import { B } from "../settings/B";',
      "features/people/Bad.tsx": 'import { A } from "../org/members/A";',
      "features/people/Good.tsx": 'import { A } from "../org";',
      "components/Bad.tsx": 'import { A } from "../features/org/members/A";',
      "components/Good.tsx": 'import { A } from "../features/org/index";',
      "app/(ops)/org/page.tsx":
        'import { A } from "../../../features/org/members/A";',
    });
    assert.deepEqual(
      runAll(dir)
        .failing.map((f) => `${f.rule}:${f.file}`)
        .sort(),
      [
        "feature-public-api:components/Bad.tsx",
        "feature-public-api:features/people/Bad.tsx",
      ],
    );
  });
});

describe("no-generated-global-client", () => {
  it("fails the generated global client in any file, tests included", () => {
    const dir = tree({
      "lib/a.ts":
        'import { client } from "@falak/core/api/generated/client";\n',
      "lib/a.test.ts":
        'import { client } from "@falak/core/api/generated/client";\n',
      "components/B.tsx":
        'import { client } from "@falak/core/api/generated/client.gen";\n',
      "features/org/api/c.ts":
        'const d = await import("@falak/core/api/generated/client/sub");\n',
    });
    assert.deepEqual(
      runAll(dir)
        .failing.map((f) => `${f.rule}:${f.file}`)
        .sort(),
      [
        "no-generated-global-client:components/B.tsx",
        "no-generated-global-client:features/org/api/c.ts",
        "no-generated-global-client:lib/a.test.ts",
        "no-generated-global-client:lib/a.ts",
      ],
    );
  });

  it("allows type-only imports from api/generated and its index", () => {
    const dir = tree({
      "lib/a.ts": 'import type { Member } from "@falak/core/api/generated";\n',
      "features/org/api/b.ts":
        'import type { Branding } from "@falak/core/api/generated/index";\n',
    });
    assert.equal(runAll(dir).failing.length, 0);
  });
});

describe("api-client-from-shared", () => {
  it("fails non-test files outside shared/ that import the core API client", () => {
    const dir = tree({
      "components/Page.tsx":
        'import { OpsApiClient } from "@falak/core/api/client";\n',
      "lib/op.ts": 'import type { Client } from "@falak/core/api/client";\n',
      "features/org/api/x.ts": 'export * from "@falak/core/api/client";\n',
    });
    assert.deepEqual(
      runAll(dir)
        .failing.map((f) => `${f.rule}:${f.file}`)
        .sort(),
      [
        "api-client-from-shared:components/Page.tsx",
        "api-client-from-shared:features/org/api/x.ts",
        "api-client-from-shared:lib/op.ts",
      ],
    );
  });

  it("allows shared/ and test files to import the core API client", () => {
    const dir = tree({
      "shared/api.ts":
        'import { OpsApiClient } from "@falak/core/api/client";\n',
      "features/org/model/iam.test.ts":
        'import { OpsApiClient, OpsApiError } from "@falak/core/api/client";\n',
    });
    assert.equal(runAll(dir).failing.length, 0);
  });
});

describe("route files are server components", () => {
  it("detects the use client directive after leading comments and whitespace", () => {
    assert.equal(
      hasUseClientDirective('"use client";\nexport default 1;'),
      true,
    );
    assert.equal(
      hasUseClientDirective("// note\n/* header */\n\n'use client'\n"),
      true,
    );
    assert.equal(
      hasUseClientDirective('import X from "./x";\n"use client";\n'),
      false,
    );
    assert.equal(hasUseClientDirective("export default 1;\n"), false);
  });

  it("fails a page.tsx or layout.tsx under app/ that starts with the directive", () => {
    const dir = tree({
      "app/(ops)/page.tsx": '"use client";\nexport default 1;\n',
      "app/(ops)/layout.tsx": "export default 1;\n",
      "app/(ops)/error.tsx": '"use client";\nexport default 1;\n',
      "app/global-error.tsx": '"use client";\nexport default 1;\n',
      "features/x/Screen.tsx": '"use client";\nexport default 1;\n',
    });
    assert.deepEqual(
      runAll(dir)
        .failing.map((f) => `${f.rule}:${f.file}`)
        .sort(),
      ["route-use-client:app/(ops)/page.tsx"],
    );
  });

  it("passes when no route file carries the directive", () => {
    const dir = tree({
      "app/(ops)/page.tsx": "export default function P() { return null; }\n",
    });
    assert.equal(runAll(dir).failing.length, 0);
  });
});
