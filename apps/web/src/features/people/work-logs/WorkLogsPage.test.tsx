import assert from "node:assert/strict";
import { afterEach, describe, it } from "node:test";
import { fireEvent, screen, waitFor } from "@testing-library/react";
import { messages } from "../../../lib/i18n";
import { opsApi } from "../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  seedTestSession,
} from "../../../test/render";
import { EngagementRateSheet } from "./EngagementRateSheet";
import WorkLogsPage from "./WorkLogsPage";

describe("WorkLogsPage & EngagementRateSheet", () => {
  const origListLogs = opsApi.listPeopleWorkLogs.bind(opsApi);
  const origListSites = opsApi.listSites.bind(opsApi);
  const origLookup = opsApi.lookupParties.bind(opsApi);
  const origGetParty = opsApi.getParty.bind(opsApi);
  const origRecordLog = opsApi.recordPeopleWorkLog.bind(opsApi);
  const origVoidLog = opsApi.voidPeopleWorkLog.bind(opsApi);
  const origGetRates = opsApi.getPeopleEngagementRates.bind(opsApi);
  const origRecordRate = opsApi.recordPeopleEngagementRate.bind(opsApi);

  afterEach(() => {
    cleanup();
    opsApi.listPeopleWorkLogs = origListLogs;
    opsApi.listSites = origListSites;
    opsApi.lookupParties = origLookup;
    opsApi.getParty = origGetParty;
    opsApi.recordPeopleWorkLog = origRecordLog;
    opsApi.voidPeopleWorkLog = origVoidLog;
    opsApi.getPeopleEngagementRates = origGetRates;
    opsApi.recordPeopleEngagementRate = origRecordRate;
  });

  it("denies access without people.work_logs.record", () => {
    seedTestSession(["people.manage"]);
    renderWithNavigation(<WorkLogsPage />, { pathname: "/people/work-logs" });
    assert.ok(screen.getByText(/به این بخش دسترسی ندارید/));
  });

  it("opens with people.work_logs.record alone, hides money/recorder, and requires reason on void", async () => {
    seedTestSession(["people.work_logs.record"]);
    opsApi.listSites = async () => [
      {
        id: "site-1",
        name: "شعبه مرکزی",
        type: "branch",
        is_active: true,
        created_at: "2026-01-01T00:00:00Z",
        updated_at: "2026-01-01T00:00:00Z",
      } as never,
    ];
    opsApi.lookupParties = async () => ({
      items: [
        {
          id: "party-1",
          name: "علی رضایی",
          type: "person",
          roles: ["staff"],
          status: "active",
        },
      ],
    });
    opsApi.listPeopleWorkLogs = async (period) => ({
      period,
      items: [
        {
          id: "wl-1",
          engagement_id: "eng-1",
          party_id: "party-1",
          site_id: "site-1",
          log_date: "2026-12-08",
          minutes: 450,
          note: "شیفت صبح",
          recorded_by: "sub-secret-manager",
          created_at: "2026-12-08T10:00:00Z",
        },
      ],
    });

    renderWithNavigation(<WorkLogsPage />, { pathname: "/people/work-logs" });
    await waitFor(() => {
      assert.ok(screen.getByText("علی رضایی"));
    });
    assert.equal(screen.queryByText("sub-secret-manager"), null);
    assert.equal(screen.queryByText(/تومان/), null);

    fireEvent.click(screen.getByText(messages.fa.workLogVoid));
    const voidBtns = await screen.findAllByText(messages.fa.workLogVoid);
    fireEvent.click(voidBtns[voidBtns.length - 1]!);
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.workLogReasonRequired));
    });
  });

  it("refuses decimal rate before send and renders rate history on EngagementRateSheet", async () => {
    seedTestSession(["people.manage", "people.payroll.read"]);
    opsApi.getPeopleEngagementRates = async () => ({
      rate_in_effect: {
        effective_from: "2026-11-01",
        rate_minor_units: "3500000",
      },
      history: [
        {
          effective_from: "2026-11-01",
          rate_minor_units: "3500000",
        },
      ],
    });
    let called = false;
    opsApi.recordPeopleEngagementRate = async () => {
      called = true;
      return { effective_from: "2026-12-01", rate_minor_units: "3500000" };
    };

    renderWithNavigation(
      <EngagementRateSheet
        open
        onClose={() => {}}
        engagementId="eng-1"
        engagementType="hourly"
      />,
      { pathname: "/people/staff/emp-1" },
    );

    const input = await screen.findByLabelText(messages.fa.workLogRateUnitHour);
    fireEvent.change(input, { target: { value: "350000.5" } });
    fireEvent.click(screen.getByText(messages.fa.workLogSaveRate));
    await waitFor(() => {
      assert.ok(screen.getByText(messages.fa.workLogRateInvalid));
    });
    assert.equal(called, false);
  });
});
