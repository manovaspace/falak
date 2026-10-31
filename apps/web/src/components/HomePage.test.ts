import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { describe, it } from "node:test";

describe("HomePage failure states", () => {
  const componentPath = path.resolve(__dirname, "./HomePage.tsx");
  const content = fs.readFileSync(componentPath, "utf-8");

  it("maps the summary and ledger queries through queryViewState", () => {
    assert.ok(
      content.includes("queryViewState"),
      "HomePage must use the shared query-state helper",
    );
    assert.ok(
      content.includes("countsState") && content.includes("recentState"),
      "Both the counters and the recent list keep their own state",
    );
  });

  it("renders the counters only from a ready state", () => {
    const readyBranch = content.indexOf('countsState === "ready"');
    const countValue = content.indexOf(
      "formatNumber(todayCounts[action], locale)",
    );
    const errorBranch = content.indexOf('countsState === "error"', readyBranch);

    assert.ok(readyBranch >= 0, "The count must be gated on ready state");
    assert.ok(
      countValue > readyBranch && countValue < errorBranch,
      "The count value must sit inside the ready branch, not the error branch",
    );
    assert.ok(
      !content.includes("todayCounts[action] ?? 0") &&
        !content.includes("todayCounts[action] : 0") &&
        !content.includes("isError ? 0"),
      "A failed counter query must never fall back to a literal 0",
    );
  });

  it("shows a dash, an alert and one retry for both requests on error", () => {
    const errorCountStart = content.indexOf('countsState === "error" ? (');
    const errorCountEnd = content.indexOf(") : (", errorCountStart);
    const errorCount = content.slice(errorCountStart, errorCountEnd);

    assert.ok(errorCount.includes("—"), "The failed counter shows a dash");
    assert.ok(
      !/\b0\b/.test(errorCount),
      "The failed counter must not render a literal zero",
    );
    assert.match(content, /countsState === "error"[\s\S]{0,80}—/);
    assert.ok(
      content.includes('message={t("homeLoadFailed")}'),
      "The error copy must come from i18n",
    );
    assert.ok(
      content.includes("onRetry={retryHome}"),
      "The alert retries the dashboard",
    );
    assert.ok(
      content.includes("retryCounts()") && content.includes("retryRecent()"),
      "One retry must refetch both the summary and the ledger",
    );
  });

  it("keeps a genuine empty day distinct from a failure", () => {
    assert.ok(content.includes('recentState === "empty"'));
    assert.ok(
      content.includes('t("noActivityToday")'),
      "An empty day keeps its quiet-day copy",
    );
  });
});
