import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import { cleanup, renderWithProviders, screen } from "../../test/render";
import {
  ActivityRowSkeleton,
  ListPageSkeleton,
  MetricSkeleton,
  MobileRowsSkeleton,
  ReportsSkeleton,
  TableRowsSkeleton,
} from "./Skeletons";

describe("skeleton components", () => {
  afterEach(() => cleanup());

  it("renders neutral kit Skeleton slots with accessible loading labels", () => {
    const listView = renderWithProviders(<ListPageSkeleton rows={2} />);
    assert.equal(screen.getByRole("status").textContent, messages.fa.loading);
    assert.ok(
      listView.container.querySelectorAll('[data-slot="skeleton"]').length > 0,
    );
    cleanup();

    const reportsView = renderWithProviders(<ReportsSkeleton />);
    assert.equal(screen.getByRole("status").textContent, messages.fa.loading);
    assert.ok(
      reportsView.container.querySelectorAll('[data-slot="skeleton"]').length >
        0,
    );
    cleanup();

    const mobileView = renderWithProviders(<MobileRowsSkeleton rows={2} />);
    assert.ok(screen.getByText(messages.fa.loading));
    assert.ok(
      mobileView.container.querySelectorAll('[data-slot="skeleton"]').length >
        0,
    );
    cleanup();

    const tableView = renderWithProviders(
      <table>
        <tbody>
          <TableRowsSkeleton widths={["w-24", "w-16"]} rows={2} />
        </tbody>
      </table>,
    );
    assert.equal(screen.getAllByText(messages.fa.loading).length, 2);
    assert.equal(
      tableView.container.querySelectorAll('[data-slot="skeleton"]').length,
      4,
    );
    cleanup();

    const activityView = renderWithProviders(<ActivityRowSkeleton />);
    assert.ok(
      activityView.container.querySelectorAll('[data-slot="skeleton"]').length >
        0,
    );
    cleanup();

    const metricView = renderWithProviders(<MetricSkeleton />);
    assert.equal(
      metricView.container.querySelectorAll('[data-slot="skeleton"]').length,
      1,
    );
  });
});

/**
 * Happy DOM does not load `globals.css` and `check:ui` does not inspect CSS
 * rules, so keep the CSS guard confirming every kit `[data-slot="skeleton"]`
 * overrides the kit brand-accent default with neutral `var(--muted)` and
 * respects `prefers-reduced-motion`.
 */
describe("kit skeletons are neutral", () => {
  const css = fs.readFileSync(
    path.resolve(__dirname, "../../app/globals.css"),
    "utf8",
  );

  it("neutral sweep applies to every kit Skeleton, not only falak-skeleton", () => {
    const rule = css.match(
      /\[data-slot="skeleton"\],\s*\.falak-skeleton\s*\{([^}]*)\}/,
    );
    assert.ok(
      rule,
      'globals.css must style [data-slot="skeleton"] with .falak-skeleton',
    );
    assert.ok(
      rule[1]?.includes("var(--muted)"),
      "the neutral skeleton rule must use var(--muted)",
    );
  });

  it("reduced-motion block also covers every kit Skeleton", () => {
    assert.match(
      css,
      /@media \(prefers-reduced-motion: reduce\) \{\s*\[data-slot="skeleton"\],\s*\.falak-skeleton \{/,
      'the prefers-reduced-motion block must include [data-slot="skeleton"]',
    );
  });
});
