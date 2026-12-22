import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import type { ModuleLauncher, PlanStatus } from "@falak/core/api/generated";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  fireEvent,
  makeTestQueryClient,
  renderWithProviders,
  resetTestSession,
  screen,
  seedTestSession,
  within,
} from "../../../test/render";
import { PlanPage } from "./PlanPage";

const SAMPLE_PLAN_STATUS: PlanStatus = {
  plan: {
    key: "pro",
    name_fa: "حرفه‌ای",
    name_en: "Pro",
    state: "active",
  },
  meters: [
    { meter: "seats", used: 3, limit: 10 },
    { meter: "active_items", used: 8, limit: 10 },
    { meter: "expenses_per_month", used: 20, limit: 20 },
    { meter: "storage_bytes", used: 512 * 1024 * 1024, limit: null },
  ],
};

const SAMPLE_MODULES: ModuleLauncher = {
  can_manage: true,
  modules: [
    {
      key: "inventory",
      name_fa: "انبار",
      name_en: "Inventory",
      description_fa: "مدیریت کالا و انبار",
      description_en: "Items and stock",
      icon: "box",
      state: "enabled",
      request: null,
    },
    {
      key: "finance",
      name_fa: "مالی",
      name_en: "Finance",
      description_fa: "هزینه‌ها و پرداخت‌ها",
      description_en: "Transactions and payments",
      icon: "receipt",
      state: "available",
      request: null,
    },
    {
      key: "people",
      name_fa: "افراد",
      name_en: "People",
      description_fa: "پرسنل و حقوق",
      description_en: "Staff and payroll",
      icon: "people",
      state: "not_in_plan",
      request: null,
    },
  ],
};

describe("PlanPage", () => {
  const originalGetPlanStatus = opsApi.getPlanStatus.bind(opsApi);
  const originalListModules = opsApi.listModules.bind(opsApi);

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.getPlanStatus = originalGetPlanStatus;
    opsApi.listModules = originalListModules;
  });

  it("shows loading skeletons and fallback heading while plan and modules are pending", () => {
    opsApi.getPlanStatus = () => new Promise(() => {});
    opsApi.listModules = () => new Promise(() => {});

    renderWithProviders(<PlanPage />, { queryClient: makeTestQueryClient() });

    assert.ok(
      screen.getByRole("heading", { level: 2, name: messages.fa.planNone }),
    );
    assert.ok(
      screen.getByRole("heading", {
        level: 2,
        name: messages.fa.modulesTitle,
      }),
    );
    assert.ok(
      document.querySelector('[aria-busy="true"]'),
      "Modules section must expose aria-busy while pending",
    );
  });

  it("shows error alerts when loading fails and retries plan status", async () => {
    let planCalls = 0;
    opsApi.getPlanStatus = async () => {
      planCalls += 1;
      if (planCalls === 1) throw new Error("plan failure");
      return SAMPLE_PLAN_STATUS;
    };
    opsApi.listModules = async () => {
      throw new Error("modules failure");
    };

    renderWithProviders(<PlanPage />, { queryClient: makeTestQueryClient() });

    const alerts = await screen.findAllByRole("alert");
    assert.equal(alerts.length, 2);

    const planAlert = alerts.find((el) =>
      el.textContent?.includes(messages.fa.planLoadFailed),
    );
    assert.ok(planAlert, "Plan error alert must be rendered");
    assert.ok(
      alerts.some((el) =>
        el.textContent?.includes(messages.fa.modulesLoadFailed),
      ),
      "Modules error alert must be rendered",
    );

    fireEvent.click(
      within(planAlert).getByRole("button", { name: messages.fa.retry }),
    );

    assert.ok(
      await screen.findByRole("progressbar", {
        name: messages.fa.planMeterSeats,
      }),
    );
    assert.equal(planCalls, 2);
  });

  it("renders the session plan heading, meter progressbars, limit states, and modules", async () => {
    seedTestSession(["settings.modules.manage"], {
      plan: {
        key: "pro",
        nameFa: "حرفه‌ای",
        nameEn: "Pro",
        state: "active",
      },
    });
    opsApi.getPlanStatus = async () => SAMPLE_PLAN_STATUS;
    opsApi.listModules = async () => SAMPLE_MODULES;

    renderWithProviders(<PlanPage />, { queryClient: makeTestQueryClient() });

    assert.ok(
      screen.getByRole("heading", {
        level: 2,
        name: messages.fa.planCurrent.replace("{plan}", "حرفه‌ای"),
      }),
    );

    assert.ok(
      await screen.findByRole("progressbar", {
        name: messages.fa.planMeterSeats,
      }),
    );
    assert.ok(
      screen.getByRole("progressbar", {
        name: messages.fa.planMeterActiveItems,
      }),
    );
    assert.ok(
      screen.getByRole("progressbar", {
        name: messages.fa.planMeterTransactions,
      }),
    );
    assert.equal(
      screen.queryByRole("progressbar", {
        name: messages.fa.planMeterStorage,
      }),
      null,
      "Unlimited storage meter must not render a progressbar",
    );

    assert.ok(screen.getByText(messages.fa.planNearLimit));
    assert.ok(screen.getByText(messages.fa.planLimitReached));
    assert.ok(screen.getByText(messages.fa.planUnlimited));

    assert.ok(
      await screen.findByRole("switch", {
        name: messages.fa.moduleToggleLabel.replace("{module}", "انبار"),
      }),
    );
    assert.ok(
      screen.getByRole("switch", {
        name: messages.fa.moduleToggleLabel.replace("{module}", "مالی"),
      }),
    );
    assert.ok(
      screen.getByRole("button", { name: messages.fa.moduleRequestUpgrade }),
    );
  });

  it("renders English plan heading and read-only modules note without manage permission", async () => {
    seedTestSession([], {
      plan: {
        key: "pro",
        nameFa: "حرفه‌ای",
        nameEn: "Pro",
        state: "active",
      },
    });
    opsApi.getPlanStatus = async () => SAMPLE_PLAN_STATUS;
    opsApi.listModules = async () => SAMPLE_MODULES;

    renderWithProviders(<PlanPage />, {
      locale: "en",
      queryClient: makeTestQueryClient(),
    });

    assert.ok(
      screen.getByRole("heading", {
        level: 2,
        name: messages.en.planCurrent.replace("{plan}", "Pro"),
      }),
    );
    assert.ok(await screen.findByText(messages.en.moduleManageNote));
    assert.equal(screen.queryByRole("switch"), null);
  });
});
