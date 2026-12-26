import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { messages } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import { discrepancyKeys } from "./api/keys";
import type { DiscrepancyRecord } from "./api/types";
import { DiscrepancyDetailSheet } from "./DiscrepancyDetailSheet";

const OPEN: DiscrepancyRecord = {
  id: "11111111-1111-4111-8111-111111111111",
  org_id: "org-1",
  site_id: null,
  kind: "quantity_short",
  status: "open",
  expected: "120",
  actual: "100",
  difference: "20",
  unit: "unit",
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

const OTHER: DiscrepancyRecord = {
  ...OPEN,
  id: "22222222-2222-4222-8222-222222222222",
  kind: "price_variance",
};

type ResolveArgs = Parameters<typeof opsApi.resolveDiscrepancy>;

describe("discrepancy detail sheet", () => {
  const origMembers = opsApi.listDiscrepancyMembers.bind(opsApi);
  const origHistory = opsApi.listDiscrepancyHistory.bind(opsApi);
  const origResolve = opsApi.resolveDiscrepancy.bind(opsApi);
  let resolveCalls: ResolveArgs[] = [];

  function stubApi() {
    opsApi.listDiscrepancyMembers = async () => ({
      items: [
        { subject: "user-1", display_name: "Sara Ahmadi" },
        { subject: "user-2", display_name: "Reza Karimi" },
      ],
    });
    opsApi.listDiscrepancyHistory = async () => ({ items: [] });
    opsApi.resolveDiscrepancy = async (...args: ResolveArgs) => {
      resolveCalls.push(args);
      const [id, body] = args;
      return {
        ...OPEN,
        id,
        status: "resolved",
        resolution_kind: body.resolution_kind,
        resolution_note: body.resolution_note ?? null,
        resolved_by_subject: "user-1",
        resolved_at: "2026-12-08T08:00:00Z",
        ref_summaries: undefined,
      };
    };
  }

  function renderSheet(
    record: DiscrepancyRecord,
    options: {
      queueIds?: string[];
      onOpen?: (id: string) => void;
      onClose?: () => void;
    } = {},
  ) {
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(discrepancyKeys.detail(record.id), record);
    queryClient.setQueryData(discrepancyKeys.history(record.id), {
      items: [],
    });
    return renderWithNavigation(
      <DiscrepancyDetailSheet
        id={record.id}
        queueIds={options.queueIds ?? [record.id]}
        onOpen={options.onOpen ?? (() => {})}
        onClose={options.onClose ?? (() => {})}
      />,
      { queryClient, pathname: "/finance/discrepancies" },
    );
  }

  afterEach(() => {
    cleanup();
    resetTestSession();
    resolveCalls = [];
    opsApi.listDiscrepancyMembers = origMembers;
    opsApi.listDiscrepancyHistory = origHistory;
    opsApi.resolveDiscrepancy = origResolve;
  });

  it("shows Next only after a save, never on the open item", async () => {
    seedTestSession(["discrepancies.read", "discrepancies.resolve"]);
    stubApi();
    const opened: string[] = [];
    renderSheet(OPEN, {
      queueIds: [OPEN.id, OTHER.id],
      onOpen: (id) => opened.push(id),
    });

    assert.equal(
      screen.queryByRole("button", { name: messages.fa.discrepancyNextAction }),
      null,
    );

    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.discrepancyResolutionCorrected,
      }),
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.discrepancyResolveSubmit,
      }),
    );

    const next = await screen.findByRole("button", {
      name: messages.fa.discrepancyNextAction,
    });
    assert.ok(screen.getByText(messages.fa.discrepancyResolvedSaved));
    fireEvent.click(next);
    assert.deepEqual(opened, [OTHER.id]);
    assert.equal(resolveCalls.length, 1);
  });

  it("shows the no-more-items copy instead of Next at the end of the queue", async () => {
    seedTestSession(["discrepancies.read", "discrepancies.resolve"]);
    stubApi();
    renderSheet(OPEN, { queueIds: [OPEN.id] });

    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.discrepancyResolutionCorrected,
      }),
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.discrepancyResolveSubmit,
      }),
    );

    assert.ok(await screen.findByText(messages.fa.discrepancyNoNext));
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.discrepancyNextAction }),
      null,
    );
  });

  it("hides the editing controls without discrepancies.resolve", () => {
    seedTestSession(["discrepancies.read"]);
    stubApi();
    renderSheet(OPEN);

    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.discrepancyResolutionCorrected,
      }),
      null,
    );
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.discrepancyResolveSubmit,
      }),
      null,
    );
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.discrepancySaveAssignment,
      }),
      null,
    );
    assert.equal(document.querySelector("textarea"), null);
  });

  it("sends nothing when the required note is blank", () => {
    seedTestSession(["discrepancies.read", "discrepancies.resolve"]);
    stubApi();
    renderSheet(OPEN);

    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.discrepancyResolutionWrittenOff,
      }),
    );
    fireEvent.click(
      screen.getByRole("button", {
        name: messages.fa.discrepancyResolveSubmit,
      }),
    );

    assert.ok(screen.getByText(messages.fa.discrepancyNoteRequired));
    assert.equal(resolveCalls.length, 0);
    assert.ok(document.querySelector("textarea"));
  });

  it("resolves assignee, actor and resolver names via /discrepancies/members without IAM perms", async () => {
    seedTestSession(["discrepancies.read"]);
    stubApi();
    const resolvedRecord: DiscrepancyRecord = {
      ...OPEN,
      status: "resolved",
      assignee_subject: "user-2",
      resolution_kind: "corrected",
      resolved_by_subject: "user-1",
      resolved_at: "2026-12-08T08:00:00Z",
    };
    const queryClient = makeTestQueryClient();
    queryClient.setQueryData(
      discrepancyKeys.detail(resolvedRecord.id),
      resolvedRecord,
    );
    queryClient.setQueryData(discrepancyKeys.history(resolvedRecord.id), {
      items: [
        {
          id: "hist-1",
          discrepancy_id: resolvedRecord.id,
          event_kind: "resolved",
          actor_subject: "user-1",
          created_at: "2026-12-08T08:00:00Z",
        },
      ],
    });
    renderWithNavigation(
      <DiscrepancyDetailSheet
        id={resolvedRecord.id}
        queueIds={[resolvedRecord.id]}
        onOpen={() => {}}
        onClose={() => {}}
      />,
      { queryClient, pathname: "/finance/discrepancies" },
    );

    assert.ok(await screen.findByText("Reza Karimi"));
    assert.ok(screen.getByText("Sara Ahmadi"));
  });

  it("shows an Add unit conversion link for open missing_conversion discrepancies", () => {
    seedTestSession(["discrepancies.read"]);
    stubApi();
    const missingConv: DiscrepancyRecord = {
      ...OPEN,
      kind: "price_variance",
      source_refs: [
        {
          module: "finance",
          type: "document_line_conversion",
          id: "line-1",
          version: 0,
        },
      ],
    };
    renderSheet(missingConv);

    const link = screen.getByRole("link", {
      name: messages.fa.discrepancyAddUnitConversion,
    });
    assert.equal(link.getAttribute("href"), "/inventory/catalog/items");
  });

  it("hides the Add unit conversion link on unrelated discrepancies", () => {
    seedTestSession(["discrepancies.read"]);
    stubApi();
    renderSheet(OPEN);

    assert.equal(
      screen.queryByRole("link", {
        name: messages.fa.discrepancyAddUnitConversion,
      }),
      null,
    );
  });
});
