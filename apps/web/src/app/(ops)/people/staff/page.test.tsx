import assert from "node:assert/strict";
import { afterEach, beforeEach, describe, it } from "node:test";
import { PeopleProvider } from "../../../../features/people/people-provider";
import { messages } from "../../../../lib/i18n/messages";
import { opsApi } from "../../../../shared/api";
import {
  cleanup,
  renderWithNavigation,
  resetTestSession,
  screen,
  seedTestSession,
} from "../../../../test/render";
import PeopleStaffRoute from "./page";

describe("People staff route", () => {
  const originalGetPeopleDocument = opsApi.getPeopleDocument.bind(opsApi);

  beforeEach(() => {
    cleanup();
    resetTestSession();
  });

  afterEach(() => {
    cleanup();
    resetTestSession();
    opsApi.getPeopleDocument = originalGetPeopleDocument;
  });

  it("renders StaffPage without a local-only warning banner", () => {
    opsApi.getPeopleDocument = async () => ({
      version: 1,
      state: { employees: [], evaluations: [], metrics: [] },
    });
    seedTestSession(["people.manage"]);

    renderWithNavigation(
      <PeopleProvider>
        <PeopleStaffRoute />
      </PeopleProvider>,
      { pathname: "/people/staff" },
    );

    assert.equal(screen.queryByRole("alert"), null);
  });

  it("does not define the removed local-only warning key in the copy catalog", () => {
    const key = ["people", "LocalOnlyWarning"].join("");
    assert.equal(Object.hasOwn(messages.fa, key), false);
    assert.equal(Object.hasOwn(messages.en, key), false);
  });
});
