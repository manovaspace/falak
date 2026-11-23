import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("Workspace opener page", () => {
  const fileContent = fs.readFileSync(
    path.resolve(__dirname, "page.tsx"),
    "utf-8",
  );

  it("is a server component that reads the host and never signs in", () => {
    assert.ok(!fileContent.includes('"use client"'));
    assert.ok(fileContent.includes('from "next/headers"'));
    assert.ok(fileContent.includes('get("host")'));
    assert.ok(!fileContent.includes("lib/auth"));
    assert.ok(!fileContent.includes("fetch("));
    assert.ok(!fileContent.includes("style={"), "no raw inline styles");
  });

  it("derives the suffix from the product host with a local default", () => {
    assert.ok(fileContent.includes("productHost("));
    assert.ok(fileContent.includes("product.bareHost"));
    assert.ok(fileContent.includes('".falak.manova.space"'));
  });

  it("renders the opener form and the privacy link", () => {
    assert.ok(fileContent.includes("<OpenWorkspaceForm suffix={suffix} />"));
    assert.ok(fileContent.includes('href="/privacy"'));
    assert.ok(fileContent.includes("حریم خصوصی"));
  });

  it("uses the fixed Persian title, description and English line", () => {
    assert.ok(fileContent.includes("فضای کاری خود را باز کنید"));
    assert.ok(
      fileContent.includes(
        "نشانی فضای کاری سازمان‌تان را وارد کنید. اگر آن را نمی‌دانید، از",
      ),
    );
    assert.ok(
      fileContent.includes(`<span lang="en" dir="ltr" className="mt-2 block">`),
    );
    assert.ok(
      fileContent.includes("Enter your organization's workspace address."),
    );
  });

  it("exports the Falak metadata and renders one main and no h1 of its own", () => {
    assert.ok(fileContent.includes('title: "فلک · Falak"'));
    assert.equal(fileContent.match(/<main\b/g)?.length ?? 0, 1);
    assert.equal(fileContent.match(/<h1\b/g)?.length ?? 0, 0);
  });
});
