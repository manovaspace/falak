import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import {
  cleanup,
  makeTestQueryClient,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { discrepancyKeys } from "./api/keys";
import type { DiscrepancyRecord, DiscrepancyRecordPage } from "./api/types";
import DiscrepanciesPage from "./DiscrepanciesPage";
import { parseInboxState, toListQuery } from "./model/inbox-query";

const OLDEST: DiscrepancyRecord = {
  id: "11111111-1111-4111-8111-111111111111",
  org_id: "org-1",
  site_id: null,
  kind: "cash_over_short",
  status: "open",
  expected: "100",
  actual: "90",
  difference: "10",
  unit: "toman",
  detected_at: "2026-11-01T10:00:00Z",
  assigned_role: "site_manager",
  assignee_subject: null,
  due_on: "2026-11-05",
  source_refs: [],
  resulting_refs: [],
  allowed_actions: [],
  created_at: "2026-11-01T10:00:00Z",
  updated_at: "2026-11-01T10:00:00Z",
};

const NEWER: DiscrepancyRecord = {
  ...OLDEST,
  id: "22222222-2222-4222-8222-222222222222",
  kind: "quantity_short",
  detected_at: "2026-11-20T10:00:00Z",
  due_on: null,
};

const LIST_PAGE: DiscrepancyRecordPage = {
  items: [OLDEST, NEWER],
  page: 1,
  page_size: 50,
  total: 2,
};

const EMPTY_PAGE: DiscrepancyRecordPage = {
  items: [],
  page: 1,
  page_size: 50,
  total: 0,
};

const SUMMARY = {
  total_open: 2,
  overdue_count: 1,
  by_module: [{ module: "finance", open_count: 2 }],
  by_site: [{ site_id: null, open_count: 2 }],
};

/** A query client seeded for the list the page will request for `search`. */
function seededClient(search: string, page: DiscrepancyRecordPage) {
  const queryClient = makeTestQueryClient();
  const state = parseInboxState(new URLSearchParams(search));
  queryClient.setQueryData(
    discrepancyKeys.list(toListQuery(state, { page: 1, pageSize: 50 })),
    page,
  );
  queryClient.setQueryData(discrepancyKeys.summary(), SUMMARY);
  return queryClient;
}

describe("discrepancies inbox page", () => {
  afterEach(() => {
    cleanup();
    resetTestSession();
  });

  it("defaults to open items, oldest first, with the open status chip", () => {
    seedTestSession(["discrepancies.read"]);
    const { container } = renderWithNavigation(
      <DiscrepanciesPage lockedModule="finance" />,
      {
        queryClient: seededClient("module=finance", LIST_PAGE),
        pathname: "/finance/discrepancies",
      },
    );

    assert.ok(
      screen.getAllByText(messages.fa.discrepancyStatusOpen).length > 0,
    );
    const ids = Array.from(container.querySelectorAll("[data-row-id]")).map(
      (row) => row.getAttribute("data-row-id"),
    );
    // Mobile cards and the desktop table both render; the first pass is the cards.
    assert.deepEqual(ids.slice(0, 2), [OLDEST.id, NEWER.id]);
  });

  it("renders the Persian and English empty copy from the catalog", () => {
    seedTestSession(["discrepancies.read"]);
    renderWithNavigation(<DiscrepanciesPage lockedModule="finance" />, {
      queryClient: seededClient("module=finance", EMPTY_PAGE),
      pathname: "/finance/discrepancies",
      locale: "en",
    });

    assert.ok(screen.getByText(messages.en.discrepancyEmptyTitle));
    assert.ok(screen.getByText(messages.en.discrepancyEmptyHint));
  });

  it("shows the no-match copy and the reset action when a filter has no rows", () => {
    seedTestSession(["discrepancies.read"]);
    renderWithNavigation(<DiscrepanciesPage lockedModule="finance" />, {
      queryClient: seededClient("status=resolved&module=finance", EMPTY_PAGE),
      pathname: "/finance/discrepancies",
      searchParams: "status=resolved",
    });

    assert.ok(screen.getByText(messages.fa.discrepancyNoMatch));
    assert.ok(screen.getByRole("button", { name: messages.fa.resetFilters }));
    assert.equal(screen.queryByText(messages.fa.discrepancyEmptyTitle), null);
  });

  it("treats an unfiltered locked module inbox as empty instead of no-match", () => {
    seedTestSession(["discrepancies.read"]);

    renderWithNavigation(<DiscrepanciesPage lockedModule="finance" />, {
      queryClient: seededClient("module=finance", EMPTY_PAGE),
      pathname: "/finance/discrepancies",
    });

    assert.ok(screen.getByText(messages.fa.discrepancyEmptyTitle));
    assert.equal(screen.queryByText(messages.fa.discrepancyNoMatch), null);
  });

  it("renders the not-allowed screen without discrepancies.read", () => {
    seedTestSession([]);
    renderWithNavigation(<DiscrepanciesPage />, {
      queryClient: seededClient("", LIST_PAGE),
      pathname: "/finance/discrepancies",
    });

    assert.ok(screen.getByText(messages.fa.noAccess));
    assert.equal(screen.queryByText(messages.fa.discrepancyEmptyTitle), null);
  });
});
