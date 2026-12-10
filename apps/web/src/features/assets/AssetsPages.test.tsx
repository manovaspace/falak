import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type {
  Asset,
  AssetClass,
  AssetCount,
  AssetCountView,
  AssetDraft,
  AssetReminder,
} from "@falak/core/api/generated";
import { waitFor } from "@testing-library/react";
import { messages } from "../../lib/i18n";
import { opsApi } from "../../shared/api";
import {
  cleanup,
  fireEvent,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../test/render";
import AssetDetailPage from "./AssetDetailPage";
import AssetsPage from "./AssetsPage";
import AssetCountsPage from "./counts/AssetCountsPage";

function mockOps(
  overrides: Record<string, (...args: never[]) => unknown>,
): () => void {
  const target = opsApi as unknown as Record<string, unknown>;
  const restorers: Array<() => void> = [];
  for (const [key, fn] of Object.entries(overrides)) {
    const hadOwn = Object.hasOwn(target, key);
    const prev = target[key];
    target[key] = fn;
    restorers.push(() => {
      if (hadOwn) target[key] = prev;
      else delete target[key];
    });
  }
  return () => {
    for (const restore of restorers.reverse()) restore();
  };
}

const SAMPLE_CLASS: AssetClass = {
  id: "cls-1",
  name: "یخچال صنعتی",
  depreciation_method: "straight_line",
  useful_life_months: 60,
  residual_percent: 10,
  service_interval_days: 90,
  is_active: true,
  created_at: "2026-12-01T00:00:00Z",
  updated_at: "2026-12-01T00:00:00Z",
};

const MASKED_ASSET: Asset = {
  id: "asset-1",
  class_id: "cls-1",
  code: "AST-0001",
  name: "یخچال ویترینی",
  site_id: "site-1",
  location_label: "آشپزخانه",
  ownership: "owned",
  acquired_on: "2026-12-01",
  acquisition: "purchase",
  cost_masked: true,
  qr_payload: '{"code":"AST-0001","path":"/assets/asset-1"}',
  quantity: 1,
  status: "in_service",
  status_at: "2026-12-01T00:00:00Z",
  version: 2,
};

const SAMPLE_DRAFT: AssetDraft = {
  id: "draft-1",
  source_expense_id: "exp-1",
  source_line_id: "line-1",
  unit_index: 1,
  site_id: "site-1",
  description: "مخلوط‌کن صنعتی",
  quantity: 1,
  split: "per_unit",
  cost_masked: true,
  currency_code: "IRR",
  acquired_on: "2026-12-02",
  status: "open",
  version: 1,
  created_at: "2026-12-02T00:00:00Z",
};

const SAMPLE_COUNT: AssetCount = {
  id: "cnt-1",
  site_id: "site-1",
  status: "open",
  opened_by: "user-1",
  opened_at: "2026-12-05T10:00:00Z",
  created_at: "2026-12-05T10:00:00Z",
  updated_at: "2026-12-05T10:00:00Z",
};

const SAMPLE_COUNT_VIEW: AssetCountView = {
  ...SAMPLE_COUNT,
  lines: [
    {
      id: "line-1",
      count_id: "cnt-1",
      asset_id: "asset-1",
      result: "damaged",
      recorded_by: "user-1",
      recorded_at: "2026-12-05T10:05:00Z",
      proposed_resolution: "in_repair",
      discrepancy_id: "disc-1",
    },
  ],
};

const SAMPLE_REMINDER: AssetReminder = {
  asset_id: "asset-1",
  code: "AST-0001",
  name: "یخچال ویترینی",
  site_id: "site-1",
  kind: "warranty",
  due_on: "2026-12-20",
  days_left: 5,
};

describe("Assets UI screens", () => {
  let restoreApi: (() => void) | null = null;

  afterEach(() => {
    restoreApi?.();
    restoreApi = null;
    cleanup();
    resetTestSession();
  });

  it("gates /assets, /assets/[id], and /assets/counts behind assets.read", () => {
    seedTestSession(["inventory.balance.read"]);
    renderWithNavigation(<AssetsPage />);
    assert.ok(screen.getByText(messages.fa.noAccess));
    cleanup();

    renderWithNavigation(<AssetDetailPage id="asset-1" />);
    assert.ok(screen.getByText(messages.fa.noAccess));
    cleanup();

    renderWithNavigation(<AssetCountsPage />);
    assert.ok(screen.getByText(messages.fa.noAccess));
  });

  it("renders /assets list with masked cost and hides create button without assets.write", async () => {
    seedTestSession(["assets.read", "structure.sites.read"]);
    restoreApi = mockOps({
      listSites: async () => [
        { id: "site-1", name: "شعبه مرکزی", active: true },
      ],
      listAssetClasses: async () => [SAMPLE_CLASS],
      listAssetDrafts: async () => ({ items: [SAMPLE_DRAFT] }),
      listAssets: async () => ({
        items: [MASKED_ASSET],
        page: 1,
        page_size: 50,
        total: 1,
      }),
    });

    renderWithNavigation(<AssetsPage />);
    const matches = await screen.findAllByText(
      "یخچال ویترینی",
      {},
      { timeout: 2000 },
    );
    assert.ok(matches.length >= 1);
    assert.ok(
      screen.getAllByText(messages.fa.assetsCostMaskedBadge).length >= 1,
    );
    assert.equal(
      screen.queryByRole("button", { name: messages.fa.assetsNewAction }),
      null,
    );

    // Switch to drafts tab and verify draft row renders without write buttons
    fireEvent.click(screen.getByText(/ثبت‌نشده‌ها/));
    assert.ok(await screen.findByText("مخلوط‌کن صنعتی"));
    assert.equal(
      screen.queryByRole("button", {
        name: messages.fa.assetsDraftCompleteAction,
      }),
      null,
    );
  });

  it("shows create action and draft complete/dismiss actions when assets.write is granted", async () => {
    seedTestSession(["assets.read", "assets.write", "structure.sites.read"]);
    restoreApi = mockOps({
      listSites: async () => [
        { id: "site-1", name: "شعبه مرکزی", active: true },
      ],
      listAssetClasses: async () => [SAMPLE_CLASS],
      listAssetDrafts: async () => ({ items: [SAMPLE_DRAFT] }),
      listAssets: async () => ({
        items: [MASKED_ASSET],
        page: 1,
        page_size: 50,
        total: 1,
      }),
    });

    renderWithNavigation(<AssetsPage />, { searchParams: "tab=drafts" });
    assert.ok(await screen.findByText("مخلوط‌کن صنعتی"));
    assert.ok(
      screen.getByRole("button", {
        name: messages.fa.assetsDraftCompleteAction,
      }),
    );
    assert.ok(
      screen.getByRole("button", {
        name: messages.fa.assetsDraftDismissAction,
      }),
    );
  });

  it("renders /assets/[id] detail with masked cost notice and action buttons gated by permissions", async () => {
    seedTestSession([
      "assets.read",
      "assets.write",
      "assets.move",
      "structure.sites.read",
    ]);
    restoreApi = mockOps({
      listSites: async () => [
        { id: "site-1", name: "شعبه مرکزی", active: true },
      ],
      listAssetClasses: async () => [SAMPLE_CLASS],
      getAsset: async () => MASKED_ASSET,
      listAssetLinks: async () => ({ items: [] }),
    });

    renderWithNavigation(<AssetDetailPage id="asset-1" />);
    assert.ok(await screen.findByText("یخچال صنعتی"));
    assert.ok(screen.getByText(messages.fa.assetsCostMaskedHint));
    assert.ok(
      screen.getByRole("button", { name: messages.fa.assetsEditAction }),
    );
    assert.ok(
      screen.getByRole("button", { name: messages.fa.assetsMoveAction }),
    );
    assert.ok(
      screen.getByRole("button", { name: messages.fa.assetsStatusAction }),
    );
  });

  it("renders /assets/counts list and gates open count action on assets.counts.manage", async () => {
    seedTestSession([
      "assets.read",
      "assets.counts.manage",
      "discrepancies.read",
      "structure.sites.read",
    ]);
    restoreApi = mockOps({
      listSites: async () => [
        { id: "site-1", name: "شعبه مرکزی", active: true },
      ],
      listAssetCounts: async () => [SAMPLE_COUNT],
      getAssetCount: async () => SAMPLE_COUNT_VIEW,
      listAssets: async () => ({
        items: [MASKED_ASSET],
        page: 1,
        page_size: 50,
        total: 1,
      }),
    });

    renderWithNavigation(<AssetCountsPage />);
    assert.ok(await screen.findByText("شعبه مرکزی"));
    assert.ok(
      screen.getAllByRole("button", { name: messages.fa.assetsCountsNewAction })
        .length >= 1,
    );

    fireEvent.click(screen.getByText("شعبه مرکزی"));
    assert.ok(await screen.findByText(messages.fa.assetsCountsDetailTitle));
    assert.ok(await screen.findByText(messages.fa.assetsCountsResultDamaged));
    assert.ok(
      screen.getByRole("link", {
        name: messages.fa.assetsCountsOpenDiscrepancy,
      }),
    );
  });

  it("renders classes tab, reminders tab, and QR scan lookup sheet", async () => {
    seedTestSession([
      "assets.read",
      "assets.classes.manage",
      "structure.sites.read",
    ]);
    const pushed: string[] = [];
    const scannedCodes: string[] = [];
    restoreApi = mockOps({
      listSites: async () => [
        { id: "site-1", name: "شعبه مرکزی", active: true },
      ],
      listAssetClasses: async () => [SAMPLE_CLASS],
      listAssetDrafts: async () => ({ items: [] }),
      listAssetReminders: async () => ({ items: [SAMPLE_REMINDER] }),
      listAssets: async () => ({
        items: [],
        page: 1,
        page_size: 50,
        total: 0,
      }),
      scanAsset: async (code: string) => {
        scannedCodes.push(code);
        return MASKED_ASSET;
      },
    });

    renderWithNavigation(<AssetsPage />, {
      searchParams: "tab=classes",
      router: {
        push: (href: string) => {
          pushed.push(href);
        },
      },
    });
    assert.ok(await screen.findByText("یخچال صنعتی"));
    assert.ok(
      screen.getByRole("button", { name: messages.fa.assetsClassesNewAction }),
    );

    fireEvent.click(screen.getByText(messages.fa.assetsTabReminders));
    assert.ok(await screen.findByText("یخچال ویترینی"));

    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.assetsScanAction }),
    );
    assert.ok(await screen.findByText(messages.fa.assetsScanTitle));
    const input = screen.getByLabelText(messages.fa.assetsScanCodeLabel);
    fireEvent.change(input, { target: { value: "AST-0001" } });
    fireEvent.click(
      screen.getByRole("button", { name: messages.fa.assetsScanSubmit }),
    );
    await waitFor(() => {
      assert.deepEqual(scannedCodes, ["AST-0001"]);
      assert.deepEqual(pushed, ["/assets/asset-1"]);
    });
  });
});
